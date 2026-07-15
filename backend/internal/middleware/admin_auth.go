package middleware

import (
	"context"

	kmiddleware "github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"

	"github.com/adcwb/payment-gateway/internal/biz"
)

// AdminAuth resolves a management-plane principal: the bootstrap admin token
// or an admin API key (pk-adm-*) — mirrors ai-gateway's admin_auth.go, minus
// the OIDC/session branch (docs/design/03's stated P0 scope cut). Applied
// selectively to ChannelService/RoutingService/MerchantService/AuthService.
func AdminAuth(auth *biz.AuthUseCase, bootstrapToken string) kmiddleware.Middleware {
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
			if p, ok := auth.ResolveBootstrap(token, bootstrapToken); ok {
				return handler(WithPrincipal(ctx, p), req)
			}
			p, err := auth.ResolveAdminKey(ctx, token)
			if err != nil {
				return nil, err
			}
			return handler(WithPrincipal(ctx, p), req)
		}
	}
}
