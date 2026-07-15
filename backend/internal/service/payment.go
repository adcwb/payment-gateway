package service

import (
	"context"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/middleware"
)

// PaymentService implements v1.PaymentServiceServer — the merchant-facing
// payment orchestration API, authenticated via APIKeyAuth (sk-pay-*).
//
// NOTE: GetEligiblePaymentMethods currently requires the same merchant API
// key as every other PaymentService call. A customer-facing checkout widget
// cannot safely embed a secret key, so a publishable-key scheme (mirroring
// Stripe's pk_*/sk_* split) is a documented P1 follow-up
// (docs/design/09-web-console-and-checkout-widget.md) — not implemented here.
type PaymentService struct {
	v1.UnimplementedPaymentServiceServer

	payments *biz.PaymentUseCase
}

func NewPaymentService(payments *biz.PaymentUseCase) *PaymentService {
	return &PaymentService{payments: payments}
}

func (s *PaymentService) CreatePaymentIntent(ctx context.Context, req *v1.CreatePaymentIntentRequest) (*v1.PaymentIntent, error) {
	key, ok := middleware.APIKeyFromCtx(ctx)
	if !ok {
		return nil, biz.ErrUnauthorized
	}
	pi, err := s.payments.CreatePaymentIntent(ctx, key.MerchantID, biz.CreatePaymentIntentInput{
		StoreID:        req.GetStoreId(),
		Amount:         moneyFromProto(req.GetAmount()),
		MethodType:     methodTypeFromProto(req.GetMethodType()),
		Region:         req.GetRegion(),
		IdempotencyKey: req.GetIdempotencyKey(),
		PurposeCode:    req.GetPurposeCode(),
		ReturnURL:      req.GetReturnUrl(),
	})
	if err != nil {
		return nil, err
	}
	return paymentIntentToProto(pi), nil
}

func (s *PaymentService) ConfirmPaymentIntent(ctx context.Context, req *v1.ConfirmPaymentIntentRequest) (*v1.PaymentIntent, error) {
	pi, err := s.payments.ConfirmPaymentIntent(ctx, req.GetId(), req.GetPaymentMethodToken(), req.GetCardIssuingCountry(), req.GetCardBin())
	if err != nil {
		return nil, err
	}
	return paymentIntentToProto(pi), nil
}

func (s *PaymentService) CapturePaymentIntent(ctx context.Context, req *v1.CapturePaymentIntentRequest) (*v1.PaymentIntent, error) {
	pi, err := s.payments.CapturePaymentIntent(ctx, req.GetId(), moneyPtrFromProto(req.GetAmount()))
	if err != nil {
		return nil, err
	}
	return paymentIntentToProto(pi), nil
}

func (s *PaymentService) CancelPaymentIntent(ctx context.Context, req *v1.CancelPaymentIntentRequest) (*v1.PaymentIntent, error) {
	pi, err := s.payments.CancelPaymentIntent(ctx, req.GetId(), req.GetReason())
	if err != nil {
		return nil, err
	}
	return paymentIntentToProto(pi), nil
}

func (s *PaymentService) RefundPayment(ctx context.Context, req *v1.RefundPaymentRequest) (*v1.Refund, error) {
	rf, err := s.payments.RefundPayment(ctx, req.GetId(), moneyPtrFromProto(req.GetAmount()), req.GetReason(), req.GetIdempotencyKey())
	if err != nil {
		return nil, err
	}
	return refundToProto(rf), nil
}

// GetPaymentIntent and ListPaymentIntents are read/oversight endpoints — see
// PaymentPlaneAuth, they're reachable with a management credential as well
// as a merchant API key. client_secret drives a channel's own client-side
// confirmation step (e.g. Stripe's PaymentIntent client_secret) and is only
// meaningful, and only safe to hand out, at the moment of Create/Confirm/
// Capture — a stale copy replayed off a read endpoint is exactly the kind of
// secret an oversight-only caller shouldn't be able to fetch.
func (s *PaymentService) GetPaymentIntent(ctx context.Context, req *v1.GetPaymentIntentRequest) (*v1.PaymentIntent, error) {
	pi, err := s.payments.GetPaymentIntent(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	proto := paymentIntentToProto(pi)
	proto.ClientSecret = ""
	return proto, nil
}

func (s *PaymentService) ListPaymentIntents(ctx context.Context, req *v1.ListPaymentIntentsRequest) (*v1.ListPaymentIntentsReply, error) {
	status := ""
	if req.GetStatus() != v1.PaymentStatus_PAYMENT_STATUS_UNSPECIFIED {
		for k, v := range paymentStatusToProtoMap {
			if v == req.GetStatus() {
				status = k
				break
			}
		}
	}
	items, total, err := s.payments.ListPaymentIntents(ctx, req.GetStoreId(), status, int(req.GetPage()), int(req.GetPageSize()))
	if err != nil {
		return nil, err
	}
	out := &v1.ListPaymentIntentsReply{Total: total}
	for i := range items {
		proto := paymentIntentToProto(&items[i])
		proto.ClientSecret = ""
		out.Items = append(out.Items, proto)
	}
	return out, nil
}

func (s *PaymentService) GetEligiblePaymentMethods(ctx context.Context, req *v1.GetEligiblePaymentMethodsRequest) (*v1.GetEligiblePaymentMethodsReply, error) {
	methods, err := s.payments.GetEligiblePaymentMethods(ctx, req.GetStoreId(), req.GetRegion())
	if err != nil {
		return nil, err
	}
	out := &v1.GetEligiblePaymentMethodsReply{}
	for _, m := range methods {
		em := &v1.EligibleMethod{MethodType: methodTypeToProto(m.MethodType), DisplayName: m.MethodType}
		for _, n := range m.CardNetworks {
			em.CardNetworks = append(em.CardNetworks, cardNetworkToProto(n))
		}
		out.Methods = append(out.Methods, em)
	}
	return out, nil
}

func (s *PaymentService) ListPaymentAttempts(ctx context.Context, req *v1.ListPaymentAttemptsRequest) (*v1.ListPaymentAttemptsReply, error) {
	items, err := s.payments.ListPaymentAttempts(ctx, req.GetPaymentIntentId())
	if err != nil {
		return nil, err
	}
	out := &v1.ListPaymentAttemptsReply{}
	for _, a := range items {
		out.Items = append(out.Items, &v1.PaymentAttempt{
			Id:              uint64(a.ID),
			PaymentIntentId: a.PaymentIntentID,
			ChannelId:       a.ChannelID,
			RoutingRuleId:   a.RoutingRuleID,
			Seq:             int32(a.Seq),
			Outcome:         a.Outcome,
			FailureReason:   a.FailureReason,
			LatencyMs:       a.LatencyMs,
			CreatedAt:       rfc3339(a.CreatedAt),
		})
	}
	return out, nil
}
