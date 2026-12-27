# code/frontend · AI Agent 局部指南

> 先读仓库根目录 [AGENTS.md](../../AGENTS.md)、[AI-START-HERE.md](../../AI-START-HERE.md) 与 `开发文档/15-完整设计Token规则.md`；本文只列本目录的局部约定。

## 这是什么

Vue 3 `<script setup>` + Element Plus + Pinia + Vue Router 4 + Vite 5；38 个前台页面 + 5 个后台页面（另有 `admin-layout.vue`）+ 20 个组件。
只依赖相对路径 `/api`、`/img`，换域名/IP 不改前端；另有 Capacitor 安卓壳（`android/`）。

## 目录

```
src/main.js            入口：Pinia + Router + Element Plus
src/App.vue            全局壳：顶栏 / tabbar / 页脚 / 悬浮 AI / 通知抽屉 / ElConfigProvider
src/router/index.js    顶层路由（含重定向）+ 6 个后台子路由 + 登录/管理员守卫
src/views/             38 个前台 xxx-view.vue；views/admin/ 独立宽幅后台（不套前台壳）
src/components/        20 个自研组件（含 tile-map.vue 高德瓦片自绘地图）
src/api/http.js        axios：JWT 注入、{code,msg,data} 解包、错误统一 toast + toast_shown
src/api/index.js       23 个 api_xxx 对象，按域分组；api/admin.js 管理端请求
src/stores/            Pinia：auth / coin / search
src/utils/             纯工具：format / page-cache / amap / clipboard / save-file / asset-base / pet-face …
src/styles/global.css  全局设计 token + 基础样式
tools/                 UI 审计与吸附脚本（spacing/font/leading/radius/control/icon/layer）
android/               Capacitor 原生工程（keystore.properties 绝不提交）
```

## 分层与样式硬规则

```
main / App / router → views → components → stores → api → utils → styles/global.css
```

- **只能向下依赖**；`utils` 不得 import `api/stores/views`；页面之间不得互相 import；业务请求只从 `api/index.js` 调，页面里不直接写 `axios`。
- 一律 `<script setup>`；变量/函数/props 用 `snake_case`，与后端字段对齐。
- 样式只写 `scoped`；全局 token 与跨页基础类只放 `styles/global.css`。新代码用 token：间距 `--sp-*`/`--space-*`、字号 `--text-*`、圆角 `--radius-*`、控件高度 `--control-height-*`、图标 `--icon-*`；临时例外写行内注释。
- 返回键统一 `.icircle`（40×40 无边框）；轻提示统一 `ElMessage`（多行堆叠/同文案合并/最多 4 条，不要再写 `top !important`）；`http.js` 已统一弹错，页面 catch 用 `if (!e?.toast_shown)`。
- 页面根元素之前不要写 HTML 注释（`<transition mode="out-in">` 需要单根）。
- 特殊页面：`/search` 满屏地图（移动端隐藏顶栏/页脚）；`/ai` 隐藏全局顶栏与页脚，独立顶栏+侧栏+单一大输入框；`/pet` 大舞台 + 照顾卡，隐藏页脚与悬浮 AI；`/me` 隐藏顶栏/页脚，四内容 Tab；`/admin/*` 独立布局不挂前台壳。

## 常用命令

```bash
npm ci
npm run dev                        # 本地开发
npm run lint && npm run build      # 静态检查 + 构建
npm run verify:ui                  # 8 项 UI 审计：lint:css + spacing/font/leading/radius/control/icon/layers
npm run audit:layers               # 只查分层反向/循环依赖
```

## Capacitor 安卓注意

页面源是 `https://localhost`：接口走 `VITE_API_BASE`；`<img src>` 的 `/img/`、`/preset-cover/` 由 `asset-base.js` 改写，**内联样式 `url()` 与分享链接不会自动改写**，须用 `abs_url()` / `site_url()`。
保存/导出用 `save_blob()`，复制用 `copy_text()`；画布线上图片须 `crossOrigin='anonymous'`；返回键在 `src/plugins/native-back.js`。
发版改 `android/app/build.gradle` 的 `versionCode`(+1)/`versionName` → 注入 3 个 `VITE_*` 构建 → `npx cap sync android` → `gradlew assembleRelease`。详见 `code/docs/Capacitor打包APK说明.md`。
