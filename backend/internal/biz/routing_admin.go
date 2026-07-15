package biz

import (
	"context"
	"encoding/json"
	"sort"

	"github.com/go-kratos/kratos/v2/log"
	"gorm.io/datatypes"
	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

// RoutingUseCase manages RoutingRules and resolves, for one checkout, which
// ordered channel chain to try — the region/cross-border decision layer
// described in docs/design/01 and docs/design/07. It reads PayChannel rows
// directly (never via ChannelUseCase) so the two use-cases stay a one-way
// dependency: ChannelUseCase depends on RoutingUseCase (delete-guard, see
// channel_admin.go), not the reverse.
type RoutingUseCase struct {
	db     *gorm.DB
	logger *log.Helper
}

func NewRoutingUseCase(db *gorm.DB, logger log.Logger) *RoutingUseCase {
	return &RoutingUseCase{db: db, logger: log.NewHelper(logger)}
}

type RoutingRuleInput struct {
	MerchantID       string
	Region           string
	MethodType       string
	CrossBorderScope string
	ChannelChain     []string
	Priority         int
}

// validateChain enforces design doc Part II §14: every chain member must
// exist, must support the rule's method/region (and cross-border scope when
// the rule is cross-border-only), and the whole chain must be
// sandbox-homogeneous — mixing a live and a sandbox channel in one failover
// chain would let a real payment silently fail over onto a channel that
// always "authorizes" for free.
func (uc *RoutingUseCase) validateChain(ctx context.Context, chain []string, region, methodType, crossBorderScope string) error {
	var channels []model.PayChannel
	if err := uc.db.WithContext(ctx).Where("id IN ?", chain).Find(&channels).Error; err != nil {
		return err
	}
	byID := make(map[string]model.PayChannel, len(channels))
	for _, ch := range channels {
		byID[ch.ID] = ch
	}
	var sandboxMode *bool
	for _, id := range chain {
		ch, ok := byID[id]
		if !ok {
			return ErrRoutingChainChannelNotFound
		}
		caps := channel.CapabilitiesFromJSON(ch.SupportedMethods, ch.SupportedRegions, ch.SupportedCurrencies, ch.SupportedIssuingRegions, ch.SupportsCrossBorder)
		if !caps.SupportsMethod(channel.MethodType(methodType)) || !caps.SupportsRegion(region) {
			return ErrRoutingChainCapabilityMismatch
		}
		if crossBorderScope == model.CrossBorderScopeCrossBorder && !ch.SupportsCrossBorder {
			return ErrRoutingChainCapabilityMismatch
		}
		if sandboxMode == nil {
			m := ch.SandboxMode
			sandboxMode = &m
		} else if *sandboxMode != ch.SandboxMode {
			return ErrRoutingChainMixedMode
		}
	}
	return nil
}

func (uc *RoutingUseCase) CreateRoutingRule(ctx context.Context, in RoutingRuleInput) (*model.PayRoutingRule, error) {
	if in.Region == "" || in.MethodType == "" || len(in.ChannelChain) == 0 {
		return nil, ErrRoutingRuleInvalid
	}
	scope := in.CrossBorderScope
	if scope == "" {
		scope = model.CrossBorderScopeAny
	}
	if err := uc.validateChain(ctx, in.ChannelChain, in.Region, in.MethodType, scope); err != nil {
		return nil, err
	}
	chainJSON, err := json.Marshal(in.ChannelChain)
	if err != nil {
		return nil, err
	}
	rule := &model.PayRoutingRule{
		ID:               newID("rr"),
		MerchantID:       in.MerchantID,
		Region:           in.Region,
		MethodType:       in.MethodType,
		CrossBorderScope: scope,
		ChannelChain:     datatypes.JSON(chainJSON),
		Priority:         in.Priority,
	}
	if err := uc.db.WithContext(ctx).Create(rule).Error; err != nil {
		return nil, err
	}
	return rule, nil
}

func (uc *RoutingUseCase) UpdateRoutingRule(ctx context.Context, id string, in RoutingRuleInput) (*model.PayRoutingRule, error) {
	rule, err := uc.getRule(ctx, id)
	if err != nil {
		return nil, err
	}
	if in.Region != "" {
		rule.Region = in.Region
	}
	if in.MethodType != "" {
		rule.MethodType = in.MethodType
	}
	if in.CrossBorderScope != "" {
		rule.CrossBorderScope = in.CrossBorderScope
	}
	if len(in.ChannelChain) > 0 {
		if err := uc.validateChain(ctx, in.ChannelChain, rule.Region, rule.MethodType, rule.CrossBorderScope); err != nil {
			return nil, err
		}
		chainJSON, err := json.Marshal(in.ChannelChain)
		if err != nil {
			return nil, err
		}
		rule.ChannelChain = datatypes.JSON(chainJSON)
	} else {
		// Region/method/scope may have changed even when the chain itself
		// wasn't resubmitted — re-validate the existing chain against
		// whatever the rule's dimensions are now.
		var existingChain []string
		_ = json.Unmarshal(rule.ChannelChain, &existingChain)
		if err := uc.validateChain(ctx, existingChain, rule.Region, rule.MethodType, rule.CrossBorderScope); err != nil {
			return nil, err
		}
	}
	rule.Priority = in.Priority
	if err := uc.db.WithContext(ctx).Save(rule).Error; err != nil {
		return nil, err
	}
	return rule, nil
}

func (uc *RoutingUseCase) DeleteRoutingRule(ctx context.Context, id string) error {
	res := uc.db.WithContext(ctx).Delete(&model.PayRoutingRule{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrRoutingRuleNotFound
	}
	return nil
}

func (uc *RoutingUseCase) ListRoutingRules(ctx context.Context, merchantID string) ([]model.PayRoutingRule, error) {
	var items []model.PayRoutingRule
	q := uc.db.WithContext(ctx)
	if merchantID != "" {
		q = q.Where("merchant_id = ? OR merchant_id = ''", merchantID)
	}
	if err := q.Order("priority asc, created_at desc").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (uc *RoutingUseCase) getRule(ctx context.Context, id string) (*model.PayRoutingRule, error) {
	var rule model.PayRoutingRule
	if err := uc.db.WithContext(ctx).First(&rule, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrRoutingRuleNotFound
		}
		return nil, err
	}
	return &rule, nil
}

// ChannelReference names one RoutingRule that still points at a channel
// under consideration for deletion (channel_admin.go's delete guard) —
// rules have no name field, so this match tuple is the reference's identity.
type ChannelReference struct {
	RuleID           string
	MerchantID       string
	Region           string
	MethodType       string
	CrossBorderScope string
	Priority         int
}

// RulesReferencingChannel fetches every rule and unmarshals its ChannelChain
// in Go — consistent with how this column is read everywhere else in this
// file, never via DB-side JSON operators, since the project runs on
// MySQL/Postgres/SQLite behind one GORM code path.
func (uc *RoutingUseCase) RulesReferencingChannel(ctx context.Context, channelID string) ([]ChannelReference, error) {
	var rules []model.PayRoutingRule
	if err := uc.db.WithContext(ctx).Find(&rules).Error; err != nil {
		return nil, err
	}
	var refs []ChannelReference
	for _, r := range rules {
		var chain []string
		if err := json.Unmarshal(r.ChannelChain, &chain); err != nil {
			continue
		}
		for _, id := range chain {
			if id == channelID {
				refs = append(refs, ChannelReference{
					RuleID: r.ID, MerchantID: r.MerchantID, Region: r.Region,
					MethodType: r.MethodType, CrossBorderScope: r.CrossBorderScope, Priority: r.Priority,
				})
				break
			}
		}
	}
	return refs, nil
}

// ResolveChannelChain picks the best-matching RoutingRule for one checkout
// and returns its ID plus ordered channel-ID chain. Matching preference (most
// specific wins): merchant-scoped over global, exact region over "*",
// cross-border-scope-specific over "any", then lowest Priority number.
func (uc *RoutingUseCase) ResolveChannelChain(ctx context.Context, merchantID, region, methodType string, isCrossBorder bool) (ruleID string, chain []string, err error) {
	var candidates []model.PayRoutingRule
	q := uc.db.WithContext(ctx).Where("method_type = ?", methodType).
		Where("merchant_id = ? OR merchant_id = ''", merchantID).
		Where("region = ? OR region = '*'", region)
	if err := q.Find(&candidates).Error; err != nil {
		return "", nil, err
	}
	scope := model.CrossBorderScopeDomesticOnly
	if isCrossBorder {
		scope = model.CrossBorderScopeCrossBorder
	}
	filtered := candidates[:0]
	for _, r := range candidates {
		if r.CrossBorderScope == model.CrossBorderScopeAny || r.CrossBorderScope == scope {
			filtered = append(filtered, r)
		}
	}
	if len(filtered) == 0 {
		return "", nil, ErrNoEligibleChannel
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		a, b := filtered[i], filtered[j]
		if (a.MerchantID != "") != (b.MerchantID != "") {
			return a.MerchantID != "" // merchant-scoped first
		}
		if (a.Region != "*") != (b.Region != "*") {
			return a.Region != "*" // exact region first
		}
		if (a.CrossBorderScope != model.CrossBorderScopeAny) != (b.CrossBorderScope != model.CrossBorderScopeAny) {
			return a.CrossBorderScope != model.CrossBorderScopeAny // specific scope first
		}
		return a.Priority < b.Priority
	})
	best := filtered[0]
	if err := json.Unmarshal(best.ChannelChain, &chain); err != nil {
		return "", nil, err
	}
	return best.ID, chain, nil
}
