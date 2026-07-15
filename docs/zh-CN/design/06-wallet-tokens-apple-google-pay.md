# D06 · 钱包令牌（Apple Pay / Google Pay）

> [English](../../design/06-wallet-tokens-apple-google-pay.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

Apple Pay 和 Google Pay 并不是独立的收单网络——一笔令牌化的 Apple Pay/Google Pay 支付最终仍然通过 Visa/Mastercard/Amex 等网络清算。如果把它们当作完全独立的支付轨道来处理（独立适配器、独立凭证、独立路由），在架构上是错误的，也毫无必要地重复了银行卡收单关系。本文档记录网关实际是如何建模它们的。

## 决策

**支付方式分类**：`METHOD_TYPE_APPLE_PAY`/`METHOD_TYPE_GOOGLE_PAY` 作为独立的 `MethodType` 取值存在（这样路由规则和可用性响应仍能出于展示/交互目的区分它们），但 Stripe 适配器的 `Authorize`（`internal/biz/channel/stripe.go`）从不基于支付方式分支——它始终以 `payment_method_types: ["card"]` 调用 PaymentIntents API，因为 Apple Pay/Google Pay 在 Stripe 一侧完成令牌化后，本身就表现为一个 `card.wallet.type == "apple_pay"|"google_pay"` 的银行卡 `PaymentMethod`。三者共用同一条代码路径。

**域名验证**：Apple 要求在 `/.well-known/apple-developer-merchantid-domain-association` 提供一个静态文件以证明域名所有权，Apple Pay JS 才能在该域名上生效。`internal/service/webhook.go` 的 `AppleDomainAssociationHandler` 从运营商配置的本地文件路径（`system.apple_pay_domain_association_file` / `PAYGW_APPLE_PAY_DOMAIN_ASSOCIATION_FILE`）提供该文件——文件*内容*由 Apple 针对每个已验证域名签发，并非本网关生成的东西。

**商户校验**：当底层渠道是 Stripe 时，Stripe.js 自身的 Payment Request Button 会在内部完成整个 `ApplePaySession` 商户校验握手（对接 Stripe 的服务器）——本网关**不会**自行代理这个握手（早期设计草案曾假设需要这样做；在确认 Stripe 客户端 SDK 的实际行为后予以修正，参见 `checkout-widget/src/apple-pay.ts` 中的注释）。目前尚未自动化的是把结算域名注册到 Stripe 的 `ApplePayDomain` API——目前需要运营商手动完成。

**设备能力探测**：`checkout-widget/src/apple-pay.ts`（`ApplePaySession.canMakePayments()`）与 `google-pay.ts`（`google.payments.api.PaymentsClient.isReadyToPay`）都在*客户端*运行，在渲染按钮前对服务端返回的可用支付方式列表（该列表只知道地区/渠道配置，不知道浏览器情况）做进一步收窄——服务端允许但当前浏览器/设备实际无法呈现的支付方式，永远不会渲染成一个点了没反应的按钮。

## 影响

- 向 Stripe 的 `ApplePayDomain` API 注册域名目前是手动操作（P1 自动化候选项）——即便文件托管这一半已经自动化，Apple Pay 通过 Stripe 也不会真正端到端生效，除非运营商为每个域名手动完成一次注册。
- 由于 Apple/Google Pay 走的是银行卡适配器路径，若要新增一个*非 Stripe*渠道支持这些钱包，该渠道自己的适配器就必须在内部处理同样的令牌统一逻辑——网关层面除了"该支付方式在分类体系中存在"之外，没有共享的钱包令牌归一化层。
