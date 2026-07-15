# D03 · 多租户与鉴权

> [English](../../design/03-multi-tenancy-and-auth.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0（OIDC/SSO：P1）

## 背景

存在两个独立的鉴权平面：调用 `PaymentService` 创建/确认/捕获/退款支付的商户，以及通过控制台或直接调用 API 管理渠道/路由规则/商户/其他运营者的运营人员。ai-gateway 的 D04 用三种身份归并为同一个 `Principal` 形态解决了这个问题；本项目沿用同一形态，只是缺少 OIDC 分支（本初版未实现）。

## 决策

**层级结构**：商户 → 门店 → API 密钥（`sk-pay-*`），对应 ai-gateway 的 Tenant → Project → Virtual Key（`internal/biz/merchant.go`）。门店的 `country` 会覆盖商户的 `default_country`，用于地区/跨境判定（`MerchantUseCase.StoreCountry`）。

**商户面鉴权**：`PaymentPlaneAuth`（`internal/middleware/payment_plane_auth.go`）在每次 `PaymentService` 调用上*同时*接受商户 API 密钥*或*管理面凭证（引导管理员令牌 / 管理员密钥）。这样设计是为了让控制台无需持有商户自己的密钥即可对交易做只读查看——但真正的授权边界仍留在正确的位置：每个变更类处理器（`CreatePaymentIntent`/`Confirm`/`Capture`/`Cancel`/`RefundPayment`）都通过 `middleware.APIKeyFromCtx` 解析 `merchantID`，而纯管理员身份从不会填充这个值。因此，一个持有管理员令牌的调用者可以读取交易，但无法通过这个平面转移资金——只有真正的 API 密钥才可以。（这是本次构建中发现并修复的一个真实 bug：`PaymentService` 最初只接受 API 密钥，导致控制台自己的仪表盘/交易页面对管理员令牌返回 401。）

**管理面鉴权**：`AdminAuth`（`internal/middleware/admin_auth.go`）解析引导 `admin_token` 或管理员 API 密钥（`pk-adm-*`）为一个 `Principal`（`internal/biz/auth.go`）。两个选择器都通过 Kratos 的 `middleware/selector` 按操作粒度接入，匹配生成的 `Operation` 字符串（例如 `/payment.v1.PaymentService/CreatePaymentIntent`）——而非整个服务端的统一中间件，因此两套鉴权方案可以共存于同一个 HTTP/gRPC 监听器上。

**RBAC**：四个有等级的角色（`biz.RoleViewer < Member < Admin < Owner`），按商户维度绑定于 `PayAdminUserMerchantRole`；平台管理员在任何地方都视为 Owner。执行目前仅停留在声明层面（`Principal.HasRole`）——尚无处理器实际调用它，与 ai-gateway 在同阶段的已知缺口一致（"列表/读取端点对任意已认证主体开放"）。

## 影响

- 未实现 OIDC/SSO 会话登录（ai-gateway 的第三种身份）——`AuthService` 没有 `Login`/`Callback` RPC。`GetCurrentPrincipal` 存在是为了让控制台在调用者已经持有*某种*凭证（引导令牌或管理员密钥）后做身份自省，但除了粘贴令牌之外没有浏览器登录流程。
- RBAC 角色检查以库函数形式存在（`Principal.HasRole`），但尚未被任何服务处理器调用——目前任何一个已认证主体（无论哪个平面）都可以跨商户列表/读取。已列为 P1 项。
