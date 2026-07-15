package biz

import (
	"context"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/glebarez/sqlite"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	gormLogger "gorm.io/gorm/logger"

	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/biz/eventbus"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

type testWriter struct{ t *testing.T }

func (w testWriter) Write(p []byte) (int, error) {
	w.t.Log(strings.TrimRight(string(p), "\n"))
	return len(p), nil
}

type testEnv struct {
	payments  *PaymentUseCase
	merchants *MerchantUseCase
	channels  *ChannelUseCase
	routing   *RoutingUseCase
	db        *gorm.DB
}

// newTestEnv mirrors ai-gateway's offline test harness convention: a real
// miniredis instance + an in-memory sqlite DB forced to a single pooled
// connection (plain ":memory:" sqlite is per-connection-scoped, so pooling
// >1 conn would break schema visibility across the eventbus's background
// goroutines — same documented gotcha ai-gateway's own tests carry).
func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormLogger.Default.LogMode(gormLogger.Silent)})
	if err != nil {
		t.Fatalf("sqlite: %v", err)
	}
	if sqlDB, derr := db.DB(); derr == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(
		&model.PayMerchant{}, &model.PayStore{}, &model.PayAPIKey{},
		&model.PayAdminUser{}, &model.PayAdminUserMerchantRole{}, &model.PayAdminKey{},
		&model.PayChannel{}, &model.PayRoutingRule{},
		&model.PayPaymentIntent{}, &model.PayPaymentAttempt{}, &model.PayRefund{}, &model.PayLedgerEntry{},
		&model.PayEventLog{}, &model.PayEventCursor{}, &model.PayMerchantWebhookEndpoint{},
		&model.PayAdminAuditLog{},
	); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	logger := log.NewStdLogger(testWriter{t})

	registry := channel.NewRegistry()
	registry.Register("mock_domestic", channel.NewMockAdapter("mock_domestic", channel.Capabilities{
		SupportedMethods:    []channel.MethodType{channel.MethodCard},
		SupportedRegions:    []string{"*"},
		SupportedCurrencies: []string{"*"},
		SupportsCrossBorder: false,
	}))
	registry.Register("mock_cross_border", channel.NewMockAdapter("mock_cross_border", channel.Capabilities{
		// Includes MethodCrypto alongside MethodCard so this fixture's
		// ceiling covers TestGetEligiblePaymentMethods_ExcludesUnroutedCapability's
		// deliberately-unrouted crypto-method channel — that test declares a
		// capability with no matching RoutingRule, which is a distinct
		// scenario from a capability outside this kind's ceiling (the latter
		// is now rejected at CreateChannel by validateCapabilitySubset).
		SupportedMethods:        []channel.MethodType{channel.MethodCard, channel.MethodCrypto},
		SupportedRegions:        []string{"*"},
		SupportedCurrencies:     []string{"*"},
		SupportsCrossBorder:     true,
		SupportedIssuingRegions: []string{"*"},
	}))

	merchants := NewMerchantUseCase(db, logger)
	routing := NewRoutingUseCase(db, logger)
	channels := NewChannelUseCase(db, registry, routing, make([]byte, 32), logger)
	router := NewRouterManager(rdb, logger)
	ledger := NewLedgerUseCase(db, logger)
	bus := eventbus.NewBus(db, logger)
	payments := NewPaymentUseCase(db, merchants, channels, routing, router, ledger, bus, logger)

	return &testEnv{payments: payments, merchants: merchants, channels: channels, routing: routing, db: db}
}

func TestPaymentLifecycle_HappyPath(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, err := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	if err != nil {
		t.Fatalf("CreateMerchant: %v", err)
	}
	store, err := env.merchants.CreateStore(ctx, merchant.ID, "Main", "")
	if err != nil {
		t.Fatalf("CreateStore: %v", err)
	}
	ch, err := env.channels.CreateChannel(ctx, ChannelCreateInput{
		Name: "domestic", Kind: "mock_domestic",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"},
	})
	if err != nil {
		t.Fatalf("CreateChannel: %v", err)
	}
	if _, err := env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeAny,
		ChannelChain: []string{ch.ID}, Priority: 0,
	}); err != nil {
		t.Fatalf("CreateRoutingRule: %v", err)
	}

	pi, err := env.payments.CreatePaymentIntent(ctx, merchant.ID, CreatePaymentIntentInput{
		StoreID: store.ID, Amount: channel.Money{Currency: "USD", AmountMinor: 5000},
		MethodType: model.MethodTypeCard, IdempotencyKey: "idem-1",
	})
	if err != nil {
		t.Fatalf("CreatePaymentIntent: %v", err)
	}
	if pi.Status != model.PaymentStatusCreated {
		t.Fatalf("expected created status, got %s", pi.Status)
	}

	pi, err = env.payments.ConfirmPaymentIntent(ctx, pi.ID, "tok_test", "US", "")
	if err != nil {
		t.Fatalf("ConfirmPaymentIntent: %v", err)
	}
	if pi.Status != model.PaymentStatusAuthorized {
		t.Fatalf("expected authorized status, got %s (failure=%s)", pi.Status, pi.FailureReason)
	}
	if pi.IsCrossBorder {
		t.Fatalf("expected domestic (US card, US merchant), got cross-border")
	}

	pi, err = env.payments.CapturePaymentIntent(ctx, pi.ID, nil)
	if err != nil {
		t.Fatalf("CapturePaymentIntent: %v", err)
	}
	if pi.Status != model.PaymentStatusCaptured {
		t.Fatalf("expected captured status, got %s", pi.Status)
	}

	rf, err := env.payments.RefundPayment(ctx, pi.ID, nil, "requested", "refund-idem-1")
	if err != nil {
		t.Fatalf("RefundPayment: %v", err)
	}
	if rf.Status != model.RefundStatusSucceeded {
		t.Fatalf("expected succeeded refund, got %s", rf.Status)
	}

	pi, err = env.payments.GetPaymentIntent(ctx, pi.ID)
	if err != nil {
		t.Fatalf("GetPaymentIntent: %v", err)
	}
	if pi.Status != model.PaymentStatusRefunded {
		t.Fatalf("expected refunded status after full refund, got %s", pi.Status)
	}

	entries, err := env.payments.ledger.ListForPaymentIntent(ctx, pi.ID)
	if err != nil {
		t.Fatalf("ListForPaymentIntent: %v", err)
	}
	if len(entries) < 3 {
		t.Fatalf("expected at least 3 ledger entries (authorize/capture/refund), got %d", len(entries))
	}
}

func TestCreatePaymentIntent_IdempotentReplay(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, _ := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	store, _ := env.merchants.CreateStore(ctx, merchant.ID, "Main", "")

	in := CreatePaymentIntentInput{
		StoreID: store.ID, Amount: channel.Money{Currency: "USD", AmountMinor: 1000},
		MethodType: model.MethodTypeCard, IdempotencyKey: "same-key",
	}
	first, err := env.payments.CreatePaymentIntent(ctx, merchant.ID, in)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	second, err := env.payments.CreatePaymentIntent(ctx, merchant.ID, in)
	if err != nil {
		t.Fatalf("second create: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("idempotency key reuse should return the same intent, got %s vs %s", first.ID, second.ID)
	}

	var count int64
	env.db.Model(&model.PayPaymentIntent{}).Where("idempotency_key = ?", "same-key").Count(&count)
	if count != 1 {
		t.Fatalf("expected exactly 1 row for the idempotency key, got %d", count)
	}
}

func TestResolveChannelChain_CrossBorderRouting(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, _ := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	store, _ := env.merchants.CreateStore(ctx, merchant.ID, "Main", "")

	domestic, _ := env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "domestic", Kind: "mock_domestic",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}})
	crossBorder, _ := env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "xborder", Kind: "mock_cross_border",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}, SupportsCrossBorder: true})

	env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeDomesticOnly,
		ChannelChain: []string{domestic.ID}, Priority: 0,
	})
	env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeCrossBorder,
		ChannelChain: []string{crossBorder.ID}, Priority: 0,
	})

	// Domestic transaction: card issued in US, merchant is US — should route to `domestic`.
	pi, _ := env.payments.CreatePaymentIntent(ctx, merchant.ID, CreatePaymentIntentInput{
		StoreID: store.ID, Amount: channel.Money{Currency: "USD", AmountMinor: 1000}, MethodType: model.MethodTypeCard, IdempotencyKey: "domestic-1",
	})
	pi, err := env.payments.ConfirmPaymentIntent(ctx, pi.ID, "tok1", "US", "")
	if err != nil {
		t.Fatalf("confirm domestic: %v", err)
	}
	if pi.ChannelID != domestic.ID {
		t.Fatalf("expected domestic channel %s, got %s (status=%s reason=%s)", domestic.ID, pi.ChannelID, pi.Status, pi.FailureReason)
	}

	// Cross-border transaction: card issued in DE, merchant is US — should route to `crossBorder`.
	pi2, _ := env.payments.CreatePaymentIntent(ctx, merchant.ID, CreatePaymentIntentInput{
		StoreID: store.ID, Amount: channel.Money{Currency: "USD", AmountMinor: 2000}, MethodType: model.MethodTypeCard, IdempotencyKey: "xborder-1",
	})
	pi2, err = env.payments.ConfirmPaymentIntent(ctx, pi2.ID, "tok2", "DE", "")
	if err != nil {
		t.Fatalf("confirm cross-border: %v", err)
	}
	if pi2.ChannelID != crossBorder.ID {
		t.Fatalf("expected cross-border channel %s, got %s (status=%s reason=%s)", crossBorder.ID, pi2.ChannelID, pi2.Status, pi2.FailureReason)
	}
	if !pi2.IsCrossBorder {
		t.Fatalf("expected IsCrossBorder=true for a DE card against a US merchant")
	}
}

func TestConfirmPaymentIntent_BinLookupFallback(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, _ := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	store, _ := env.merchants.CreateStore(ctx, merchant.ID, "Main", "")

	domestic, _ := env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "domestic", Kind: "mock_domestic",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}})
	crossBorder, _ := env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "xborder", Kind: "mock_cross_border",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}, SupportsCrossBorder: true})
	env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeDomesticOnly,
		ChannelChain: []string{domestic.ID}, Priority: 0,
	})
	env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeCrossBorder,
		ChannelChain: []string{crossBorder.ID}, Priority: 0,
	})

	// No cardIssuingCountry supplied — only a BIN. "62" resolves to "CN" via
	// binlookup.go's fallback table, so a US merchant should see this as
	// cross-border and route to the cross-border-capable channel, proving
	// the BIN fallback is actually wired into routing (not dead code).
	pi, _ := env.payments.CreatePaymentIntent(ctx, merchant.ID, CreatePaymentIntentInput{
		StoreID: store.ID, Amount: channel.Money{Currency: "USD", AmountMinor: 1500}, MethodType: model.MethodTypeCard, IdempotencyKey: "bin-fallback-1",
	})
	pi, err := env.payments.ConfirmPaymentIntent(ctx, pi.ID, "tok_bin", "", "622202")
	if err != nil {
		t.Fatalf("confirm with BIN fallback: %v", err)
	}
	if pi.ChannelID != crossBorder.ID {
		t.Fatalf("expected BIN-derived cross-border routing to channel %s, got %s (status=%s reason=%s)", crossBorder.ID, pi.ChannelID, pi.Status, pi.FailureReason)
	}
}

func TestGetEligiblePaymentMethods_ExcludesUnroutedCapability(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, _ := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	store, _ := env.merchants.CreateStore(ctx, merchant.ID, "Main", "")

	// Both channels declare card support, but only `routed` has a RoutingRule
	// pointing at it — `unrouted` models a misconfiguration (capability
	// declared, no rule authored yet) that must not appear as eligible, since
	// selecting it would 422 on Confirm.
	routed, _ := env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "routed", Kind: "mock_domestic",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}})
	_, _ = env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "unrouted", Kind: "mock_cross_border",
		SupportedMethods: []string{string(channel.MethodCrypto)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}, SupportsCrossBorder: true})
	env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeAny,
		ChannelChain: []string{routed.ID}, Priority: 0,
	})

	methods, err := env.payments.GetEligiblePaymentMethods(ctx, store.ID, "US")
	if err != nil {
		t.Fatalf("GetEligiblePaymentMethods: %v", err)
	}
	if len(methods) != 1 || methods[0].MethodType != model.MethodTypeCard {
		t.Fatalf("expected only the routed card method, got %+v", methods)
	}
}

func TestConfirmPaymentIntent_RoutingFailureStaysRetryable(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, _ := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	store, _ := env.merchants.CreateStore(ctx, merchant.ID, "Main", "")

	// Deliberately no RoutingRule for card payments — ResolveChannelChain
	// will fail with ErrNoEligibleChannel on the first Confirm attempt.
	pi, err := env.payments.CreatePaymentIntent(ctx, merchant.ID, CreatePaymentIntentInput{
		StoreID: store.ID, Amount: channel.Money{Currency: "USD", AmountMinor: 1000}, MethodType: model.MethodTypeCard, IdempotencyKey: "routing-fail-1",
	})
	if err != nil {
		t.Fatalf("CreatePaymentIntent: %v", err)
	}

	if _, err := env.payments.ConfirmPaymentIntent(ctx, pi.ID, "tok1", "US", ""); err != ErrNoEligibleChannel {
		t.Fatalf("expected ErrNoEligibleChannel, got %v", err)
	}

	// A routing failure must not strand the intent in "pending" — it must
	// still read as "created" so a later Confirm (after an operator fixes
	// the routing configuration) can retry it, instead of being permanently
	// rejected with PAYMENT_STATE_INVALID.
	reloaded, err := env.payments.GetPaymentIntent(ctx, pi.ID)
	if err != nil {
		t.Fatalf("GetPaymentIntent: %v", err)
	}
	if reloaded.Status != model.PaymentStatusCreated {
		t.Fatalf("expected status to remain %q after a routing failure, got %q", model.PaymentStatusCreated, reloaded.Status)
	}

	// Now add the missing rule and confirm again — this must succeed, which
	// it couldn't if the first attempt had wrongly claimed the row.
	domestic, _ := env.channels.CreateChannel(ctx, ChannelCreateInput{Name: "domestic", Kind: "mock_domestic",
		SupportedMethods: []string{string(channel.MethodCard)}, SupportedRegions: []string{"*"}, SupportedCurrencies: []string{"*"}})
	env.routing.CreateRoutingRule(ctx, RoutingRuleInput{
		Region: "*", MethodType: model.MethodTypeCard, CrossBorderScope: model.CrossBorderScopeAny,
		ChannelChain: []string{domestic.ID}, Priority: 0,
	})
	confirmed, err := env.payments.ConfirmPaymentIntent(ctx, pi.ID, "tok1", "US", "")
	if err != nil {
		t.Fatalf("retry ConfirmPaymentIntent after fixing routing: %v", err)
	}
	if confirmed.Status != model.PaymentStatusAuthorized {
		t.Fatalf("expected authorized after retry, got %s (reason=%s)", confirmed.Status, confirmed.FailureReason)
	}
}

func TestDeleteMerchant_RemovesMerchantAndRevokesItsAPIKeys(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()

	merchant, err := env.merchants.CreateMerchant(ctx, "Acme", "US", "USD")
	if err != nil {
		t.Fatalf("CreateMerchant: %v", err)
	}
	key, secret, err := env.merchants.CreateAPIKey(ctx, merchant.ID, "k1")
	if err != nil {
		t.Fatalf("CreateAPIKey: %v", err)
	}
	if _, err := env.merchants.ResolveAPIKey(ctx, secret); err != nil {
		t.Fatalf("expected the key to resolve before deletion, got %v", err)
	}

	if err := env.merchants.DeleteMerchant(ctx, merchant.ID); err != nil {
		t.Fatalf("DeleteMerchant: %v", err)
	}

	// The merchant must disappear from lookups (soft-deleted, not a data
	// integrity risk to anything referencing its ID by foreign key).
	if _, err := env.merchants.GetMerchant(ctx, merchant.ID); err != ErrMerchantNotFound {
		t.Fatalf("expected ErrMerchantNotFound after delete, got %v", err)
	}
	items, _, err := env.merchants.ListMerchants(ctx, 1, 100)
	if err != nil {
		t.Fatalf("ListMerchants: %v", err)
	}
	for _, m := range items {
		if m.ID == merchant.ID {
			t.Fatalf("expected deleted merchant %s to be absent from ListMerchants", merchant.ID)
		}
	}

	// Its API key must no longer authenticate — a deleted merchant can't be
	// left able to keep transacting through a key nobody revoked.
	if _, err := env.merchants.ResolveAPIKey(ctx, secret); err != ErrAPIKeyInvalid {
		t.Fatalf("expected the key to be revoked after merchant deletion, got %v", err)
	}
	keys, err := env.merchants.ListAPIKeys(ctx, merchant.ID)
	if err != nil {
		t.Fatalf("ListAPIKeys: %v", err)
	}
	if len(keys) != 1 || keys[0].ID != key.ID || keys[0].Enabled {
		t.Fatalf("expected the key to still exist (audit trail) but be disabled, got %+v", keys)
	}
}

func TestIsCrossBorder(t *testing.T) {
	cases := []struct {
		cardCountry, merchantCountry string
		want                         bool
	}{
		{"US", "US", false},
		{"DE", "US", true},
		{"", "US", false}, // unknown issuing country: conservative default, not cross-border
		{"US", "", false},
	}
	for _, c := range cases {
		if got := IsCrossBorder(c.cardCountry, c.merchantCountry); got != c.want {
			t.Errorf("IsCrossBorder(%q, %q) = %v, want %v", c.cardCountry, c.merchantCountry, got, c.want)
		}
	}
}
