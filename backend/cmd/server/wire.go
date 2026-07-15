//go:build wireinject

package main

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	kratosgrpc "github.com/go-kratos/kratos/v2/transport/grpc"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/google/wire"
	"gorm.io/gorm"

	"github.com/adcwb/payment-gateway/internal/biz"
	"github.com/adcwb/payment-gateway/internal/biz/channel"
	"github.com/adcwb/payment-gateway/internal/biz/eventbus"
	"github.com/adcwb/payment-gateway/internal/conf"
	"github.com/adcwb/payment-gateway/internal/data"
	"github.com/adcwb/payment-gateway/internal/data/model"
	"github.com/adcwb/payment-gateway/internal/server"
	"github.com/adcwb/payment-gateway/internal/service"
)

func provideDatabase(bc *conf.Bootstrap) *conf.Database { return &bc.Database }
func provideRedis(bc *conf.Bootstrap) *conf.Redis       { return &bc.Redis }
func provideEncryptionKey(bc *conf.Bootstrap) []byte    { return []byte(bc.System.EncryptionKey) }

// provideChannelRegistry registers every shipped adapter. Adding a new
// channel kind means adding one Register call here — no other code changes
// (see CONTRIBUTING.md's "Adding a payment channel adapter").
func provideChannelRegistry() *channel.Registry {
	r := channel.NewRegistry()
	r.Register(model.ChannelKindStripe, channel.NewStripeAdapter())
	r.Register(model.ChannelKindAlipay, channel.NewAlipayMockAdapter())
	r.Register(model.ChannelKindWeChatPay, channel.NewWeChatPayMockAdapter())
	r.Register(model.ChannelKindPayPal, channel.NewPayPalMockAdapter())
	r.Register(model.ChannelKindUnionPay, channel.NewUnionPayMockAdapter())
	r.Register(model.ChannelKindCrossBorderSpecialist, channel.NewCrossBorderSpecialistMockAdapter())
	r.Register(model.ChannelKindCryptoProcessor, channel.NewCryptoProcessorMockAdapter())
	return r
}

func provideEventBus(db *gorm.DB, logger log.Logger) *eventbus.Bus {
	b := eventbus.NewBus(db, logger)
	b.RegisterSink(eventbus.NewWebhookSink(db), 5*time.Second)
	return b
}

func newApp(logger log.Logger, gs *kratosgrpc.Server, hs *kratoshttp.Server, ms *server.MetricsServer, bus *eventbus.Bus) *kratos.App {
	return kratos.New(
		kratos.Name("payment-gateway"),
		kratos.Logger(logger),
		kratos.Server(gs, hs, ms.Server),
		// AfterStop (not BeforeStop): must run after the HTTP/gRPC servers
		// have already stopped accepting/draining requests, so nothing can
		// still be calling bus.Publish concurrently with Close's
		// close(b.ch) — see Bus.Close's doc comment.
		kratos.AfterStop(func(ctx context.Context) error {
			return bus.Close(ctx)
		}),
	)
}

func wireApp(bc *conf.Bootstrap, logger log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		provideDatabase,
		provideRedis,
		provideEncryptionKey,
		provideChannelRegistry,
		provideEventBus,
		data.NewDB,
		data.NewRedis,
		biz.ProviderSet,
		service.ProviderSet,
		server.ProviderSet,
		newApp,
	))
}
