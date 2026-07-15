# payment-gateway 文档

> English documentation lives in [docs/](../README.md) · 英文版为权威版本

**payment-gateway** 是一个自托管的支付编排层，使用 Go 编写。它位于你的支付渠道之前——Stripe、支付宝、微信支付、PayPal、银联、跨境专业收单机构以及加密货币处理商——为银行卡/钱包/加密货币支付提供统一 API、按地区与跨境状态感知的路由与故障转移、双式记账账本，以及统一的 webhook/事件总线，全部打包在单一二进制文件中。

本目录包含指导本项目的产品规划与技术设计文档集。

## 如何阅读这些文档

按顺序先阅读三份顶层文档。它们确立了产品是什么、目前处于什么状态、以及如何走到目标状态。[design/](design/) 目录下的设计文档是各自独立的深度剖析——只需阅读你关心的能力对应的那一篇。

### 顶层文档

| 文档 | 内容 |
| -------- | -------------- |
| [01 · 产品愿景](01-product-vision.md) | 定位、目标用户、设计原则 |
| [02 · 差距分析](02-gap-analysis.md) | 基于实际代码库的能力现状与缺口的如实盘点 |
| [03 · 路线图](03-roadmap.md) | 分阶段交付计划（P0–P2）及各阶段退出标准 |

### 设计文档

| 文档 | 阶段 | 内容 |
| -------- | ----- | -------------- |
| [D01 · 渠道适配器与路由](design/01-channel-adapters-and-routing.md) | P0 | `ChannelAdapter` 接口、能力位、地区/方式/跨境路由、failover/熔断 |
| [D02 · 支付生命周期与账本](design/02-payment-lifecycle-and-ledger.md) | P0 | 状态机、幂等、双式记账账本、对账 |
| [D03 · 多租户与鉴权](design/03-multi-tenancy-and-auth.md) | P0 | 商户/门店/API 密钥层级、RBAC、管理员鉴权 |
| [D04 · 安全与 PCI 合规范围](design/04-security-and-pci-scope.md) | P0 | 令牌化边界、静态加密、敏感字段脱敏、SAQ-A 姿态 |
| [D05 · Webhook 与事件总线](design/05-webhooks-and-eventbus.md) | P0 | 入站 PSP webhook 验签、出站商户事件总线 |
| [D06 · 钱包令牌（Apple Pay / Google Pay）](design/06-wallet-tokens-apple-google-pay.md) | P0 | 域名验证、商户校验、设备能力探测 |
| [D07 · 跨境支付与汇率](design/07-cross-border-payments-and-fx.md) | P0 | 跨境判定、BIN 查询兜底、基于能力位的渠道过滤、多币种账本 |
| [D08 · 可观测性](design/08-observability.md) | P1 | 指标、健康/就绪探针、当前缺口 |
| [D09 · Web 控制台与结算组件](design/09-web-console-and-checkout-widget.md) | P0 | 商户控制台页面、可嵌入结算组件 |
| [D10 · 部署与运维](design/10-deployment-and-ops.md) | P0 | Compose/Helm、多数据库支持、CI/发布 |
| [D11 · ai-gateway 集成](design/11-ai-gateway-integration.md) | P1 | ai-gateway 如何作为客户端接入以完成余额充值 |

## 文档约定

- **英文版为权威版本。** [zh-CN/](README.md) 下的中文镜像与英文结构保持一致；两者不一致时以英文版为准。
- **设计引用真实代码。** 设计文档描述某个决策时，会引用撰写时经过核实的具体文件和函数。
- **ADR 风格的决策记录。** 重大选择记录为 *背景 → 决策 → 影响*，让后续贡献者不仅知道选择了什么，也知道为什么。
- **按阶段而非日期组织。** 路线图按能力阶段（P0–P2）及退出标准组织，而非日历承诺。

## 为这些文档做贡献

设计文档是活文档。如果实现与设计出现分歧，请在同一个 PR 中更新设计文档。对某个决策的重大变更应追加新的 ADR 条目，而不是悄悄改写旧条目。
