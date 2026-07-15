# D10 · 部署与运维

> [English](../../design/10-deployment-and-ops.md) · [payment-gateway 文档集](../README.md)的一部分 · 阶段：P0

## 背景

与 ai-gateway 相同的部署形态（单一无状态 Go 二进制 + 托管数据库 + Redis），但使用不同的端口号，使两个项目可以在同一台开发机或同一个 Kubernetes 集群上并存而不冲突。

## 决策

**端口**：HTTP/REST + 控制台 `:8090`，gRPC `:9100`，Prometheus 指标 `:9091`（ai-gateway 使用 `:8080`/`:9090`）——在 `backend/configs/config.yaml` 中设置，可通过 `PAYGW_HTTP_ADDR`/`PAYGW_GRPC_ADDR`/`PAYGW_METRICS_ADDR` 覆盖。

**多数据库**：与 ai-gateway `internal/data/data.go` 完全相同的 `openDialector` 模式——由 `database.driver` 选择 `mysql`（生产环境默认）、`postgres`、`sqlite`（`glebarez`，纯 Go 实现，仅用于演示/测试）。

**单一二进制**：`Dockerfile` 采用与 ai-gateway 相同的三阶段结构（Node 构建控制台 → Go 通过 `//go:embed all:dist`（`internal/console/console.go`）嵌入并静态交叉编译 → Alpine 运行时），只是去掉了 ai-gateway 有而本项目不需要的 homepage 嵌入阶段。

**Compose 栈**（`deploy/compose/docker-compose.yml`）：`gateway` + `mysql` + `redis`，可选启用 `--profile observability` 加入 `prometheus`+`grafana`——与 ai-gateway 的 compose 文件模式相同，重新指向本项目的端口/环境变量名（`PAYGW_*`）。

**Helm chart**（`deploy/helm/payment-gateway/`）：无状态的 `Deployment` + `Service` + `Secret`（加密密钥/管理员令牌/数据库 DSN/Redis 密码）+ 可选的 `PodDisruptionBudget`/`ServiceMonitor`——与 ai-gateway 的 chart 形态相同。`readinessProbe` 探测 `/readyz`（会真正 ping 数据库，见 [D08](08-observability.md)），`livenessProbe` 探测 `/healthz`（仅进程存活）。

**CI**（`.github/workflows/ci.yml`）：`backend`（vet + race 测试 + 覆盖率关卡 + 构建）、`backend-lint`（golangci-lint）、`frontend`（tsc 严格模式 + vite 构建）、`checkout-widget`（tsc + vite 构建）、`docker`（镜像构建）、`build-binary`（每次 push 到 master 时产出控制台→嵌入→二进制的构建产物）、`postgres-smoke`（针对真实的 Postgres+Redis 服务容器启动，断言 `/readyz` 以及管理面对未鉴权调用的拒绝）。目前还没有 Playwright E2E 任务（见 [D09](09-web-console-and-checkout-widget.md) 的"影响"一节）。

**发布**（`.github/workflows/release.yml`）：由 tag 触发的交叉编译（linux/darwin × amd64/arm64 + windows/amd64）+ `SHA256SUMS` + 多架构 GHCR 镜像 + 带自动生成说明的 GitHub Release——与 ai-gateway 的机制完全一致，只是替换了模块路径和镜像名称。

## 影响

- 不存在 Kubernetes Operator（刻意推迟，与 ai-gateway 做出的相同选择）——Helm chart 假设外部已托管好 MySQL/PostgreSQL 与 Redis。
- 覆盖率关卡设置得较为保守（20%，相比 ai-gateway 在类似阶段的 11%），反映的是本次构建 `internal/biz` 的实际测试覆盖率（约 26%，含尚无测试的 `channel`/`eventbus` 子包）——这是一条回归底线，不是目标；路线图目标是 60%，与 ai-gateway 一致。
