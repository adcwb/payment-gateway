package server

import (
	"time"

	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	kgrpc "github.com/go-kratos/kratos/v2/transport/grpc"

	v1 "github.com/adcwb/payment-gateway/api/payment/v1"
	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/conf"
	"github.com/adcwb/payment-gateway/internal/middleware"
	"github.com/adcwb/payment-gateway/internal/service"
)

// NewGRPCServer builds the Kratos gRPC transport — this is the "real gRPC"
// requirement (ai-gateway, by contrast, only ever uses gRPC as an outbound
// client): the same five proto services register here as native gRPC
// methods, letting ai-gateway (or any other internal caller) talk to
// PaymentService directly instead of through HTTP/JSON.
func NewGRPCServer(
	c *conf.Bootstrap,
	auth *biz.AuthUseCase,
	merchants *biz.MerchantUseCase,
	paymentSvc *service.PaymentService,
	channelSvc *service.ChannelService,
	routingSvc *service.RoutingService,
	merchantSvc *service.MerchantService,
	authSvc *service.AuthService,
) *kgrpc.Server {
	paymentAuth := selector.Server(middleware.PaymentPlaneAuth(merchants, auth, c.System.AdminToken)).
		Prefix("/payment.v1.PaymentService/").Build()
	adminPrefixes := []string{"/payment.v1.ChannelService/", "/payment.v1.RoutingService/", "/payment.v1.MerchantService/", "/payment.v1.AuthService/"}
	adminAuth := selector.Server(middleware.AdminAuth(auth, c.System.AdminToken)).Prefix(adminPrefixes...).Build()
	// audit runs after adminAuth (listed later) so PrincipalFromCtx is populated.
	audit := selector.Server(middleware.Audit(auth)).Prefix(adminPrefixes...).Build()

	opts := []kgrpc.ServerOption{
		kgrpc.Middleware(recovery.Recovery(), paymentAuth, adminAuth, audit),
		kgrpc.Timeout(15 * time.Second),
	}
	if c.Server.GRPC.Addr != "" {
		opts = append(opts, kgrpc.Address(c.Server.GRPC.Addr))
	}
	srv := kgrpc.NewServer(opts...)

	v1.RegisterPaymentServiceServer(srv, paymentSvc)
	v1.RegisterChannelServiceServer(srv, channelSvc)
	v1.RegisterRoutingServiceServer(srv, routingSvc)
	v1.RegisterMerchantServiceServer(srv, merchantSvc)
	v1.RegisterAuthServiceServer(srv, authSvc)

	return srv
}
