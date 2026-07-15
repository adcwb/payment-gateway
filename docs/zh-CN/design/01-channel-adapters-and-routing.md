# D01 · 渠道适配器与路由

> [English](../../design/01-channel-adapters-and-routing.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

payment-gateway 需要通过结构迥异的后端接受支付——一家收单机构（Stripe）、地区性钱包（支付宝/微信支付/PayPal）、一个自身没有跨境能力的卡组织（银联）、一个专门处理跨境结算的专业渠道，以及一个加密货币处理商。ai-gateway 用一套 Provider→Model 索引和基于 Redis 的熔断器（`backend/internal/biz/router.go`）解决了类似问题（多个 AI 提供方、一套调用约定）。本设计移植了这套模式，而非另起炉灶。

## 决策

**`ChannelAdapter` 接口**（`internal/biz/channel/adapter.go`）：每种渠道类型实现 `Authorize`/`Capture`/`Void`/`Refund`/`QueryStatus`/`VerifyWebhook`/`ParseWebhookEvent`，外加一个纯函数式的 `Capabilities(cfg) Capabilities` 方法，声明自己支持什么：

```go
type Capabilities struct {
    SupportedMethods        []MethodType
    SupportedRegions        []string // ISO 国家代码，或 "*"
    SupportedCurrencies     []string
    SupportsCrossBorder     bool
    SupportedIssuingRegions []string
}
```

`Registry`（同一文件）将渠道*类型*字符串（`model.ChannelKindStripe` 等）映射到对应的适配器实现——在 `cmd/server/wire.go` 的 `provideChannelRegistry` 中一次性注册。新增一种渠道类型只需实现该接口并添加一行 `Register` 调用；路由代码永远不需要改动。

**路由**（`internal/biz/routing_admin.go`）：`RoutingRule` 是 `scope(merchant|global) × region × method_type × cross_border_scope → 有序 channel-ID 链`。`ResolveChannelChain` 挑选最匹配的规则（商户级优先于全局、精确地区优先于 `"*"`、明确的跨境范围优先于 `"any"`，最后按 `priority` 数值从小到大），返回其渠道链。

**故障转移/熔断**（`internal/biz/router.go`）：直接移植 ai-gateway 基于 Redis Lua 的熔断状态机（`TryPass`/`ReportResult`，closed→open→half-open，阈值相同），改为以渠道 ID（字符串）而非 Provider ID（uint）为键，且只保留一种加权随机排序策略——`least_latency`/`least_cost` 被刻意未移植（P0 范围裁剪，见"影响"一节）。

**故障转移边界**：`PaymentUseCase.ConfirmPaymentIntent`（`internal/biz/payment.go`）仅在渠道调用本身出错（传输/API 失败——该渠道从未给出客户可见的结果）时才在候选渠道间做故障转移。一旦某个渠道成功完成一次往返调用，无论其返回的结果是什么（已授权/待处理/拒绝），都视为已提交——不会因业务拒绝而做故障转移，与 ai-gateway 的"流式提交规则"（绝不改写客户已经看到的决定）保持一致。

## 影响

- 卡组织（Visa/Mastercard/Amex/银联）不是独立的 `MethodType`——它们是*渠道在授权后回传*的 `card_network` 属性（`AuthorizeResult.CardNetwork`），因为网关本身并不选择网络，卡片本身决定了这一点。
- ai-gateway 路由器中的 `least_latency`/`least_cost` 策略未被移植——本项目的渠道选择只依据能力匹配 + 加权随机 + 熔断健康度。如果运营商需要在支持同一方式/地区的多个渠道间做成本感知路由，可再考虑补充。
- Redis 是软依赖：Redis 不可用会使熔断器"失败开放"（视所有渠道为健康），而不是阻塞结算——参见 `internal/data/data.go` 中刻意调短的 `DialTimeout`/`MaxRetries`（本次构建中发现的一个真实事故：不可达的 Redis 消耗约 9 秒重试时间，足以在失败开放路径生效之前就拖垮 HTTP 服务器自身的请求超时）。
