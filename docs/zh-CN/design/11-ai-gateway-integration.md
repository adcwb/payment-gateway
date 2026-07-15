# D11 · ai-gateway 集成

> [English](../../design/11-ai-gateway-integration.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P1

## 背景

payment-gateway 的部分立项初衷，就是为姊妹项目 [ai-gateway](https://github.com/adcwb/ai-gateway) 提供一套真实的支付后端，用于预付费余额充值（ai-gateway 的 D03 计费设计将"支付网关"列为 🔴 仅完成设计的能力）。本文档规定这一集成应如何进行——**本次构建未对 ai-gateway 仓库做任何代码改动**；这是面向未来某个 ai-gateway 仓库 PR 的前瞻性设计。

## 决策（提议方案）

**集成方向**：ai-gateway 是 payment-gateway `PaymentService` 的*客户端*，而非反过来。ai-gateway 的 `BillingManager`（`ai-gateway/internal/biz/billing.go`）应新增一条充值路径：

1. 调用 `payment.v1.PaymentService/CreatePaymentIntent`（gRPC，因为两个服务都是 Go 编写，对于服务间调用而言 gRPC 是开销更低的传输方式——参见 [D01](01-channel-adapters-and-routing.md) 中把"真正的 gRPC"作为本项目区别于 ai-gateway 自身"gRPC 仅作出站客户端"模式的定位），携带充值金额与该租户所在地区，使用为 ai-gateway 自身配置的商户 API 密钥鉴权。
2. 将返回的 `client_secret`（用于银行卡类充值的 Stripe 客户端确认）或跳转链接（用于钱包类方式）呈现给 ai-gateway 自己的控制台。
3. 注册一个 webhook 端点（`PayMerchantWebhookEndpoint`，见 [D05](05-webhooks-and-eventbus.md)），指向 ai-gateway 新增的路由，例如 `POST /ai/gateway/billing/payment-webhook`。
4. 收到 `payment.succeeded` 事件后，调用 `BillingManager` 现有的账本入账路径（与手动充值共用同一条）以结算金额入账——以该事件的支付意图 ID 做幂等，复用 ai-gateway 现有的幂等账本分录模式。

**为何这一次调用用 gRPC 而非 HTTP**：这是同一运营商掌控的两个 Go 二进制之间的内部服务间调用——不涉及浏览器，也不需要 JSON 的人类可读性，这也是整个系统中唯一一次真正用到 `payment.v1` 原生 gRPC 传输（而非其 HTTP 镜像）确有意义的调用，恰好对应本项目立项时"支持真正的 gRPC"这一诉求。

**商户身份**：ai-gateway 会被登记为 payment-gateway 数据模型中的一个 `PayMerchant`（它自己的租户），如果多个 ai-gateway 部署环境共用同一个 payment-gateway 实例，则每个环境对应一个 `PayStore`（例如 "ai-gateway-prod"、"ai-gateway-staging"）。

## 影响

- 这是一份设计文档，而非已交付的功能——落地它需要在 `ai-gateway` 仓库中提交对应的 PR（新增充值处理器、新增 webhook 路由、新增对 `payment-gateway/api/payment/v1` 的 gRPC 客户端依赖），目前尚未编写。
- 跨境场景在这里同样适用：一个 ai-gateway 租户用境外银行卡充值，正是 [D07](07-cross-border-payments-and-fx.md) 所描述的跨境场景——ai-gateway 自身的计费币种处理逻辑需要能够对账 payment-gateway 渠道回传的结算币种，而不能假设充值总是落在租户的名义币种上。
