# payment-gateway

> English version see [README.md](README.md)

一个用 Go 编写的自托管**支付编排层**。单一二进制文件，在你的应用与你接入的每一种支付渠道——银行卡（Visa/Mastercard/Amex/银联）、Apple Pay/Google Pay、地区性钱包（支付宝/微信支付/PayPal）以及加密货币——之间，提供统一 API、按地区与跨境状态感知的路由与故障转移、双式记账账本，以及统一的 webhook/事件总线。

**文档：**[产品愿景](docs/zh-CN/01-product-vision.md) · [差距分析](docs/zh-CN/02-gap-analysis.md) · [路线图](docs/zh-CN/03-roadmap.md) · [设计文档集](docs/zh-CN/README.md)

## 特性

- **支付编排，而非收单** —— 从不接收、存储或记录原始卡号/CVV；卡数据由底层渠道自己的 SDK 在客户端完成令牌化，使一个配置正确的部署保持在 PCI **SAQ-A** 级别（[设计文档](docs/design/04-security-and-pci-scope.md)）
- **基于能力位的渠道路由** —— `ChannelAdapter` 声明自己支持什么（方式/地区/币种/跨境/发卡地区）；路由引擎按地区 + 支付方式 + 跨境状态过滤，配备所有实例共享的基于 Redis 的熔断器与加权故障转移（[设计文档](docs/design/01-channel-adapters-and-routing.md)）
- **跨境感知** —— 依据渠道自身回传的卡片元数据判定一笔交易是否跨境（否则退化为 BIN 表兜底），并将跨境流量路由到真正持有结算/外汇资质的渠道，而不是强行塞给只做境内清算的收单机构；汇率/结算金额始终以渠道回传的为准，网关从不自行报价（[设计文档](docs/design/07-cross-border-payments-and-fx.md)）
- **Stripe 适配器**（真实集成）在同一条代码路径中覆盖银行卡 + Apple Pay + Google Pay，因为这两种钱包在 Stripe 一侧都表现为一个卡片 `PaymentMethod`（[设计文档](docs/design/06-wallet-tokens-apple-google-pay.md)）；支付宝/微信支付/PayPal/银联/一个跨境专业渠道/一个加密货币处理商以完整实现接口的 mock 适配器形式交付，随时可接入真实凭证
- **支付生命周期与账本** —— 幂等的 create→confirm→capture→settle 状态机、部分捕获/退款、只增不改的双式记账风格账本（[设计文档](docs/design/02-payment-lifecycle-and-ledger.md)）
- **Webhook 与事件** —— 按渠道的入站签名验证/归一化，加上一个持久化的出站事件总线（HMAC 签名）推送到商户配置的端点，移植自姊妹项目 ai-gateway 自己的事件总线设计（[设计文档](docs/design/05-webhooks-and-eventbus.md)）
- **多租户** —— 商户 → 门店 → API 密钥层级、RBAC 角色、引导管理员令牌 + 管理员 API 密钥（[设计文档](docs/design/03-multi-tenancy-and-auth.md)）
- **gRPC + HTTP，proto-first** —— 同一份实现同时注册在原生 Kratos gRPC 服务器及其 HTTP/JSON 镜像上，均由 `api/payment/v1/*.proto` 生成
- **商户控制台** —— 一个手写的 React 单页应用（不依赖任何 UI 框架——CSS 设计令牌、基于原生 `<dialog>`/`popover` 的组件体系，支持浅色/深色模式），嵌入二进制、位于 `/console/`：商户/门店、API 密钥、支付渠道、路由规则、交易（含退款）、管理员用户、管理员密钥——维护于 [`frontend/`](frontend/)
- **结算组件** —— 一个可嵌入的、与框架无关的 TypeScript 代码片段，为商户自己的结算页面渲染可用支付方式（并通过设备端 Apple Pay/Google Pay 能力检测进一步收窄）——维护于 [`checkout-widget/`](checkout-widget/)
- **多数据库** —— MySQL（生产环境推荐）、PostgreSQL、SQLite（演示/测试）

## 仓库结构

```text
├── backend/          # Go 网关（Kratos，proto-first gRPC+HTTP）：渠道、路由、账本、webhook、控制台嵌入
├── frontend/         # React + TypeScript 商户控制台（Vite）
├── checkout-widget/  # 可嵌入的面向客户的结算组件（与框架无关的 TS）
├── docs/             # 产品与设计文档（中英双语）
├── deploy/           # docker-compose 栈、Prometheus 与 Grafana 配置、Helm chart
└── Dockerfile        # 多阶段构建：控制台构建 → Go 构建 → 运行时镜像
```

## 快速开始

### docker compose（推荐）

```bash
git clone https://github.com/adcwb/payment-gateway.git
cd payment-gateway/deploy/compose
docker compose up -d
# 附带 Prometheus + Grafana：
docker compose --profile observability up -d
```

网关监听 `:8090`（REST API + webhook + 控制台）、`:9100`（gRPC）与 `:9091`（指标）。**在任何真实使用前，请修改 `docker-compose.yml` 中的 `PAYGW_ADMIN_TOKEN` 与 `PAYGW_ENCRYPTION_KEY`。**

### 从源码构建

```bash
# 仅后端（控制台显示占位页面）
cd backend && go build -o server ./cmd/server && ./server -conf configs/config.yaml

# 完整构建：控制台 + 嵌入 + 服务端
make all && make run
```

### 第一笔支付（针对 mock 渠道——无需真实 PSP 账号）

```bash
ADMIN="Authorization: Bearer change-this-admin-token"

# 1. 注册商户 + 门店
curl -X POST localhost:8090/v1/merchants -H "$ADMIN" -H 'Content-Type: application/json' \
  -d '{"name": "Acme Store", "defaultCountry": "US", "defaultCurrency": "USD"}'
curl -X POST localhost:8090/v1/stores -H "$ADMIN" -H 'Content-Type: application/json' \
  -d '{"merchantId": "mch_...", "name": "Main Store"}'

# 2. 注册渠道（此处用 mock PayPal；接入真实 Stripe 时替换 kind 为 CHANNEL_KIND_STRIPE 并提供真实凭证）
curl -X POST localhost:8090/v1/channels -H "$ADMIN" -H 'Content-Type: application/json' -d '{
  "name": "Test PayPal", "kind": "CHANNEL_KIND_PAYPAL",
  "supportedMethods": ["METHOD_TYPE_PAYPAL"], "supportedRegions": ["*"], "supportedCurrencies": ["*"]
}'

# 3. 添加指向该渠道的路由规则
curl -X POST localhost:8090/v1/routing-rules -H "$ADMIN" -H 'Content-Type: application/json' -d '{
  "region": "*", "methodType": "METHOD_TYPE_PAYPAL", "crossBorderScope": "CROSS_BORDER_SCOPE_ANY",
  "channelChain": ["ch_..."], "priority": 0
}'

# 4. 创建商户 API 密钥（响应中包含明文 sk-pay-*——仅展示一次）
curl -X POST localhost:8090/v1/api-keys -H "$ADMIN" -H 'Content-Type: application/json' \
  -d '{"merchantId": "mch_...", "name": "demo"}'

# 5. 创建 → 确认 → 捕获 → 退款一笔支付意图
KEY="Authorization: Bearer sk-pay-..."
curl -X POST localhost:8090/v1/payment-intents -H "$KEY" -H 'Content-Type: application/json' -d '{
  "storeId": "str_...", "amount": {"currency": "USD", "amountMinor": 1999},
  "methodType": "METHOD_TYPE_PAYPAL", "idempotencyKey": "demo-1"
}'
curl -X POST localhost:8090/v1/payment-intents/pi_.../confirm -H "$KEY" -H 'Content-Type: application/json' \
  -d '{"paymentMethodToken": "tok_demo"}'
curl -X POST localhost:8090/v1/payment-intents/pi_.../capture -H "$KEY" -d '{}'
curl -X POST localhost:8090/v1/payment-intents/pi_.../refunds -H "$KEY" -H 'Content-Type: application/json' \
  -d '{"idempotencyKey": "demo-refund-1", "reason": "requested_by_customer"}'
```

打开 `http://localhost:8090/console/`，使用管理员令牌登录。

## 配置

`backend/configs/config.yaml`，每个键都可通过环境变量覆盖：

| 环境变量 | 用途 |
| --- | --- |
| `PAYGW_HTTP_ADDR` / `PAYGW_GRPC_ADDR` / `PAYGW_METRICS_ADDR` | 监听地址（默认 `:8090` / `:9100` / `:9091`） |
| `PAYGW_DB_DRIVER` / `PAYGW_DB_DSN` | `mysql`（生产环境推荐）、`postgres`、`sqlite` |
| `PAYGW_REDIS_ADDR` / `PAYGW_REDIS_PASSWORD` | Redis（路由/熔断状态） |
| `PAYGW_ENCRYPTION_KEY` | **必须恰好 32 字节**——用于加密落库的渠道凭证 |
| `PAYGW_ADMIN_TOKEN` | 管理 API 的 Bearer 令牌；留空 = 开放访问（仅限开发，会记录警告日志） |
| `PAYGW_APPLE_PAY_DOMAIN_ASSOCIATION_FILE` | Apple 签发的域名验证文件路径 |

数据表在启动时自动创建（GORM 自动迁移，只增不改）。

## API 界面

- **支付面**（`Authorization: Bearer sk-pay-*`，或管理员凭证用于只读查看——见 [D03](docs/design/03-multi-tenancy-and-auth.md)）：`POST /v1/payment-intents`、`POST /v1/payment-intents/{id}/confirm`、`POST /v1/payment-intents/{id}/capture`、`POST /v1/payment-intents/{id}/cancel`、`POST /v1/payment-intents/{id}/refunds`、`GET /v1/payment-intents/{id}`、`GET /v1/payment-intents`、`GET /v1/checkout/methods`。以上每一个同时也是 `payment.v1.PaymentService` 上的原生 gRPC 方法。
- **管理面**（`Authorization: Bearer <管理员令牌>` 或管理员 API 密钥）：商户/门店/API 密钥、渠道、路由规则、管理员用户/密钥——通过 `payment.v1.{Merchant,Channel,Routing,Auth}Service` 做 CRUD。
- **Webhook**：`POST /webhooks/{channelId}`（入站，按渠道验签）、`GET /.well-known/apple-developer-merchantid-domain-association`（Apple Pay 域名验证）。
- **运维**（无需鉴权）：`GET /healthz`、`GET /readyz`（会 ping 数据库）、`GET /metrics`。

## 现状与路线图

这是初始（P0）版本——如实的、基于代码的现状与缺口说明见 [docs/zh-CN/02-gap-analysis.md](docs/zh-CN/02-gap-analysis.md)，后续计划见 [docs/zh-CN/03-roadmap.md](docs/zh-CN/03-roadmap.md)。尚未完成的重点项：

| 领域 | 缺失部分 |
| --- | --- |
| 结算组件（[D09](docs/design/09-web-console-and-checkout-widget.md)） | 可发布密钥方案——`GET /v1/checkout/methods` 目前仍需商户密钥，尚不能安全地嵌入客户端 |
| 渠道（[D01](docs/design/01-channel-adapters-and-routing.md)） | 支付宝/微信支付/PayPal/银联/一个跨境专业渠道/一个加密货币处理商目前是 mock，未接入真实账号（需要运营商自己的沙箱凭证） |
| 鉴权（[D03](docs/design/03-multi-tenancy-and-auth.md)） | OIDC/SSO 会话登录、按商户范围强制执行 RBAC |
| 可观测性（[D08](docs/design/08-observability.md)） | 支付相关的 Prometheus 指标 + Grafana 仪表盘 |
| ai-gateway 集成（[D11](docs/design/11-ai-gateway-integration.md)） | 仅完成设计——未对 ai-gateway 仓库做任何代码改动 |

欢迎贡献——每一行背后都有完整的技术设计文档支撑。

## 开发

```bash
cd backend
go test ./...        # 单元测试（miniredis + 内存 SQLite；无需外部服务）
go vet ./...
wire ./cmd/server    # 修改 ProviderSet 后重新生成依赖注入代码

cd ../frontend
npm run dev          # 控制台开发服务器，监听 :5174，将 /v1 代理到 :8090

cd ../checkout-widget
npm run build         # 生成 UMD + ESM 产物
```

约定参见 [CONTRIBUTING.md](CONTRIBUTING.md)，漏洞上报参见 [SECURITY.md](SECURITY.md)（含本项目的 PCI 合规范围声明）。

## 许可证

[MIT](LICENSE)
