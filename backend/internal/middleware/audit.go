package middleware

import (
	"context"
	"encoding/json"

	kmiddleware "github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/transport"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
)

type auditSpec struct{ action, entityType string }

// auditableOps maps a proto RPC operation path to the (action, entityType)
// recorded in pay_admin_audit_logs — wiring AuthUseCase.WriteAudit, which
// previously had zero call sites, into every state-changing management RPC
// (docs/superpowers/specs/2026-07-15-payment-channel-refactor-design.md Part
// I §4). Read-only RPCs (Get/List) are deliberately absent: audit exists to
// answer "who changed what", not to log every read.
var auditableOps = map[string]auditSpec{
	"/payment.v1.ChannelService/CreateChannel": {"create", "channel"},
	"/payment.v1.ChannelService/UpdateChannel": {"update", "channel"},
	"/payment.v1.ChannelService/DeleteChannel": {"delete", "channel"},

	"/payment.v1.RoutingService/CreateRoutingRule": {"create", "routing_rule"},
	"/payment.v1.RoutingService/UpdateRoutingRule": {"update", "routing_rule"},
	"/payment.v1.RoutingService/DeleteRoutingRule": {"delete", "routing_rule"},

	"/payment.v1.MerchantService/CreateMerchant": {"create", "merchant"},
	"/payment.v1.MerchantService/UpdateMerchant": {"update", "merchant"},
	"/payment.v1.MerchantService/DeleteMerchant": {"delete", "merchant"},
	"/payment.v1.MerchantService/CreateStore":    {"create", "store"},
	"/payment.v1.MerchantService/CreateAPIKey":   {"create", "api_key"},
	"/payment.v1.MerchantService/RevokeAPIKey":   {"revoke", "api_key"},

	"/payment.v1.AuthService/CreateAdminUser": {"create", "admin_user"},
	"/payment.v1.AuthService/CreateAdminKey":  {"create", "admin_key"},
}

type identifiable interface{ GetId() string }

// Audit appends one pay_admin_audit_logs row per successful call matched in
// auditableOps. Must run after AdminAuth in the middleware chain (same
// selector prefixes, listed later) so PrincipalFromCtx is already populated.
func Audit(auth *biz.AuthUseCase) kmiddleware.Middleware {
	return func(handler kmiddleware.Handler) kmiddleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			reply, err := handler(ctx, req)
			if err != nil {
				return reply, err
			}
			tr, ok := transport.FromServerContext(ctx)
			if !ok {
				return reply, err
			}
			spec, ok := auditableOps[tr.Operation()]
			if !ok {
				return reply, err
			}
			principal := "unknown"
			if p, ok := PrincipalFromCtx(ctx); ok {
				principal = p.Subject
			}
			auth.WriteAudit(ctx, principal, spec.action, spec.entityType, entityID(req, reply), auditMetadata(req))
			return reply, err
		}
	}
}

// entityID resolves the audited entity's ID: from the reply when the RPC
// returns the entity itself (Create/Update), falling back to the request
// (Delete/Revoke requests carry the target ID, their reply is empty). Two
// merchant.proto replies wrap the entity one level down (APIKeyCreated.key,
// AdminKeyCreated.key) and get an explicit case.
func entityID(req, reply any) string {
	switch v := reply.(type) {
	case identifiable:
		return v.GetId()
	case *v1.APIKeyCreated:
		return v.GetKey().GetId()
	case *v1.AdminKeyCreated:
		return v.GetKey().GetId()
	}
	if v, ok := req.(identifiable); ok {
		return v.GetId()
	}
	return ""
}

// auditMetadata returns a compact, secret-free JSON summary of what changed.
// Channel create/update requests carry a credentials map — only the *key
// names* submitted are recorded, matching the console's
// configuredCredentialKeys contract; values are never written to the audit
// log.
func auditMetadata(req any) []byte {
	type credentialKeyed interface{ GetCredentials() map[string]string }
	if ck, ok := req.(credentialKeyed); ok {
		keys := make([]string, 0, len(ck.GetCredentials()))
		for k := range ck.GetCredentials() {
			keys = append(keys, k)
		}
		if len(keys) > 0 {
			b, _ := json.Marshal(map[string]any{"credentialKeys": keys})
			return b
		}
	}
	return nil
}
