package server

import (
	nethttp "net/http"
	"time"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"gorm.io/gorm"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/conf"
	"github.com/adcwb/payment-gateway/internal/console"
	"github.com/adcwb/payment-gateway/internal/middleware"
	"github.com/adcwb/payment-gateway/internal/service"
)

// NewHTTPServer builds the Kratos HTTP transport: every proto-defined service
// registers its own REST routes (via google.api.http annotations →
// protoc-gen-go-http), plus a handful of plain (non-proto) routes for inbound
// PSP webhooks and the Apple Pay domain verification file.
func NewHTTPServer(
	c *conf.Bootstrap,
	db *gorm.DB,
	auth *biz.AuthUseCase,
	merchants *biz.MerchantUseCase,
	webhooks *biz.WebhookUseCase,
	paymentSvc *service.PaymentService,
	channelSvc *service.ChannelService,
	routingSvc *service.RoutingService,
	merchantSvc *service.MerchantService,
	authSvc *service.AuthService,
) *khttp.Server {
	paymentAuth := selector.Server(middleware.PaymentPlaneAuth(merchants, auth, c.System.AdminToken)).
		Prefix("/payment.v1.PaymentService/").Build()
	adminPrefixes := []string{"/payment.v1.ChannelService/", "/payment.v1.RoutingService/", "/payment.v1.MerchantService/", "/payment.v1.AuthService/"}
	adminAuth := selector.Server(middleware.AdminAuth(auth, c.System.AdminToken)).Prefix(adminPrefixes...).Build()
	// audit runs after adminAuth (listed later) so PrincipalFromCtx is populated.
	audit := selector.Server(middleware.Audit(auth)).Prefix(adminPrefixes...).Build()

	opts := []khttp.ServerOption{
		khttp.Middleware(recovery.Recovery(), paymentAuth, adminAuth, audit),
		// Kratos's own default is 1s, too short for a channel adapter call
		// (a real PSP round trip, or Redis retries on a down instance) to
		// ever complete within — see the data.NewRedis comment on the other
		// half of this timeout budget.
		khttp.Timeout(15 * time.Second),
	}
	if c.Server.HTTP.Addr != "" {
		opts = append(opts, khttp.Address(c.Server.HTTP.Addr))
	}
	srv := khttp.NewServer(opts...)

	v1.RegisterPaymentServiceHTTPServer(srv, paymentSvc)
	v1.RegisterChannelServiceHTTPServer(srv, channelSvc)
	v1.RegisterRoutingServiceHTTPServer(srv, routingSvc)
	v1.RegisterMerchantServiceHTTPServer(srv, merchantSvc)
	v1.RegisterAuthServiceHTTPServer(srv, authSvc)

	r := srv.Route("/")
	r.POST("/webhooks/{channelId}", service.WebhookHandler(webhooks))
	r.GET("/.well-known/apple-developer-merchantid-domain-association",
		service.AppleDomainAssociationHandler(c.System.ApplePayDomainAssociationFile))
	r.GET("/healthz", func(ctx khttp.Context) error { return ctx.String(200, "ok") })
	r.GET("/readyz", func(ctx khttp.Context) error {
		sqlDB, err := db.DB()
		if err != nil || sqlDB.PingContext(ctx) != nil {
			return ctx.String(503, "database unreachable")
		}
		return ctx.String(200, "ok")
	})

	srv.HandlePrefix("/console/", nethttp.StripPrefix("/console/", console.Handler()))

	return srv
}
