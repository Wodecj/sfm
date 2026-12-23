# SFM Panel Frontend（独立可编译源码工程）

本目录是 SFM（SingBox For Magisk）管理面板的完整 Vue 3 + Vite + Less 源码工程，可独立安装依赖、启动热更新开发服务器与编译生产静态产物（零 inline sourcemap 冗余）。

## 目录结构

- `index.html`：HTML 入口（编译时自动从 `../version.json` 注入 `sfm-panel-version`）
- `vite.config.js`：Vite 构建配置与 `/api` 本地开发代理
- `public/`：静态资源（`Initialization.js`、`maho.gif`、`maho*.ico`、`fonts/*.ttf`）
- `src/`：
  - `main.js`、`App.vue`、`style.css`
  - `personalize.js` / `personalize.css`：主题背景、跨端同步、安全提示与模块/面板/核心版本栏
  - `lib/pfetch.js`：轻量 HTTP 请求封装
  - `routes/index.js`：Vue Router 路由配置
  - `components/`：首页、订阅、日志、出站/DNS/NTP/模块设置、Ace YAML 编辑器与 Clash API 面板组件

## 本地开发与编译

```sh
cd frontend
npm install

# 启动本地开发服务器（默认将 /api 代理到 http://127.0.0.1:23333）
npm run dev

# 编译生产产物到 frontend/dist/
npm run build
```

根目录执行 `npm run build` 时会自动打包 `frontend/dist/` 并以确定性 gzip 形式写入 Magisk 模块压缩包的 `sfm/src/maho/`。
