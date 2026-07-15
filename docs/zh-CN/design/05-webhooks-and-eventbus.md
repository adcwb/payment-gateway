# D05 · Webhook 与事件总线

> [English](../../design/05-webhooks-and-eventbus.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

存在两个容易混淆但截然不同的 webhook 方向：**入站**（PSP 告知本网关某笔支付/退款状态发生变化）与**出站**（本网关以统一格式告知商户自己的后端同样的信息，无论具体是哪个渠道处理了该笔交易）。ai-gateway 的 `internal/biz/eventbus` 已经通用地解决了出站这一半（持久化日志 + 按 sink 游标 + 退避重试），本设计直接复用它。

## 决策

**入站**（`internal/biz/webhook.go` + `internal/service/webhook.go`）：`POST /webhooks/{channelId}` 是一个普通（非 proto）HTTP 路由——PSP 的 webhook 负载格式属于该 PSP，不该由我们在 `.proto` 文件中定义。`WebhookUseCase.HandleWebhook` 查找对应渠道，调用其适配器的 `VerifyWebhook(cfg, r, body)`（Stripe：通过 `webhook.ConstructEvent` 做真实的 HMAC 签名校验；mock 渠道：空操作，标记为 TODO），再调用 `ParseWebhookEvent(body)` 得到归一化的 `channel.WebhookEvent{Type, ChannelReference, Status, ...}`，最后交给 `PaymentUseCase.ApplyWebhookEvent`（与生命周期异步路径共用的同一个入口——见 [D02](02-payment-lifecycle-and-ledger.md)）。

**出站**（`internal/biz/eventbus/`）：`Bus.Publish(eventType, merchantID, payload)` 是非阻塞的（队列满时丢弃事件并记录警告日志——出站通知不是支付安全保证，账本与支付意图状态才是），并通过一个写入 goroutine 将每个事件持久化到 `pay_event_log`。`WebhookSink`（`internal/biz/eventbus/webhook_sink.go`）从自己保存的游标（`pay_event_cursors`）向前轮询，并向该商户每一个已启用的 `PayMerchantWebhookEndpoint` 发送 HMAC-SHA256 签名的负载（`X-Payment-Gateway-Signature`）；投递失败会暂停该 sink 的游标推进直到下一次轮询，而不是丢弃事件。

**事件类型**：`payment.succeeded`/`payment.failed`/`refund.succeeded`/`refund.failed`（`internal/data/model/webhook_event.go`），从 `PaymentUseCase.recordLedgerAndEvent` 与退款流程中发布。

## 影响

- 入站*mock*渠道 webhook 的签名校验被明确标注为空操作（`MockAdapter.VerifyWebhook`）——用于本地开发/针对 mock 适配器测试没问题，但真实接入必须在上生产前实现真正的验签，正如接口契约本身所暗示的那样。
- 出站方向目前没有死信队列或最大重试次数上限——一个永久不可达的商户端点会让该 sink 的游标永远暂停（后续事件会排在它后面，而不是被跳过）。P0 阶段可接受；商户可配置的重试/退避策略列为 P2 项（见 [03-roadmap.md](../03-roadmap.md)）。
