# 02 · 差距分析

> [English](../02-gap-analysis.md) · [payment-gateway 文档集](README.md)的一部分

截至初版（P0）构建的如实盘点。成熟度：✅ 已实现并测试 · 🟡 部分完成 · 🔴 仅完成设计。

| 能力 | 状态 | 备注 |
| --- | --- | --- |
| 商户 → 门店 → API 密钥层级 | ✅ | `internal/biz/merchant.go`；密钥 SHA-256 哈希存储，明文仅展示一次 |
| 支付渠道注册表 + 能力位 | ✅ | `internal/biz/channel/adapter.go` + `channel_admin.go`；凭证 AES-256-GCM 落库加密 |
| 地区 + 跨境 + 方式路由 | ✅ | `internal/biz/routing_admin.go`（`ResolveChannelChain`）+ `internal/biz/router.go`（熔断、加权排序） |
| 支付生命周期状态机 | ✅ | `internal/biz/payment.go`：created → confirm（路由并授权）→ capture → settle；另有取消/退款分支 |
| 幂等性 | ✅ | `CreatePaymentIntent`/`RefundPayment` 均通过 `idempotencyKey` 借助 `INSERT ... ON CONFLICT DO NOTHING` 去重 |
| 双式记账风格账本 | ✅ | `internal/biz/ledger.go`——只增不改，按（支付意图，分录类型）幂等 |
| 跨境判定 | 🟡 | `IsCrossBorder`/`LookupCardIssuingCountry`（`internal/biz/binlookup.go`）——BIN 表只是示例性的兜底方案，并非持牌 BIN 数据库；生产部署应依赖渠道自身返回的卡片元数据（Stripe 会提供），并将该表视为一个已声明的临时方案 |
| Stripe 渠道适配器（银行卡 + Apple Pay + Google Pay） | ✅ | `internal/biz/channel/stripe.go`——真实的 PaymentIntents API 集成，可用真实 Stripe 测试密钥在沙箱中验证 |
| 支付宝 / 微信支付 / PayPal / 银联 / 跨境专业渠道 / 加密货币处理商适配器 | 🔴 | `internal/biz/channel/mock.go`——完整实现了 `ChannelAdapter` 接口与真实的能力位声明，但始终返回成功；要接入其中任何一个的真实商户账号，都需要该运营商自己的沙箱凭证，本环境不具备 |
| 入站 webhook 验签与归一化 | ✅ | `internal/biz/webhook.go` + 各适配器的 `VerifyWebhook`/`ParseWebhookEvent`；Stripe 的是真实实现（`webhook.ConstructEvent`），mock 渠道接受未签名的负载 |
| 出站商户事件总线 | ✅ | `internal/biz/eventbus`——持久化日志 + 按 sink 游标 + HMAC 签名 webhook sink，移植自 ai-gateway 的 `internal/biz/eventbus` |
| Apple Pay 域名验证文件 | ✅ | 静态路由，`internal/service/webhook.go` 的 `AppleDomainAssociationHandler` |
| Apple Pay/Google Pay 设备能力探测 | ✅ | `checkout-widget/src/apple-pay.ts` / `google-pay.ts` |
| 管理员鉴权（引导令牌 + 管理员 API 密钥） | ✅ | `internal/biz/auth.go` + `internal/middleware/admin_auth.go` |
| OIDC/SSO 会话登录 | 🔴 | 在 [D03](design/03-multi-tenancy-and-auth.md) 中记录为 P1 后续项，对齐 ai-gateway 的 D04——本版本未实现 |
| RBAC 强制执行 | 🟡 | 角色/等级已存在（`biz.Role`）；列表/读取端点目前对任意已认证主体开放（与 ai-gateway 在同阶段的已知缺口一致），仅计划用于未来增量中命名的变更类操作 |
| 结算组件的可发布密钥方案 | 🔴 | `GET /v1/checkout/methods` 目前与其他所有 `PaymentService` 调用共用同一个商户密钥——**不能安全地嵌入客户端**。记录于 [D09](design/09-web-console-and-checkout-widget.md) 及 checkout-widget 自身的 README |
| 商户控制台（Vite + React + TS） | ✅ | 仪表盘、商户/门店、API 密钥、渠道、路由规则、交易（含退款操作）、用户与管理密钥 |
| 结算组件 | 🟡 | 支付方式可用性查询 + 设备能力过滤 + 按钮渲染；尚未驱动真正的 Stripe Elements/Payment Request 挂载（按其 README 留给宿主页面处理） |
| gRPC + HTTP 双协议 | ✅ | Proto-first（`api/payment/v1/*.proto`），Kratos 原生 `transport/grpc` + `transport/http`，同一实现同时注册两种协议 |
| 指标/链路追踪 | 🟡 | 仅默认 Prometheus Go 运行时指标（`promhttp.Handler()`）；尚无支付相关业务指标（成功率、渠道时延、熔断状态）——见 [D08](design/08-observability.md) |
| 多数据库（mysql/postgres/sqlite） | ✅ | 与 ai-gateway 相同的 `openDialector` 模式 |
| 部署（compose + Helm） | ✅ | `deploy/compose`、`deploy/helm/payment-gateway` |
| CI（vet/test/lint/frontend/checkout-widget/docker/postgres-smoke） | ✅ | `.github/workflows/ci.yml` |
| 发布（交叉编译 + GHCR + GitHub Release） | ✅ | `.github/workflows/release.yml` |
| ai-gateway 集成 | 🔴 | 仅完成设计——见 [D11](design/11-ai-gateway-integration.md)；本次构建未对 ai-gateway 仓库做任何代码改动 |
| KYC/AML 商户准入 | 🔴 | 商户创建目前是简单 CRUD，没有身份核验流程 |
| 网关自行报价汇率 / 统一结算币种 | 🔴 | 刻意排除在范围之外——见 [D07](design/07-cross-border-payments-and-fx.md) |

## 下一步优先关闭什么

优先关闭 🟡 行，再考虑 🔴 行：

1. 可发布密钥方案（解锁结算组件的安全嵌入）。
2. 第二个真实渠道适配器（支付宝或 PayPal，视哪个能获取开发者沙箱而定），验证适配器接口能否泛化到 Stripe 之外。
3. 支付相关的 Prometheus 指标 + Grafana 仪表盘。
4. 按商户范围对列表/读取端点强制执行 RBAC。
