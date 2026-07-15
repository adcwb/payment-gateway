# D09 · Web 控制台与结算组件

> [English](../../design/09-web-console-and-checkout-widget.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

两个截然不同的前端服务于两类截然不同的受众：**运营者/商户控制台**（配置渠道、路由规则、查看交易——内部用户，需鉴权）与**面向客户的结算组件**（购物者在商户自己的网站上选择支付方式——外部用户，绝不能持有商户密钥）。ai-gateway 只需要第一种；本项目的支付业务领域两者都需要。

## 决策

**控制台**（`frontend/`）：与 ai-gateway 控制台架构相同——Vite + React 18 + TypeScript 严格模式，手写设计系统（`src/styles.css` + `src/components/ui.tsx`，不引入 UI 框架）、`src/api/client.ts` 的 `useAsync` hook 模式、`src/i18n.ts` 双语字典。视觉风格刻意做了区分（"Ledger"：冷色调石板灰/藏青、信号蓝强调色、金额/ID 使用等宽字体）——架构基因相同，并非换皮。与 ai-gateway 的 `{code,data,msg}` 信封格式有一处结构性差异：本后端的 HTTP 接口是 proto 生成的（`protoc-gen-go-http`），成功调用直接返回响应消息本身的 JSON，失败调用返回 Kratos 默认的 `{code,reason,message}` 形态——`api/client.ts` 的 `request()` 已相应调整。

页面：仪表盘、商户（+ 嵌套的门店面板）、API 密钥、支付渠道、路由规则、交易（+ 从详情弹窗发起的退款操作）、用户与管理密钥。

**结算组件**（`checkout-widget/`）：一个独立的、与框架无关的 TypeScript 包（不属于控制台的 React 树），构建为 UMD+ESM 库（`vite.config.ts` 的 `build.lib`）——商户在自己的网站上通过 `<script src="checkout-widget.js">` 引入。`PaymentGatewayCheckout.eligibleMethods()` 调用 `GET /v1/checkout/methods`，再通过客户端设备能力探测（见 [D06](06-wallet-tokens-apple-google-pay.md)）进一步收窄 Apple Pay/Google Pay，然后 `mount()` 为每种可用方式渲染一个按钮。该组件明确不采集卡片数据——`onMethodSelected` 把控制权交还给宿主页面，由其调用对应渠道自己的客户端 SDK，从而使本项目交付的任何代码都不接触原始 PAN（见 [D04](04-security-and-pci-scope.md)）。

## 影响

- **已知缺口，在组件自身 README 与 [02-gap-analysis.md](../02-gap-analysis.md) 中均已声明**：`GET /v1/checkout/methods` 目前与其他所有 `PaymentService` 调用共用同一个商户密钥（`sk-pay-*`）进行鉴权。该密钥绝不能嵌入浏览器端代码——在可发布密钥方案落地之前，真实接入必须通过商户自己的后端代理这次调用，而不是直接在客户端代码里设置 `authToken`。这是在把该组件推荐用于生产结算流程之前，最需要先修复的一件事。
- 该组件只渲染裸按钮，而非一套带样式的完整结算界面——刻意保持最小化（P0 范围），把呈现层面交给宿主页面自己的设计系统。
- 控制台目前还没有 Playwright/E2E 测试套件（本初版未移植 ai-gateway 的 `frontend/e2e/` 模式）——目前的验证方式是手动的（针对真实后端的一次真实浏览器会话，见本次构建自身的验证记录）加上 `npm run build` 的 `tsc --strict` 关卡。
