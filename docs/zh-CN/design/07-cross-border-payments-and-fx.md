# D07 · 跨境支付与汇率

> [English](../../design/07-cross-border-payments-and-fx.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0（网关自行报价汇率：P2，默认不计划实现）

## 背景

持境外发卡银行卡的客户付款（或商户跨境销售）与"哪个地区展示哪些支付方式"是两个截然不同的问题——后者是可用性/交互问题，前者是合规与结算路由问题。将两者混为一谈是本设计早期历史中的一个失误（参见方案的修订记录），本文档的存在就是为了在代码中把这个区分明确固定下来。

## 决策

**判定方式**（`internal/biz/binlookup.go`）：`IsCrossBorder(cardIssuingCountry, merchantCountry)` 本身只是一次简单的不等比较——真正关键的是*发卡国信息从哪里来*。优先级顺序：（1）渠道自身在授权后回传的卡片元数据（Stripe 会返回 `ChargePaymentMethodDetailsCard.Country`——参见 `internal/biz/channel/stripe.go` 中的 `stripePIToAuthorizeResult`），（2）对不提供该信息的渠道，使用 `LookupCardIssuingCountry` 的小型示例性 BIN 前缀表作为兜底。未知发卡国默认判定为**非**跨境——这是一个保守选择，会路由到更便宜的境内链路而非假设走更昂贵的跨境路径，并记录日志以便运营商逐步完善兜底表。

**两阶段跨境判定**：`ConfirmPaymentIntent`（`internal/biz/payment.go`）先用调用渠道*之前*已知的发卡国信息（对一个全新令牌来说通常一无所知）解析路由链，待渠道返回真实卡片元数据*之后*，再重新判定一次 `IsCrossBorder`——最终落库的 `is_cross_border` 标志反映授权后的权威值，即便路由本身在确认时只能依据当时已知的信息做出渠道选择决策。

**基于能力位的渠道过滤**（见 [D01](01-channel-adapters-and-routing.md)）：`ChannelAdapter` 的 `Capabilities.SupportsCrossBorder` 与 `SupportedIssuingRegions` 决定路由器是否会为一笔跨境交易考虑该渠道。mock 的 `cross_border_specialist` 渠道类型（`internal/biz/channel/mock.go`）专门用来模拟一个已持有跨境结售汇资质的 Airwallex/连连/PingPong 形态收单机构——一条 `cross_border_scope = cross_border_only` 的 `RoutingRule` 应该指向这样的渠道，而非一个只做境内清算的渠道。

**汇率委托**：`CaptureResult.SettlementAmount`/`SettlementFxRate`（`internal/biz/channel/adapter.go`）就是渠道回传的原始数据——网关从不自行报价汇率。`PayPaymentIntent.SettlementAmountMinor`/`SettlementCurrency`/`SettlementFxRate`（`internal/data/model/payment_intent.go`）原样记录渠道给出的数字；一笔捕获对应的账本分录会把原始交易金额/币种与渠道回传的结算金额/币种并列记录，而不强行做单一币种换算。

**合规信息透传**：`PaymentIntent.purpose_code`（proto + `PayPaymentIntent.PurposeCode`）是商户在创建时可选提供的字段，会透传给渠道——某些司法辖区的跨境支付试点要求申报交易性质，供渠道自身的外汇报备使用。网关负责透传，报备义务留在持牌渠道一侧。

## 影响

- BIN 查询兜底表确实很小、仅具示例性质（`internal/biz/binlookup.go` 自己的注释也这么说）——它不能替代真正的 BIN 数据库。依赖不提供卡片发卡地元数据的渠道的运营商，应该在 `LookupCardIssuingCountry` 后面接入一个真正的 BIN 数据提供方，而不是假设随附的表已经达到生产级别。
- 不存在网关自行报价汇率/统一结算币种的模式，且默认也不计划实现——希望无论渠道如何都用统一币种查看每笔交易的商户，需要自行基于本网关已经记录的逐笔结算字段构建这层报表，或者等待需求足够多时在 P2 重新评估。
