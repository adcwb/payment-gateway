# D08 · 可观测性

> [English](../../design/08-observability.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P1（当前状态为 P0 基线）

## 背景

ai-gateway 的 D05 经过多轮迭代构建了一整套自定义 Prometheus 指标体系（基数控制规则、按请求路径的 span、OTel 链路追踪）。本次 payment-gateway 初始构建只交付了早于那一切的基线版本——值得如实记录，而不是暗示已具备比实际更多的能力。

## 决策（当前状态）

**指标**：`internal/server/http.go` 在 `/metrics` 上挂载了 `promhttp.Handler()`——仅默认的 Prometheus client_golang Go 运行时/进程采集器（goroutine、GC、内存）。`internal/biz` 中任何地方都没有埋入支付相关的业务指标（授权成功率、渠道时延、熔断打开事件、按地区的跨境交易量）。

**健康/就绪探针**：`GET /healthz` 是一个静态存活性检查（进程已启动）。`GET /readyz`（`internal/server/http.go`）会真正 ping 数据库（`sqlDB.PingContext`），不可达时返回 503——这是一个真正的就绪检查，而非 `/healthz` 的重复，专门添加用于确保 Kubernetes 滚动部署（见 [D10](10-deployment-and-ops.md) 的 Helm chart）不会把流量路由到一个连不上数据库的 Pod。

**链路追踪**：无。本版本没有任何 OTel 集成。

## 影响

- `deploy/grafana/dashboards/` 目前是空的（附一份说明为何如此的 README），而不是一份引用不存在指标的伪造仪表盘 JSON——真正的仪表盘应该在真实埋点落地之后才出现在这里，而不是提前放一个假的。
- 目前在生产环境调试路由/熔断决策只能靠读日志（`internal/biz/router.go` 中熔断状态迁移的 `log.Helper` 警告），而不能查询指标或链路——对初始部署可以接受，但在任何有意义的交易量下都是真实的缺口。
- 建议的 P1 埋点（沿用 ai-gateway D05 的基数规则：绝不按单笔交易 ID 打标签）：`payment_authorize_total{channel,method_type,status}`、`payment_authorize_latency_seconds{channel}`、`channel_breaker_state{channel}`、`cross_border_payment_total{region,channel}`。
