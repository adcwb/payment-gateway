package biz

import "github.com/google/wire"

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(
	NewMerchantUseCase,
	NewAuthUseCase,
	NewChannelUseCase,
	NewRoutingUseCase,
	NewRouterManager,
	NewLedgerUseCase,
	NewPaymentUseCase,
	NewWebhookUseCase,
)
