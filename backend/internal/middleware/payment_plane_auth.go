package middleware

import (
	"context"

	kmiddleware "github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"

	"github.com/adcwb/payment-gateway/internal/biz"
)

// PaymentPlaneAuth accepts either a merchant API key (sk-pay-*) or a
// management-plane credential (bootstrap admin token / admin key) on
// PaymentService calls. This lets the console read transactions for
// oversight without a merchant's own secret key, while leaving the actual
// authorization boundary where it belongs: mutation handlers
// (CreatePaymentIntent/Confirm/Capture/Cancel/RefundPayment) all resolve
// merchantID via middleware.APIKeyFromCtx, which an admin-only principal
// never populates — so an admin-token caller can list/read transactions but
// still cannot move money through this plane, only a real API key can.
func PaymentPlaneAuth(merchants *biz.MerchantUseCase, auth *biz.AuthUseCase, bootstrapToken string) kmiddleware.Middleware {
	return func(handler kmiddleware.Handler) kmiddleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return nil, biz.ErrUnauthorized
			}
			token := extractBearer(tr.RequestHeader().Get("Authorization"))
			if token == "" {
				return nil, biz.ErrUnauthorized
			}
			if key, err := merchants.ResolveAPIKey(ctx, token); err == nil {
				return handler(WithAPIKey(ctx, key), req)
			}
			if p, ok := auth.ResolveBootstrap(token, bootstrapToken); ok {
				return handler(WithPrincipal(ctx, p), req)
			}
			if p, err := auth.ResolveAdminKey(ctx, token); err == nil {
				return handler(WithPrincipal(ctx, p), req)
			}
			return nil, biz.ErrAPIKeyInvalid
		}
	}
}
