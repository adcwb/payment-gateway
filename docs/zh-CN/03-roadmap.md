# 03 · 路线图

> [English](../03-roadmap.md) · [payment-gateway 文档集](README.md)的一部分

按能力阶段而非日历日期组织。每个阶段都列出一条退出标准——进入下一阶段前必须成立的事实。

## P0 —— 编排核心（本次初始构建）

**目标：** 商户可以接受一笔真实的 Stripe 银行卡/Apple Pay/Google Pay 支付，并可针对其余每种支付方式对着 mock 渠道完整走通整个生命周期，具备地区/跨境路由、账本与 webhook——端到端、自托管、单一二进制。

- 商户/门店/API 密钥层级、管理员鉴权（引导令牌 + 管理员密钥）
- `ChannelAdapter` 接口 + 基于能力位的路由 + 熔断器
- Stripe 适配器（银行卡/Apple Pay/Google Pay）完整接入；其余五种渠道类型对齐同一接口做 mock
- 支付生命周期状态机 + 幂等 + 双式记账账本
- 入站 webhook 验签/归一化 + 出站商户事件总线
- 跨境判定（渠道返回的卡片元数据 + BIN 兜底）驱动路由
- Apple Pay 域名验证 + 设备能力探测（客户端 + 服务端）
- 商户控制台（渠道、路由规则、交易、退款、用户）
- 结算组件（支付方式可用性查询 + 设备端过滤）
- gRPC + HTTP 双协议，proto-first
- Compose/Helm 部署，CI（vet/test/lint/build/docker/postgres-smoke），发布自动化

**退出标准：** `go test ./...` 全绿，一笔真实的 Stripe 测试模式银行卡交易能通过 HTTP API 走完 create→confirm→capture→refund，且控制台能从空数据库出发完成配置该流程所需的全部 CRUD 操作。

## P1 —— 生产环境加固

- 可发布密钥方案，使结算组件永远不需要在客户端持有商户密钥。
- 第二个真实渠道适配器（支付宝或 PayPal），证明适配器接口具备泛化能力。
- 支付相关的 Prometheus 指标（按渠道的成功率、时延、熔断状态、按地区的跨境交易量）+ Grafana 仪表盘。
- 按商户范围对列表/读取端点强制执行 RBAC（目前：对任意已认证主体开放，与 ai-gateway 在同阶段的 D04 存在同样的缺口）。
- 控制台的 OIDC/SSO 会话登录（对齐 ai-gateway 的 D04）。
- 对账轮询（`ChannelAdapter.QueryStatus`）以覆盖丢失/延迟的 webhook——接口方法已存在，但尚无定时调用者。
- ai-gateway 集成：ai-gateway 作为 `PaymentService` 的 gRPC 客户端完成余额充值（见 [D11](design/11-ai-gateway-integration.md)）——代码改动落在 ai-gateway 仓库，而非本仓库。

## P2 —— 规模与广度

- 随运营商沙箱凭证逐步就绪，补齐剩余的真实渠道适配器（微信支付、银联、跨境专业渠道、加密货币处理商）。
- 在已支持的单次全额/部分捕获之外支持多次部分捕获。
- 商户可配置的 webhook 重试/退避策略（目前：固定轮询间隔，未暴露指数退避调优）。
- 具备 KYC/AML 意识的商户准入流程（目前：简单 CRUD）。
- 为希望在多渠道间统一结算币种的商户提供可选的自行报价汇率能力（P0/P1 刻意将汇率完全委托给渠道——见 [D07](design/07-cross-border-payments-and-fx.md)）。
