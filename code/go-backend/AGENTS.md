# code/go-backend · AI Agent 局部指南

> 先读仓库根目录 [AGENTS.md](../../AGENTS.md) 与 [AI-START-HERE.md](../../AI-START-HERE.md)；本文只列本目录的局部约定。

## 这是什么

**默认后端**（Go `net/http`，无第三方 Web 框架），202 条路由（含 `/api/health`），compose 内监听 `:3000`，本地 `go run` 默认 `:3001`。
`../backend`（Node/Express）是回退版，**这里加新功能，不改 Node 版**，但要保持 JSON 契约兼容（共用 MySQL / Redis / MinIO / JWT）。

## 目录

```
cmd/server/main.go        入口：配置 → DB/Redis/MinIO → 路由 → 推送调度 → 优雅关闭
internal/app/app.go       202 条路由总表（mux.HandleFunc，先在这里找域）
internal/config/          env → 配置（DB/Redis/MinIO/JWT/AI/FZU/限流）
internal/middleware/      auth.go（公开/AuthOptional/AuthRequired/AdminRequired + 禁言）、ratelimit.go（Redis 固定窗口，故障放行）
internal/handler/         薄处理器：解析参数、调 service、封装响应
internal/service/         业务逻辑与事务（catalog/review/ai/follow/post/task/pet/…）
internal/store/           mysql（手写 SQL，无 ORM）/ redis / minio（含 SeedCovers 封面自愈）
internal/pkg/             response / captcha / dfa / imagehash / secretbox / schema
api/openapi.yaml          202 条 OpenAPI（scripts/gen_openapi.go 生成，勿手改）
assets/covers/            165 张内置封面（go:embed，启动自愈到 MinIO）
migrations/               增量 SQL
scripts/verify.sh         gofmt + build + vet + 单测
test/smoke.sh             对运行中服务的只读冒烟
```

## 分层与编码硬规则

- `handler` 只取参/校验/调 `service`；`service` 不拼 HTTP 响应；`store` 不写业务；业务判断不写进路由。
- SQL 全部参数化；事务在 `service` 开/提交/回滚；必要时 `SELECT ... FOR UPDATE` 串行化（金币/计数等并发热点，参见 `service/task.go`、`service/review.go`、`service/post.go`、`service/pet.go`）。
- 响应字段 `snake_case`，信封 `{code, msg, data}`（`code === 0` 成功）；时间 UTC ISO8601；DECIMAL 按列转 float64；错误用统一五位业务码（`40001/40101/40301/40302/40401/40402/42901/50001/50301`）。
- 写操作加 `middleware.RateLimit`；鉴权四档按接口敏感度选择。
- `DEBUG=true` 只允许测试环境（验证码接口回显 `debugCode`），生产必须 `false`；密钥只走 env / secretbox，绝不进日志。

## 常用命令

```bash
make help                       # 查看全部目标
make verify                     # = bash scripts/verify.sh（gofmt + build + vet + test）
make test                       # go test -v -race ./...
make openapi                    # 从路由注册表重新生成 api/openapi.yaml
make build                      # 编译 bin/server
make run                        # 本地启动（:3001）
make smoke                      # 对运行中服务只读冒烟
make compose / make compose-node # 切默认 Go / 回退 Node
```

## 新增/修改接口的标准动作

1. `internal/app/app.go` 注册路由；2. `internal/handler/<domain>.go` 解析参数；3. `internal/service/<domain>.go` 写业务与事务；
4. 同步根目录 `开发文档/03-接口文档.md`；5. `make openapi` 重生成 `api/openapi.yaml`；6. `../tests/` 补测试并跑 `bash ../tests/run-all.sh`。

改表结构则加 `migrations/` + rollback 并同步 `开发文档/04-数据库设计.md`。
注意默认 compose 使用旧链 `dafu`（`../backend/sql/init.sql` 88 表，在用约 30 张）；`../data/db3/` 是并行 3.0 结构，不要混用。
