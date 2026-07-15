# D02 · 支付生命周期与账本

> [English](../../design/02-payment-lifecycle-and-ledger.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

一笔支付意图在真正结算前会经历不同状态，每一次状态迁移都需要同时满足幂等（客户端重试或 webhook 重放不应导致重复扣款或重复退款）与可审计（一份只增不改的事件记录，而非仅有当前状态）。

## 决策

**状态机**（`internal/data/model/payment_intent.go`）：

```
created → pending → authorized → captured/settled
                                → failed / canceled / expired
captured → refund_pending → partially_refunded → refunded
```

`CreatePaymentIntent` 只预留一个 ID + 金额 + 地区，刻意**不**在此时选择渠道，因为路由需要卡片的发卡国（来自客户端令牌化步骤）来判定 `is_cross_border`。真正的路由、渠道选择与实际 `Authorize` 调用发生在 `ConfirmPaymentIntent` 中（见 [D01](01-channel-adapters-and-routing.md)）——这是刻意模仿 Stripe 自身 PaymentIntent 流程的两阶段 Create/Confirm 拆分，而非另造一套。

**幂等性**：`CreatePaymentIntent` 与 `RefundPayment` 都要求调用方提供 `idempotencyKey`，并在创建前检查是否已有对应记录（`internal/biz/payment.go`）；使用相同键重复调用会返回原始结果，而不会报错或产生重复记录。

**账本**（`internal/biz/ledger.go`）：每次生命周期迁移（authorize/capture/settle/refund）对应一条只增不改的 `PayLedgerEntry`，各自携带自己的幂等键（生命周期分录为 `<intentID>:<entryType>`，退款分录为 `refund:<refundID>`），通过 `INSERT ... ON CONFLICT DO NOTHING`（GORM `clause.OnConflict`）写入——重放的 webhook 或重复的结算尝试会被静默吸收，而不是重复记账。这里刻意**不是**完整的双式记账 T 型账户（借贷科目对）——它与 ai-gateway 的 `BillingManager` 账本形态相同，足以支撑对账的只增日志，而非通用总账系统。

**异步确认**：钱包跳转、3DS 挑战与加密货币链上确认都不会同步完成。`PaymentUseCase.ApplyWebhookEvent`（`internal/biz/payment.go`）是同步 Confirm/Capture 调用的异步对应物——它按 `channel_reference` 查找支付意图或退款记录，并将渠道回传的结果并入其中，可安全地被重复调用（对一笔已捕获的意图再收到一次 `payment.captured` 事件是无操作）。

## 影响

- 目前还没有对账轮询器（`ChannelAdapter.QueryStatus` 各适配器均已实现，但尚无定时调用者）——一个始终未到达的 webhook 会让某笔意图永远停留在 `pending`/`authorized`，直到运营商手动查询。已列入 P1（见 [03-roadmap.md](../03-roadmap.md)）。
- 退款金额校验通过对已成功退款求和后从已捕获金额中扣减（`internal/biz/payment.go` 的 `RefundPayment`），而非维护一列"剩余可退金额"——正确，但意味着每次退款都多一次 `SUM()` 查询。在当前规模下可接受；如果退款量让这里成为热点路径，值得重新考虑。
