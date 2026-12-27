# code/tests · AI Agent 局部指南

> 先读仓库根目录 [AGENTS.md](../../AGENTS.md) 与 [测试规范-大福食刻适配版.md](测试规范-大福食刻适配版.md)；本文只列套件用法与产物口径。

## 前置条件

1. `cd code && cp .env.example .env`，设 `DEBUG=true`（仅测试环境，用于验证码明文回显；生产必须 `false`）；
2. `DOCKER_BUILDKIT=0 docker compose up -d --build`，六容器 healthy，<http://localhost:8095/api/health> 200；
3. Node 20+；`cd code/tests && npm ci`；Playwright Chromium：`npx playwright install chromium`；
4. `rounds-10` 全新安装验证还需 `dafu-seed` 镜像（见 `run-all.sh` / CI）。

## 套件清单（最近基线 2026-12-18：576/576 全通过）

| 层 | 命令 | 数量 | 说明 |
|--|--|--:|--|
| 单元 | `cd ../go-backend && bash scripts/verify.sh` | Go 111 | gofmt/build/vet + 纯函数单测（离线） |
| 单元 | `cd ../backend && node --test test/` | Node 27 | 回退版基线（离线） |
| 单元 | `npx vitest run` | 前端 63 | `frontend-unit/`，纯工具（离线） |
| API | `node full-smoke.mjs` | 125 | 全量接口冒烟 + 临时账号清理自检 |
| API | `node api-integration.test.mjs` | 37 | 业务闭环 |
| API | `node api-negative.test.mjs` | 46 | 401/403/404/409/422 + SQL 注入/XSS/上传/泄露，**覆盖全部 202 条路由** |
| API | `node concurrency.test.mjs` | 12 | 12 并发：签到/领奖/打卡/点评/投喂/点赞/收藏/关注/评论/分组 |
| UI | `node ui-smoke.test.mjs` | 10 | Playwright 主流程，桌面 1280 / 移动 390 / 平板 768，失败截图 + trace |
| UI | `node e2e-verify.test.mjs` | 11 | 端到端验收 + 三视口 |
| 验收 | `node rounds-10-acceptance.test.mjs` | 107 | 十轮全量验收 |
| UI | `node verify-consolidation.mjs` | 27 | 合并页/我的页定点回归 |

一键：`bash run-all.sh`（全部 + 生成报告）；`bash run-all.sh --fast`（跳过 e2e-verify / rounds-10）；`bash run-all.sh --no-unit`（复用单元结果）。
报告产物：`report/report.html`、`report/report.json`、`report/SUMMARY.md`、`report/logs/`、`report/results/`、`report/screenshots/`。
权威数字以 `report/SUMMARY.md` 为准；**不要手改历史报告**，复跑新增说明。
测试计划（被测对象/范围/用例表/缺陷清单/DoD）：`test-plan.md`；本次修复的 5 个真 bug：`report/bugs-found.md`。
CI：`.github/workflows/tests.yml`（unit 离线 + integration compose 全栈并上传报告）。

## 硬规则

- 用例自清理：临时账号/数据用后删除，`_test-kit.mjs` 提供统一登录、清理与断言；不要留脏数据影响下一轮。
- 不为了「通过测试」删除/跳过用例或放宽断言；修复应落在真实代码缺陷上（见 `report/bugs-found.md`）。
- `api-negative` 新增路由后需同步扩充，保证 202 条路由覆盖率不回退；改接口口径同步 `full-smoke` / `api-integration` 与 `开发文档/03`。
- 测试用 `DEBUG=true` 仅限本地/CI 隔离环境；不要把密钥、`.env`、截图中的敏感信息提交入库。
