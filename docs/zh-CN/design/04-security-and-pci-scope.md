# D04 · 安全与 PCI 合规范围

> [English](../../design/04-security-and-pci-scope.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

本项目做出的最重要的一个产品决策（见 [01-product-vision.md](../01-product-vision.md)）是：payment-gateway 是一个**编排层**，而非收单机构——它从不接收、存储或传输原始卡号（PAN）或 CVV。本文档记录代码中实际强制执行这条边界的机制，而不仅仅是话术上的承诺。

## 决策

**令牌化边界**：每一次 `ChannelAdapter.Authorize` 调用都接收一个 `PaymentMethodToken`（一个不透明字符串）——绝不是卡号。该令牌由渠道自己的客户端 SDK（银行卡+Apple Pay+Google Pay 使用 Stripe Elements / Stripe 的 Payment Request Button）在本网关的 `ConfirmPaymentIntent` 被调用之前就已生成。`checkout-widget/` 明确不自行采集卡片数据（见其 README）——它只渲染支付方式按钮，并将实际采集工作交给渠道的 SDK。

**静态加密**：渠道凭证（`PayChannel.CredentialsEncrypted`）通过 `internal/pkg/aes.go` 做 AES-256-GCM 加密——与 ai-gateway 为 provider/virtual-key 密钥所用的函数完全相同——密钥为 `system.encryption_key`（必须恰好 32 字节，在 `cmd/server/main.go` 启动时校验）。商户 API 密钥与管理员密钥则从不以可逆形式存储——只存储其 SHA-256 哈希（`internal/biz/id.go` 的 `newSecret`/`hashSecret`），明文仅在创建时向调用方展示一次。

**敏感字段脱敏**：数据模型中任何地方都没有 PAN、CVV 或完整磁道数据的字段——`PayPaymentIntent.PaymentMethodToken` 的类型与注释都明确写着"渠道签发的不透明令牌……绝不是原始 PAN"（`internal/data/model/payment_intent.go`）。审计/账本记录只包含渠道流水号、渠道提供的卡品牌/网络元数据，以及发卡国。

**按域名隔离的密钥**：webhook 签名校验使用每渠道各自的密钥（Stripe 用 `credentials["webhook_secret"]`），而非一个平台级共享密钥——某个渠道泄露的 webhook 密钥无法被用来伪造另一个渠道的事件。

## 影响

- 本网关自身的 PCI 姿态，在正确配置的前提下是 SAQ-A——但这是对*本代码*的说法，而非对任何可能部署方式的保证。如果运营商自行接入一个直接接受原始卡片字段（而非通过令牌化 SDK 流程）的渠道适配器，就会打破本文档所述的边界；那应被视为严重安全漏洞，而非受支持的配置方式（见 [SECURITY.md](../../../SECURITY.md)）。
- "渠道提供卡片元数据"这一假设（用于跨境判定，见 [D07](07-cross-border-payments-and-fx.md)）意味着不回传发卡国的渠道会退化到 BIN 查询兜底方案，而该兜底方案是刻意做得比较粗略的——见 D07 的"影响"一节。
