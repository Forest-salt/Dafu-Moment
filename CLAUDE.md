# 大福食刻 DAFU MOMENT · Claude Code 项目入口

> 本文件由 Claude Code 自动加载，只做「指路 + 硬规则」。
> 完整全景见 [AGENTS.md](AGENTS.md)，10 分钟速览见 [AI-START-HERE.md](AI-START-HERE.md)。
> 进入 `code/go-backend/`、`code/frontend/`、`code/tests/` 时，先看该目录的 `AGENTS.md`。

## 30 秒认识

福州大学校园就餐点评平台（团队「知食份子」），纯内容平台，**不做外卖/下单/支付**。
核心四层：点位 `canteen` → 档口 `station` → 菜品 `dish` → 评价 `review`；另有用户、收藏、关注、社区动态、AI 助手「福宝」、任务/金币/宠物、管理后台。

- **默认后端是 Go**（`code/go-backend`，`net/http`，202 路由，compose 内 `:3000`）；`code/backend` 是 Node/Express 回退版，仅作契约对照，**不加新功能**。
- 前端 Vue 3 `<script setup>` + Element Plus + Pinia + Vue Router 4 + Vite；只走相对路径 `/api`、`/img`。
- Docker 六容器：`mysql / redis / minio / matting / backend / frontend`，对外 **8095**；编排 `code/docker-compose.yml`。
- 仓库 `origin` = https://github.com/Zviolin/Dafu-Moment.git，分支 `main`；提交守卫 `.githooks/pre-commit` 已启用。
- 自动化测试 **576/576 全通过**（2026-12-18 基线，权威数字见 `code/tests/report/SUMMARY.md`）。

## 开工前按顺序读

1. [AI-START-HERE.md](AI-START-HERE.md) — 现状、代码地图、硬规则、继续改的入口
2. [AGENTS.md](AGENTS.md) — 运行时架构、数据模型、规范、启动/测试、DoD、交付清单
3. 按任务跳专题：`开发文档/03-接口文档.md` + `code/go-backend/api/openapi.yaml`（接口）、`开发文档/04-数据库设计.md`（表）、`开发文档/15-完整设计Token规则.md`（UI）、`code/tests/README.md`（测试）、`code/deploy/deploy.md`（部署）

**口径优先级**：当前代码 > `openapi.yaml` > `开发文档/03` > `开发文档/10`（历史基线）。文档与代码冲突时以代码为准，改完顺手修文档。

## 不可违反的硬规则

- **安全**：`.env*` 不入库（只留 `.env.example`）；keystore（`code/frontend/android/keystore.properties`、`code/app/keystore/dafushike.keystore`）含明文口令/私钥，绝不提交或外发；生产绝不开启 `DEBUG=true`（验证码明文回显）；API Key 只走环境变量或加密存储，不进日志/截图/文档/聊天；默认演示口令公网暴露前全部替换。
- **数据**：SQL 必须参数化；不执行破坏性 SQL，不删用户数据；不手改生成物（`dist/`、`node_modules/`、`backups/`、`openapi.yaml`、`code/tests/report/` 历史报告）。
- **分层**：前端 `views → components → stores → api → utils` 只能向下依赖，`utils` 不 import 上层，页面之间不互相 import；后端 `handler` 薄 / `service` 厚 / `store` 只做存储。
- **命名与样式**：前端一律 `<script setup>`，`snake_case`；样式只写 `scoped`，间距/字号/圆角/控件/图标用 `global.css` 的 `--sp-*` / `--text-*` / `--radius-*` / `--control-height-*` / `--icon-*`。
- **契约**：改路由必须重新生成 `openapi.yaml` 并同步 `开发文档/03`；改表必须加 migration + rollback 并同步 `开发文档/04`；不改 Node 回退版加新功能。

## 改完怎么验

```bash
cd code/frontend && npm run lint && npm run build && npm run verify:ui
cd code/go-backend && bash scripts/verify.sh
cd code/tests && bash run-all.sh          # 需 compose 全栈 healthy + 后端 DEBUG=true；生成 report/SUMMARY.md
```

离线最小验证：`cd code/go-backend && go test -count=1 ./...`、`cd code/tests && npx vitest run`。
CI：`.github/workflows/tests.yml`（unit 离线层 + integration compose 全栈层）。

**DoD**：功能符合需求且不破坏契约 → lint/build/verify:ui 与 Go verify 通过 → 相关测试通过 → 接口/表结构文档同步 → 关键页面有实测或截图 → 部署到 8095 复验 → 文档数字、路径、命令与实际一致。
