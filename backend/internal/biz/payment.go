package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/biz/eventbus"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

// lockForUpdate applies a row-lock clause on dialects that support one.
// SQLite has no row-level locking (and the test harness forces a single
// pooled connection anyway, so there is no concurrent access to serialize
// against there) — skip the clause rather than emit invalid SQL for it.
func lockForUpdate(tx *gorm.DB) *gorm.DB {
	if tx.Dialector.Name() == "sqlite" {
		return tx
	}
	return tx.Clauses(clause.Locking{Strength: "UPDATE"})
}

// PaymentUseCase orchestrates the payment lifecycle state machine
// (docs/design/02-payment-lifecycle-and-ledger.md): create → confirm
// (resolves region/cross-border → routing chain → channel authorize) →
// capture → settle, with cancel/refund side paths. Channel failover only
// happens inside Confirm, and only across candidates that haven't yet made a
// client-visible call — once a channel round-trips successfully (whatever the
// business outcome), the gateway commits to that channel for the rest of the
// intent's life, mirroring ai-gateway's streaming-commit rule.
type PaymentUseCase struct {
	db        *gorm.DB
	merchants *MerchantUseCase
	channels  *ChannelUseCase
	routing   *RoutingUseCase
	router    *RouterManager
	ledger    *LedgerUseCase
	bus       *eventbus.Bus
	logger    *log.Helper
}

func NewPaymentUseCase(
	db *gorm.DB,
	merchants *MerchantUseCase,
	channels *ChannelUseCase,
	routing *RoutingUseCase,
	router *RouterManager,
	ledger *LedgerUseCase,
	bus *eventbus.Bus,
	logger log.Logger,
) *PaymentUseCase {
	return &PaymentUseCase{
		db: db, merchants: merchants, channels: channels, routing: routing,
		router: router, ledger: ledger, bus: bus, logger: log.NewHelper(logger),
	}
}

type CreatePaymentIntentInput struct {
	StoreID        string
	Amount         channel.Money
	MethodType     string
	Region         string
	IdempotencyKey string
	PurposeCode    string
	ReturnURL      string
}

func (uc *PaymentUseCase) CreatePaymentIntent(ctx context.Context, merchantID string, in CreatePaymentIntentInput) (*model.PayPaymentIntent, error) {
	if in.StoreID == "" || in.Amount.AmountMinor <= 0 || in.MethodType == "" {
		return nil, ErrPaymentIntentInvalid
	}
	if in.IdempotencyKey == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	var existing model.PayPaymentIntent
	err := uc.db.WithContext(ctx).Where("idempotency_key = ? AND merchant_id = ?", in.IdempotencyKey, merchantID).First(&existing).Error
	if err == nil {
		return &existing, nil
	}
	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	region := in.Region
	if region == "" {
		region, err = uc.merchants.StoreCountry(ctx, in.StoreID)
		if err != nil {
			return nil, err
		}
	}

	pi := &model.PayPaymentIntent{
		ID:             newID("pi"),
		MerchantID:     merchantID,
		StoreID:        in.StoreID,
		AmountMinor:    in.Amount.AmountMinor,
		Currency:       in.Amount.Currency,
		MethodType:     in.MethodType,
		Status:         model.PaymentStatusCreated,
		Region:         region,
		IdempotencyKey: in.IdempotencyKey,
		PurposeCode:    in.PurposeCode,
	}
	// The SELECT-then-INSERT above is only a fast path for the common case
	// (a client retrying with the same key after already seeing a result) —
	// two concurrent first-attempts with the same key would both pass that
	// check and race on Create. Guard the actual insert with ON CONFLICT DO
	// NOTHING (same pattern as ledger.go) and fetch the winner's row when
	// this request lost the race, so a concurrent duplicate never surfaces
	// a raw unique-constraint error to the caller.
	res := uc.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "idempotency_key"}}, DoNothing: true}).
		Create(pi)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		var winner model.PayPaymentIntent
		if err := uc.db.WithContext(ctx).Where("idempotency_key = ? AND merchant_id = ?", in.IdempotencyKey, merchantID).First(&winner).Error; err != nil {
			return nil, err
		}
		return &winner, nil
	}
	return pi, nil
}

// ConfirmPaymentIntent is where routing actually happens: now that the
// caller has supplied a tokenized payment method (and, when the channel's
// client SDK provides it, the card's issuing country), the gateway can
// determine is_cross_border and resolve the eligible channel chain.
//
// cardIssuingCountry is trusted as-is when the caller already knows it (rare
// pre-authorization — most channels only report this after the channel call
// below). cardBin (first 6-8 digits, never a full PAN) is the fallback:
// LookupCardIssuingCountry resolves it when cardIssuingCountry is empty
// (docs/design/07-cross-border-payments-and-fx.md). Either way, the
// authoritative value is re-derived from the channel's own response after
// Authorize returns — this pre-call value only affects *routing*, i.e.
// which channel gets tried, not the value ultimately persisted.
func (uc *PaymentUseCase) ConfirmPaymentIntent(ctx context.Context, id, paymentMethodToken, cardIssuingCountry, cardBin string) (*model.PayPaymentIntent, error) {
	if cardIssuingCountry == "" && cardBin != "" {
		if country, ok := LookupCardIssuingCountry(cardBin); ok {
			cardIssuingCountry = country
		}
	}
	pi, err := uc.getIntent(ctx, id)
	if err != nil {
		return nil, err
	}
	if pi.Status != model.PaymentStatusCreated {
		return nil, ErrPaymentStateInvalid
	}
	merchant, err := uc.merchants.GetMerchant(ctx, pi.MerchantID)
	if err != nil {
		return nil, err
	}

	crossBorder := IsCrossBorder(cardIssuingCountry, merchant.DefaultCountry)
	ruleID, chain, err := uc.routing.ResolveChannelChain(ctx, pi.MerchantID, pi.Region, pi.MethodType, crossBorder)
	if err != nil {
		return nil, err
	}
	// One batch load for the whole chain instead of a GetChannel call per
	// candidate in each of the weighting pass and the attempt loop below
	// (2N single-row queries for a chain of N channels, now 1 query total).
	channelsByID, err := uc.channels.GetChannelsByIDs(ctx, chain)
	if err != nil {
		return nil, err
	}
	ordered := uc.router.OrderCandidates(ctx, chain, func(channelID string) int {
		if ch, ok := channelsByID[channelID]; ok {
			return ch.Weight
		}
		return 100
	})

	// Atomically claim the intent (created -> pending) now, immediately
	// before any channel call — everything above this point is a pure read
	// (routing/candidate resolution), harmless for two concurrent Confirm
	// calls to redo redundantly. The claim sits right before the
	// money-moving Authorize call specifically so that a routing/lookup
	// failure above (e.g. no eligible channel) never strands the intent in
	// "pending" with no way to retry it — it's rejected while still
	// "created", the same state a fresh Confirm attempt expects. Two
	// concurrent Confirm calls still can't double-charge: only one claim
	// can win, and the loser is rejected here before it ever reaches a
	// channel.
	claim := uc.db.WithContext(ctx).Model(&model.PayPaymentIntent{}).
		Where("id = ? AND status = ?", id, model.PaymentStatusCreated).
		Update("status", model.PaymentStatusPending)
	if claim.Error != nil {
		return nil, claim.Error
	}
	if claim.RowsAffected == 0 {
		return nil, ErrPaymentStateInvalid
	}
	pi.Status = model.PaymentStatusPending

	var lastErr error
	for seq, channelID := range ordered {
		ch, ok := channelsByID[channelID]
		if !ok {
			continue
		}
		if !ch.Enabled {
			uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, model.AttemptOutcomeSkippedDisabled, "", 0)
			continue
		}
		if !uc.router.TryPass(ctx, channelID) {
			uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, model.AttemptOutcomeSkippedBreaker, "", 0)
			continue
		}
		// Defense in depth for adapter.go's documented invariant — an adapter
		// is never called for a (method, region, currency, cross-border)
		// combination it didn't declare. ResolveChannelChain only matched the
		// *rule's* dimensions; this re-checks the *channel's* current
		// capabilities, which may have narrowed since the rule was
		// authored, and is the only place currency is enforced at all
		// (routing rules have no currency dimension by design).
		caps := uc.channels.Capabilities(ch)
		if !caps.SupportsMethod(channel.MethodType(pi.MethodType)) ||
			!caps.SupportsRegion(pi.Region) ||
			!caps.SupportsCurrency(pi.Currency) ||
			(crossBorder && !ch.SupportsCrossBorder) {
			uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, model.AttemptOutcomeSkippedCapability, "", 0)
			continue
		}
		adapter, ok := uc.channels.Adapter(ch)
		if !ok {
			uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, model.AttemptOutcomeSkippedConfig, "adapter not registered", 0)
			continue
		}
		cfg, err := uc.channels.DecryptedConfig(ch)
		if err != nil {
			uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, model.AttemptOutcomeSkippedConfig, "credential decrypt failed", 0)
			continue
		}
		start := time.Now()
		res, callErr := adapter.Authorize(ctx, cfg, channel.AuthorizeRequest{
			IdempotencyKey:     pi.IdempotencyKey,
			Amount:             channel.Money{Currency: pi.Currency, AmountMinor: pi.AmountMinor},
			MethodType:         channel.MethodType(pi.MethodType),
			PaymentMethodToken: paymentMethodToken,
			Metadata:           map[string]string{"payment_intent_id": pi.ID},
		})
		latencyMs := time.Since(start).Milliseconds()
		if callErr != nil {
			// transport/API failure — this channel never gave the customer a
			// verdict, safe to fail over to the next candidate in the chain.
			uc.router.ReportResult(ctx, channelID, AttemptRetryableError)
			uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, model.AttemptOutcomeTransportError, callErr.Error(), latencyMs)
			lastErr = callErr
			continue
		}
		uc.router.ReportResult(ctx, channelID, AttemptSuccess)

		// The channel call round-tripped — whatever verdict it returned
		// (authorized/pending/declined) is now committed; no more failover.
		newStatus := IntentStatusFromChannel(res.Status)
		outcome := model.AttemptOutcomeDeclined
		switch newStatus {
		case model.PaymentStatusAuthorized:
			outcome = model.AttemptOutcomeAuthorized
		case model.PaymentStatusCaptured:
			outcome = model.AttemptOutcomeCaptured
		case model.PaymentStatusPending:
			outcome = model.AttemptOutcomePending
		}
		uc.recordAttempt(ctx, pi, channelID, ruleID, seq+1, outcome, res.FailureReason, latencyMs)

		if !CanTransition(pi.Status, newStatus) {
			// pi.Status is "pending" here (claimed above) and every channel
			// outcome maps to a legal transition from pending — this branch
			// exists as a defensive backstop, not an expected path.
			uc.logger.Warnf("payment: illegal transition %s -> %s pi=%s channel=%s, dropping", pi.Status, newStatus, pi.ID, channelID)
			continue
		}
		pi.ChannelID = channelID
		pi.ChannelReference = res.ChannelReference
		pi.ClientSecret = res.ClientSecret
		pi.CardNetwork = res.CardNetwork
		pi.CardIssuingCountry = cardIssuingCountry
		if res.CardIssuingCountry != "" {
			pi.CardIssuingCountry = res.CardIssuingCountry
		}
		pi.IsCrossBorder = IsCrossBorder(pi.CardIssuingCountry, merchant.DefaultCountry)
		pi.PaymentMethodToken = paymentMethodToken
		pi.FailureReason = res.FailureReason
		pi.Status = newStatus
		if pi.Status == model.PaymentStatusCaptured {
			pi.CapturedAmountMinor = pi.AmountMinor
			pi.CapturedCurrency = pi.Currency
		}
		if err := uc.db.WithContext(ctx).Save(pi).Error; err != nil {
			return nil, err
		}
		var entryType string
		switch pi.Status {
		case model.PaymentStatusAuthorized:
			entryType = model.LedgerEntryTypeAuthorize
		case model.PaymentStatusCaptured:
			entryType = model.LedgerEntryTypeCapture
		} // pending/failed: no money moved, no ledger entry — recordLedgerAndEvent still publishes the event
		uc.recordLedgerAndEvent(ctx, pi, entryType)
		return pi, nil
	}

	pi.Status = model.PaymentStatusFailed
	pi.FailureReason = "no eligible channel could authorize this payment"
	_ = uc.db.WithContext(ctx).Save(pi).Error
	uc.bus.Publish(model.EventTypePaymentFailed, pi.MerchantID, pi)
	if lastErr != nil {
		return nil, ErrChannelCallFailed
	}
	return pi, nil
}

// recordAttempt appends one PayPaymentAttempt row — best-effort relative to
// the payment itself (a failed insert only logs a warning, it never fails
// the payment), written before the loop moves to the next candidate so a
// crash mid-chain still leaves the trail (design doc Part I §3).
func (uc *PaymentUseCase) recordAttempt(ctx context.Context, pi *model.PayPaymentIntent, channelID, ruleID string, seq int, outcome, failureReason string, latencyMs int64) {
	row := &model.PayPaymentAttempt{
		PaymentIntentID: pi.ID,
		MerchantID:      pi.MerchantID,
		ChannelID:       channelID,
		RoutingRuleID:   ruleID,
		Seq:             seq,
		Outcome:         outcome,
		FailureReason:   failureReason,
		LatencyMs:       latencyMs,
	}
	if err := uc.db.WithContext(ctx).Create(row).Error; err != nil {
		uc.logger.Warnf("payment: attempt record failed pi=%s channel=%s outcome=%s err=%v", pi.ID, channelID, outcome, err)
	}
}

func (uc *PaymentUseCase) CapturePaymentIntent(ctx context.Context, id string, amount *channel.Money) (*model.PayPaymentIntent, error) {
	pi, err := uc.getIntent(ctx, id)
	if err != nil {
		return nil, err
	}
	if pi.Status != model.PaymentStatusAuthorized {
		return nil, ErrPaymentStateInvalid
	}
	ch, err := uc.channels.GetChannel(ctx, pi.ChannelID)
	if err != nil {
		return nil, err
	}
	adapter, ok := uc.channels.Adapter(ch)
	if !ok {
		return nil, ErrChannelKindUnknown
	}
	cfg, err := uc.channels.DecryptedConfig(ch)
	if err != nil {
		return nil, err
	}
	amt := channel.Money{Currency: pi.Currency, AmountMinor: pi.AmountMinor}
	if amount != nil {
		amt = *amount
	}
	res, err := adapter.Capture(ctx, cfg, channel.CaptureRequest{ChannelReference: pi.ChannelReference, Amount: amt})
	if err != nil {
		uc.router.ReportResult(ctx, pi.ChannelID, AttemptRetryableError)
		return nil, ErrChannelCallFailed
	}
	uc.router.ReportResult(ctx, pi.ChannelID, AttemptSuccess)

	newStatus := IntentStatusFromChannel(res.Status)
	if !CanTransition(pi.Status, newStatus) {
		return nil, ErrPaymentStateInvalid
	}
	var entryType string
	pi.Status = newStatus
	if pi.Status == model.PaymentStatusCaptured {
		// Only claim a captured amount/settlement when the channel actually
		// confirms the capture — a failed attempt must not leave the intent
		// looking captured for whatever amount was requested.
		pi.CapturedAmountMinor = amt.AmountMinor
		pi.CapturedCurrency = amt.Currency
		if res.SettlementAmount.AmountMinor > 0 {
			pi.SettlementAmountMinor = res.SettlementAmount.AmountMinor
			pi.SettlementCurrency = res.SettlementAmount.Currency
		}
		pi.SettlementFxRate = res.SettlementFxRate
		entryType = model.LedgerEntryTypeCapture
	} else {
		pi.FailureReason = res.FailureReason
	}
	if err := uc.db.WithContext(ctx).Save(pi).Error; err != nil {
		return nil, err
	}
	uc.recordLedgerAndEvent(ctx, pi, entryType)
	return pi, nil
}

func (uc *PaymentUseCase) CancelPaymentIntent(ctx context.Context, id, reason string) (*model.PayPaymentIntent, error) {
	pi, err := uc.getIntent(ctx, id)
	if err != nil {
		return nil, err
	}
	if !CanTransition(pi.Status, model.PaymentStatusCanceled) {
		return nil, ErrPaymentStateInvalid
	}
	if pi.ChannelID != "" {
		if ch, err := uc.channels.GetChannel(ctx, pi.ChannelID); err == nil {
			if adapter, ok := uc.channels.Adapter(ch); ok {
				if cfg, err := uc.channels.DecryptedConfig(ch); err == nil {
					_, _ = adapter.Void(ctx, cfg, channel.VoidRequest{ChannelReference: pi.ChannelReference, Reason: reason})
				}
			}
		}
	}
	pi.Status = model.PaymentStatusCanceled
	pi.FailureReason = reason
	if err := uc.db.WithContext(ctx).Save(pi).Error; err != nil {
		return nil, err
	}
	return pi, nil
}

// RefundPayment reserves the refund amount inside a locked transaction
// (preventing two concurrent refund requests with different idempotency
// keys from both passing the "already refunded" check and jointly
// over-refunding the captured amount), then calls the channel outside that
// transaction so an external network call never holds a DB row lock.
func (uc *PaymentUseCase) RefundPayment(ctx context.Context, id string, amount *channel.Money, reason, idempotencyKey string) (*model.PayRefund, error) {
	if idempotencyKey == "" {
		return nil, ErrIdempotencyKeyRequired
	}

	var pi model.PayPaymentIntent
	var refund model.PayRefund
	var reserved bool

	err := uc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("idempotency_key = ?", idempotencyKey).First(&refund).Error; err == nil {
			return nil // already exists, not an error — handled after the transaction
		} else if err != gorm.ErrRecordNotFound {
			return err
		}

		if err := lockForUpdate(tx).First(&pi, "id = ?", id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return ErrPaymentIntentNotFound
			}
			return err
		}
		if !CanTransition(pi.Status, model.PaymentStatusRefunded) && !CanTransition(pi.Status, model.PaymentStatusPartiallyRefunded) {
			return ErrPaymentStateInvalid
		}

		amt := channel.Money{Currency: pi.CapturedCurrency, AmountMinor: pi.CapturedAmountMinor}
		if amount != nil {
			amt = *amount
		}
		// Reserve against succeeded *and* still-pending refunds — not just
		// succeeded ones. Two refund requests serialized by the row lock
		// above would otherwise both read the same "succeeded so far" total
		// (neither sees the other's reservation, since the other hasn't
		// resolved yet) and could jointly reserve more than the captured
		// amount before either finishes calling out to the channel.
		var alreadyReserved int64
		tx.Model(&model.PayRefund{}).
			Where("payment_intent_id = ? AND status IN ?", pi.ID, []string{model.RefundStatusSucceeded, model.RefundStatusPending}).
			Select("COALESCE(SUM(amount_minor),0)").Scan(&alreadyReserved)
		if amt.AmountMinor <= 0 || amt.AmountMinor > pi.CapturedAmountMinor-alreadyReserved {
			return ErrRefundInvalid
		}

		refund = model.PayRefund{
			ID:              newID("rf"),
			PaymentIntentID: pi.ID,
			AmountMinor:     amt.AmountMinor,
			Currency:        amt.Currency,
			Status:          model.RefundStatusPending,
			Reason:          reason,
			IdempotencyKey:  idempotencyKey,
		}
		reserved = true
		return tx.Create(&refund).Error
	})
	if err != nil {
		return nil, err
	}
	if !reserved {
		return &refund, nil // idempotent replay of an existing refund
	}

	ch, err := uc.channels.GetChannel(ctx, pi.ChannelID)
	if err != nil {
		return nil, err
	}
	adapter, ok := uc.channels.Adapter(ch)
	if !ok {
		return nil, ErrChannelKindUnknown
	}
	cfg, err := uc.channels.DecryptedConfig(ch)
	if err != nil {
		return nil, err
	}
	res, err := adapter.Refund(ctx, cfg, channel.RefundRequest{
		ChannelReference: pi.ChannelReference,
		Amount:           channel.Money{Currency: refund.Currency, AmountMinor: refund.AmountMinor},
		IdempotencyKey:   idempotencyKey, Reason: reason,
	})
	if err != nil {
		uc.db.WithContext(ctx).Model(&refund).Update("status", model.RefundStatusFailed)
		return nil, ErrChannelCallFailed
	}

	switch res.Status {
	case channel.StatusSucceeded:
		refund.Status = model.RefundStatusSucceeded
	case channel.StatusPending:
		refund.Status = model.RefundStatusPending
	default:
		refund.Status = model.RefundStatusFailed
	}
	refund.ChannelReference = res.ChannelReference
	if err := uc.db.WithContext(ctx).Save(&refund).Error; err != nil {
		return nil, err
	}

	if refund.Status == model.RefundStatusSucceeded {
		var totalRefunded int64
		uc.db.WithContext(ctx).Model(&model.PayRefund{}).
			Where("payment_intent_id = ? AND status = ?", pi.ID, model.RefundStatusSucceeded).
			Select("COALESCE(SUM(amount_minor),0)").Scan(&totalRefunded)
		if totalRefunded >= pi.CapturedAmountMinor {
			pi.Status = model.PaymentStatusRefunded
		} else {
			pi.Status = model.PaymentStatusPartiallyRefunded
		}
		_ = uc.db.WithContext(ctx).Save(&pi).Error
		_ = uc.ledger.Record(ctx, &model.PayLedgerEntry{
			MerchantID: pi.MerchantID, PaymentIntentID: pi.ID, RefundID: refund.ID,
			EntryType: model.LedgerEntryTypeRefund, AmountMinor: -refund.AmountMinor, Currency: refund.Currency,
			IdempotencyKey: "refund:" + refund.ID,
		})
		uc.bus.Publish(model.EventTypeRefundSucceeded, pi.MerchantID, refund)
	} else {
		uc.bus.Publish(model.EventTypeRefundFailed, pi.MerchantID, refund)
	}
	return &refund, nil
}

func (uc *PaymentUseCase) GetPaymentIntent(ctx context.Context, id string) (*model.PayPaymentIntent, error) {
	return uc.getIntent(ctx, id)
}

// ListPaymentAttempts returns the routing-decision trace for one intent —
// every channel candidate considered during Confirm, in order, including
// skips (design doc Part I §3).
func (uc *PaymentUseCase) ListPaymentAttempts(ctx context.Context, paymentIntentID string) ([]model.PayPaymentAttempt, error) {
	var items []model.PayPaymentAttempt
	if err := uc.db.WithContext(ctx).Where("payment_intent_id = ?", paymentIntentID).Order("seq asc, created_at asc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (uc *PaymentUseCase) ListPaymentIntents(ctx context.Context, storeID, status string, page, pageSize int) ([]model.PayPaymentIntent, int64, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 50
	}
	q := uc.db.WithContext(ctx).Model(&model.PayPaymentIntent{})
	if storeID != "" {
		q = q.Where("store_id = ?", storeID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.PayPaymentIntent
	if err := q.Order("created_at desc").Offset((page - 1) * pageSize).Limit(pageSize).Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// EligibleMethod is what GetEligiblePaymentMethods reports for one checkout —
// card_networks is a static declaration (docs/design/01's P0 simplification:
// network availability isn't modeled per-channel yet, only method-type is).
type EligibleMethod struct {
	MethodType   string
	CardNetworks []string
}

func (uc *PaymentUseCase) GetEligiblePaymentMethods(ctx context.Context, storeID, region string) ([]EligibleMethod, error) {
	store, err := uc.merchants.GetStore(ctx, storeID)
	if err != nil {
		return nil, err
	}
	if region == "" {
		region, err = uc.merchants.StoreCountry(ctx, storeID)
		if err != nil {
			return nil, err
		}
	}
	channels, err := uc.channels.ListChannels(ctx, store.MerchantID)
	if err != nil {
		return nil, err
	}
	// resolvable memoizes, per method type, whether ResolveChannelChain
	// actually finds a routing rule for this region — a channel can declare
	// a capability with no RoutingRule pointing at it (misconfiguration, or
	// a rule not authored yet), in which case showing the method here would
	// be a dead end: the widget renders a button that 422s on Confirm. Cross
	// border status isn't known before the customer presents a card, so a
	// method is considered eligible if EITHER the domestic or the
	// cross-border routing scope resolves for it — Confirm narrows further
	// once the actual card is known.
	resolvable := map[string]bool{}
	isResolvable := func(methodType string) bool {
		if v, ok := resolvable[methodType]; ok {
			return v
		}
		v := false
		if _, _, err := uc.routing.ResolveChannelChain(ctx, store.MerchantID, region, methodType, false); err == nil {
			v = true
		} else if _, _, err := uc.routing.ResolveChannelChain(ctx, store.MerchantID, region, methodType, true); err == nil {
			v = true
		}
		resolvable[methodType] = v
		return v
	}

	seen := map[string]bool{}
	var out []EligibleMethod
	for _, ch := range channels {
		if !ch.Enabled {
			continue
		}
		caps := uc.channels.Capabilities(&ch)
		if !caps.SupportsRegion(region) {
			continue
		}
		for _, m := range caps.SupportedMethods {
			if seen[string(m)] || !isResolvable(string(m)) {
				continue
			}
			seen[string(m)] = true
			em := EligibleMethod{MethodType: string(m)}
			if m == channel.MethodCard {
				em.CardNetworks = []string{model.CardNetworkVisa, model.CardNetworkMastercard, model.CardNetworkAmex, model.CardNetworkUnionPay}
			}
			out = append(out, em)
		}
	}
	return out, nil
}

func (uc *PaymentUseCase) getIntent(ctx context.Context, id string) (*model.PayPaymentIntent, error) {
	var pi model.PayPaymentIntent
	if err := uc.db.WithContext(ctx).First(&pi, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrPaymentIntentNotFound
		}
		return nil, err
	}
	return &pi, nil
}

// ApplyWebhookEvent folds an already-verified, already-parsed inbound channel
// webhook event into the payment lifecycle — the async counterpart to the
// synchronous Confirm/Capture calls, used for channels whose confirmation
// arrives out-of-band (wallet redirect completion, crypto chain confirmation,
// a delayed card authorization). Looked up by ChannelReference; an event for
// a reference this gateway doesn't recognize is silently ignored rather than
// erroring — most channels deliver the same webhook to every subscriber and
// the reference may belong to a different consumer of that channel account.
func (uc *PaymentUseCase) ApplyWebhookEvent(ctx context.Context, evt *channel.WebhookEvent) error {
	switch evt.Type {
	case "payment.authorized", "payment.captured", "payment.failed":
		var pi model.PayPaymentIntent
		if err := uc.db.WithContext(ctx).Where("channel_reference = ?", evt.ChannelReference).First(&pi).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		newStatus, ok := webhookEventToStatus[evt.Type]
		if !ok || !CanTransition(pi.Status, newStatus) {
			// Illegal or redundant transition — a late/replayed webhook
			// (e.g. a delayed "captured" arriving after a cancel/refund
			// already happened, or a redelivery of one already applied).
			// The webhook path drops and logs rather than erroring: late
			// delivery is normal channel behavior, and dropping is exactly
			// what prevents a captured event from resurrecting a refunded
			// or canceled intent (design doc Part I §2).
			uc.logger.Warnf("payment: webhook %s dropped, illegal/no-op transition %s -> %s pi=%s", evt.Type, pi.Status, newStatus, pi.ID)
			return nil
		}
		var entryType string
		switch newStatus {
		case model.PaymentStatusAuthorized:
			entryType = model.LedgerEntryTypeAuthorize
		case model.PaymentStatusCaptured:
			pi.CapturedAmountMinor = pi.AmountMinor
			pi.CapturedCurrency = pi.Currency
			entryType = model.LedgerEntryTypeCapture
		case model.PaymentStatusFailed:
			pi.FailureReason = evt.FailureReason
		}
		pi.Status = newStatus
		if err := uc.db.WithContext(ctx).Save(&pi).Error; err != nil {
			return err
		}
		uc.recordLedgerAndEvent(ctx, &pi, entryType)
		return nil
	case "refund.succeeded", "refund.failed":
		var rf model.PayRefund
		if err := uc.db.WithContext(ctx).Where("channel_reference = ?", evt.ChannelReference).First(&rf).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}
		if evt.Type == "refund.succeeded" {
			rf.Status = model.RefundStatusSucceeded
		} else {
			rf.Status = model.RefundStatusFailed
		}
		return uc.db.WithContext(ctx).Save(&rf).Error
	default:
		return nil
	}
}

// recordLedgerAndEvent writes a ledger entry (skipped when entryType is
// empty — a failed/pending transition moved no money, so it gets an event
// but no ledger row) and publishes the event type matching the intent's
// *actual* resulting status, not a blanket "succeeded". Callers must pass
// the entryType that matches what pi.Status just became (see call sites);
// this function does not infer it, since the same status can be reached via
// different entry types (e.g. a synchronous vs. webhook-driven capture).
func (uc *PaymentUseCase) recordLedgerAndEvent(ctx context.Context, pi *model.PayPaymentIntent, entryType string) {
	if entryType != "" {
		entry := &model.PayLedgerEntry{
			MerchantID:            pi.MerchantID,
			PaymentIntentID:       pi.ID,
			EntryType:             entryType,
			AmountMinor:           pi.AmountMinor,
			Currency:              pi.Currency,
			SettlementAmountMinor: pi.SettlementAmountMinor,
			SettlementCurrency:    pi.SettlementCurrency,
			IdempotencyKey:        pi.ID + ":" + entryType,
		}
		if err := uc.ledger.Record(ctx, entry); err != nil {
			uc.logger.Warnf("payment: ledger record failed pi=%s type=%s err=%v", pi.ID, entryType, err)
		}
	}

	var eventType string
	switch pi.Status {
	case model.PaymentStatusAuthorized:
		eventType = model.EventTypePaymentAuthorized
	case model.PaymentStatusCaptured, model.PaymentStatusSettled:
		eventType = model.EventTypePaymentCaptured
	case model.PaymentStatusPending:
		eventType = model.EventTypePaymentPending
	default:
		eventType = model.EventTypePaymentFailed
	}
	uc.bus.Publish(eventType, pi.MerchantID, pi)
}
