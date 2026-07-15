package middleware

import (
	"context"
	"strings"

	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/data/model"
)

type apiKeyCtxKey struct{}
type principalCtxKey struct{}

func WithAPIKey(ctx context.Context, key *model.PayAPIKey) context.Context {
	return context.WithValue(ctx, apiKeyCtxKey{}, key)
}

func APIKeyFromCtx(ctx context.Context) (*model.PayAPIKey, bool) {
	v, ok := ctx.Value(apiKeyCtxKey{}).(*model.PayAPIKey)
	return v, ok
}

func WithPrincipal(ctx context.Context, p biz.Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey{}, p)
}

func PrincipalFromCtx(ctx context.Context) (biz.Principal, bool) {
	v, ok := ctx.Value(principalCtxKey{}).(biz.Principal)
	return v, ok
}

// extractBearer strips the "Bearer " prefix from an Authorization header
// value; returns the raw value unchanged if there's no such prefix (some
// clients send the bare token).
func extractBearer(authHeader string) string {
	const prefix = "Bearer "
	if strings.HasPrefix(authHeader, prefix) {
		return strings.TrimSpace(authHeader[len(prefix):])
	}
	return strings.TrimSpace(authHeader)
}
