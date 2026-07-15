package service

import (
	"encoding/json"
	"time"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

func moneyToProto(currency string, amountMinor int64) *v1.Money {
	if currency == "" {
		return nil
	}
	return &v1.Money{Currency: currency, AmountMinor: amountMinor}
}

func moneyFromProto(m *v1.Money) channel.Money {
	if m == nil {
		return channel.Money{}
	}
	return channel.Money{Currency: m.Currency, AmountMinor: m.AmountMinor}
}

func moneyPtrFromProto(m *v1.Money) *channel.Money {
	if m == nil {
		return nil
	}
	v := moneyFromProto(m)
	return &v
}

var methodTypeToProtoMap = map[string]v1.MethodType{
	model.MethodTypeCard:      v1.MethodType_METHOD_TYPE_CARD,
	model.MethodTypeApplePay:  v1.MethodType_METHOD_TYPE_APPLE_PAY,
	model.MethodTypeGooglePay: v1.MethodType_METHOD_TYPE_GOOGLE_PAY,
	model.MethodTypeAlipay:    v1.MethodType_METHOD_TYPE_ALIPAY,
	model.MethodTypeWeChatPay: v1.MethodType_METHOD_TYPE_WECHAT_PAY,
	model.MethodTypePayPal:    v1.MethodType_METHOD_TYPE_PAYPAL,
	model.MethodTypeCrypto:    v1.MethodType_METHOD_TYPE_CRYPTO,
}

var methodTypeFromProtoMap = map[v1.MethodType]string{
	v1.MethodType_METHOD_TYPE_CARD:       model.MethodTypeCard,
	v1.MethodType_METHOD_TYPE_APPLE_PAY:  model.MethodTypeApplePay,
	v1.MethodType_METHOD_TYPE_GOOGLE_PAY: model.MethodTypeGooglePay,
	v1.MethodType_METHOD_TYPE_ALIPAY:     model.MethodTypeAlipay,
	v1.MethodType_METHOD_TYPE_WECHAT_PAY: model.MethodTypeWeChatPay,
	v1.MethodType_METHOD_TYPE_PAYPAL:     model.MethodTypePayPal,
	v1.MethodType_METHOD_TYPE_CRYPTO:     model.MethodTypeCrypto,
}

func methodTypeToProto(m string) v1.MethodType { return methodTypeToProtoMap[m] }
func methodTypeFromProto(m v1.MethodType) string {
	return methodTypeFromProtoMap[m]
}

var cardNetworkToProtoMap = map[string]v1.CardNetwork{
	model.CardNetworkVisa:       v1.CardNetwork_CARD_NETWORK_VISA,
	model.CardNetworkMastercard: v1.CardNetwork_CARD_NETWORK_MASTERCARD,
	model.CardNetworkAmex:       v1.CardNetwork_CARD_NETWORK_AMEX,
	model.CardNetworkUnionPay:   v1.CardNetwork_CARD_NETWORK_UNIONPAY,
}

func cardNetworkToProto(n string) v1.CardNetwork { return cardNetworkToProtoMap[n] }

var paymentStatusToProtoMap = map[string]v1.PaymentStatus{
	model.PaymentStatusCreated:           v1.PaymentStatus_PAYMENT_STATUS_CREATED,
	model.PaymentStatusPending:           v1.PaymentStatus_PAYMENT_STATUS_PENDING,
	model.PaymentStatusAuthorized:        v1.PaymentStatus_PAYMENT_STATUS_AUTHORIZED,
	model.PaymentStatusCaptured:          v1.PaymentStatus_PAYMENT_STATUS_CAPTURED,
	model.PaymentStatusSettled:           v1.PaymentStatus_PAYMENT_STATUS_SETTLED,
	model.PaymentStatusFailed:            v1.PaymentStatus_PAYMENT_STATUS_FAILED,
	model.PaymentStatusCanceled:          v1.PaymentStatus_PAYMENT_STATUS_CANCELED,
	model.PaymentStatusExpired:           v1.PaymentStatus_PAYMENT_STATUS_EXPIRED,
	model.PaymentStatusRefundPending:     v1.PaymentStatus_PAYMENT_STATUS_REFUND_PENDING,
	model.PaymentStatusPartiallyRefunded: v1.PaymentStatus_PAYMENT_STATUS_PARTIALLY_REFUNDED,
	model.PaymentStatusRefunded:          v1.PaymentStatus_PAYMENT_STATUS_REFUNDED,
}

func paymentStatusToProto(s string) v1.PaymentStatus { return paymentStatusToProtoMap[s] }

var refundStatusToProtoMap = map[string]v1.RefundStatus{
	model.RefundStatusPending:   v1.RefundStatus_REFUND_STATUS_PENDING,
	model.RefundStatusSucceeded: v1.RefundStatus_REFUND_STATUS_SUCCEEDED,
	model.RefundStatusFailed:    v1.RefundStatus_REFUND_STATUS_FAILED,
}

func refundStatusToProto(s string) v1.RefundStatus { return refundStatusToProtoMap[s] }

var crossBorderScopeFromProtoMap = map[v1.CrossBorderScope]string{
	v1.CrossBorderScope_CROSS_BORDER_SCOPE_ANY:               model.CrossBorderScopeAny,
	v1.CrossBorderScope_CROSS_BORDER_SCOPE_DOMESTIC_ONLY:     model.CrossBorderScopeDomesticOnly,
	v1.CrossBorderScope_CROSS_BORDER_SCOPE_CROSS_BORDER_ONLY: model.CrossBorderScopeCrossBorder,
}

var crossBorderScopeToProtoMap = map[string]v1.CrossBorderScope{
	model.CrossBorderScopeAny:          v1.CrossBorderScope_CROSS_BORDER_SCOPE_ANY,
	model.CrossBorderScopeDomesticOnly: v1.CrossBorderScope_CROSS_BORDER_SCOPE_DOMESTIC_ONLY,
	model.CrossBorderScopeCrossBorder:  v1.CrossBorderScope_CROSS_BORDER_SCOPE_CROSS_BORDER_ONLY,
}

var roleToProtoMap = map[biz.Role]v1.Role{
	biz.RoleViewer: v1.Role_ROLE_VIEWER,
	biz.RoleMember: v1.Role_ROLE_MEMBER,
	biz.RoleAdmin:  v1.Role_ROLE_ADMIN,
	biz.RoleOwner:  v1.Role_ROLE_OWNER,
}

var roleFromProtoMap = map[v1.Role]biz.Role{
	v1.Role_ROLE_VIEWER: biz.RoleViewer,
	v1.Role_ROLE_MEMBER: biz.RoleMember,
	v1.Role_ROLE_ADMIN:  biz.RoleAdmin,
	v1.Role_ROLE_OWNER:  biz.RoleOwner,
}

func rfc3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func paymentIntentToProto(pi *model.PayPaymentIntent) *v1.PaymentIntent {
	return &v1.PaymentIntent{
		Id:                 pi.ID,
		MerchantId:         pi.MerchantID,
		StoreId:            pi.StoreID,
		Amount:             moneyToProto(pi.Currency, pi.AmountMinor),
		CapturedAmount:     moneyToProto(pi.CapturedCurrency, pi.CapturedAmountMinor),
		SettlementAmount:   moneyToProto(pi.SettlementCurrency, pi.SettlementAmountMinor),
		MethodType:         methodTypeToProto(pi.MethodType),
		CardNetwork:        cardNetworkToProto(pi.CardNetwork),
		Status:             paymentStatusToProto(pi.Status),
		Region:             pi.Region,
		CardIssuingCountry: pi.CardIssuingCountry,
		IsCrossBorder:      pi.IsCrossBorder,
		Channel:            pi.ChannelID,
		ChannelReference:   pi.ChannelReference,
		IdempotencyKey:     pi.IdempotencyKey,
		PurposeCode:        pi.PurposeCode,
		ClientSecret:       pi.ClientSecret,
		FailureReason:      pi.FailureReason,
		CreatedAt:          rfc3339(pi.CreatedAt),
		UpdatedAt:          rfc3339(pi.UpdatedAt),
	}
}

func refundToProto(r *model.PayRefund) *v1.Refund {
	return &v1.Refund{
		Id:               r.ID,
		PaymentIntentId:  r.PaymentIntentID,
		Amount:           moneyToProto(r.Currency, r.AmountMinor),
		Status:           refundStatusToProto(r.Status),
		ChannelReference: r.ChannelReference,
		Reason:           r.Reason,
		IdempotencyKey:   r.IdempotencyKey,
		CreatedAt:        rfc3339(r.CreatedAt),
	}
}

func merchantToProto(m *model.PayMerchant) *v1.Merchant {
	return &v1.Merchant{
		Id:              m.ID,
		Name:            m.Name,
		DefaultCountry:  m.DefaultCountry,
		DefaultCurrency: m.DefaultCurrency,
		Enabled:         m.Enabled,
		CreatedAt:       rfc3339(m.CreatedAt),
	}
}

func storeToProto(s *model.PayStore) *v1.Store {
	return &v1.Store{
		Id:         s.ID,
		MerchantId: s.MerchantID,
		Name:       s.Name,
		Country:    s.Country,
		CreatedAt:  rfc3339(s.CreatedAt),
	}
}

func apiKeyToProto(k *model.PayAPIKey) *v1.APIKey {
	lastUsed := ""
	if k.LastUsedAt != nil {
		lastUsed = rfc3339(*k.LastUsedAt)
	}
	return &v1.APIKey{
		Id:         k.ID,
		MerchantId: k.MerchantID,
		Name:       k.Name,
		Prefix:     k.Prefix,
		Enabled:    k.Enabled,
		CreatedAt:  rfc3339(k.CreatedAt),
		LastUsedAt: lastUsed,
	}
}

// channelToProto maps a channel row plus its account-level capabilities into
// the wire shape. configuredKeys/breakerState/credentialsUpdatedAt are
// looked up by the caller (ChannelService) — the first two need a decrypt
// and a Redis read respectively, neither of which belongs in a pure mapper.
func channelToProto(ch *model.PayChannel, caps channel.Capabilities, configuredKeys []string, breakerState string) *v1.Channel {
	out := &v1.Channel{
		Id:                       ch.ID,
		MerchantId:               ch.MerchantID,
		Name:                     ch.Name,
		Kind:                     ch.Kind,
		Enabled:                  ch.Enabled,
		SandboxMode:              ch.SandboxMode,
		SupportsCrossBorder:      ch.SupportsCrossBorder,
		SupportedRegions:         caps.SupportedRegions,
		SupportedCurrencies:      caps.SupportedCurrencies,
		SupportedIssuingRegions:  caps.SupportedIssuingRegions,
		Weight:                   int32(ch.Weight),
		CreatedAt:                rfc3339(ch.CreatedAt),
		UpdatedAt:                rfc3339(ch.UpdatedAt),
		ConfiguredCredentialKeys: configuredKeys,
		BreakerState:             breakerState,
	}
	if ch.CredentialsUpdatedAt != nil {
		out.CredentialsUpdatedAt = rfc3339(*ch.CredentialsUpdatedAt)
	}
	for _, m := range caps.SupportedMethods {
		out.SupportedMethods = append(out.SupportedMethods, methodTypeToProto(string(m)))
	}
	return out
}

func channelKindInfoToProto(meta channel.Metadata, kind string) *v1.ChannelKindInfo {
	out := &v1.ChannelKindInfo{
		Kind:                       kind,
		DisplayName:                meta.DisplayName,
		IconKey:                    meta.IconKey,
		DocsUrl:                    meta.DocsURL,
		MaxSupportedRegions:        meta.MaxCapabilities.SupportedRegions,
		MaxSupportedCurrencies:     meta.MaxCapabilities.SupportedCurrencies,
		SupportsCrossBorder:        meta.MaxCapabilities.SupportsCrossBorder,
		MaxSupportedIssuingRegions: meta.MaxCapabilities.SupportedIssuingRegions,
	}
	for _, m := range meta.MaxCapabilities.SupportedMethods {
		out.MaxSupportedMethods = append(out.MaxSupportedMethods, methodTypeToProto(string(m)))
	}
	for _, f := range meta.CredentialFields {
		out.CredentialFields = append(out.CredentialFields, &v1.CredentialFieldInfo{
			Key:         f.Key,
			Label:       f.Label,
			Type:        string(f.Type),
			Placeholder: f.Placeholder,
			Example:     f.Example,
			Description: f.Description,
			Group:       f.Group,
			Secret:      f.Secret,
			Required:    f.Required,
			Pattern:     f.Pattern,
			MinLen:      uint32(f.MinLen),
			MaxLen:      uint32(f.MaxLen),
			Options:     f.Options,
		})
	}
	return out
}

func methodTypesFromProto(in []v1.MethodType) []string {
	out := make([]string, 0, len(in))
	for _, m := range in {
		out = append(out, methodTypeFromProto(m))
	}
	return out
}

func routingRuleToProto(r *model.PayRoutingRule) *v1.RoutingRule {
	var chain []string
	_ = json.Unmarshal(r.ChannelChain, &chain)
	return &v1.RoutingRule{
		Id:               r.ID,
		MerchantId:       r.MerchantID,
		Region:           r.Region,
		MethodType:       methodTypeToProto(r.MethodType),
		CrossBorderScope: crossBorderScopeToProtoMap[r.CrossBorderScope],
		ChannelChain:     chain,
		Priority:         int32(r.Priority),
		CreatedAt:        rfc3339(r.CreatedAt),
		UpdatedAt:        rfc3339(r.UpdatedAt),
	}
}
