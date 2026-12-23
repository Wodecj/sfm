# SFM 神秘模块

SingBox For Magisk 原作者为 Puer_Nya。本仓库将 SFM 的脚本、配置、管理面板源码、后端补丁流水线与自动化测试/发布流程全部纳入 Git 版本管理，提供可持续维护的社区版本。

当前最新版本：**[v20261224.1（自定义字体大小与颜色 + 独立可编译 Vue 3 前端工程 + 纯 Go 守护进程 + 开源 App + sing-box v1.14.10）](https://github.com/Wodecj/sfm/releases/tag/v20261224.1)**

完整版本变动见 [CHANGELOG.md](CHANGELOG.md)。

## 重点特性（含 P0 + P1 + P2 全部完成）

- **彻底去 Termux 化（零外部依赖）**：新增纯 Go 静态编译 ARM64 守护进程 `sfm-daemon`（[daemon/](daemon/)）与纯 Go 原生 APK 应用名解析器（直接解析 `AndroidManifest.xml` + `resources.arsc`），**不再需要安装 Termux、Node.js 或 aapt**，刷入即用、更省电更稳健。
- **全新开源原生配套 App（`targetSdk=35`）**：彻底替换老旧 `targetSdk=29` 第三方壳，支持 Android 13–16 原生系统相册选择器（直接解决 App 内无法选背景图的问题）、Edge-to-Edge 状态栏适配、仅本机回环明文 HTTP 安全配置，统一指向 `http://127.0.0.1:23333`，由 GitHub Actions 自动编译签名。
- **升级官方最新 `SagerNet/sing-box v1.14.10` 核心**：摆脱 2024 年 `1.10.0-alpha.29` 魔改内核，内置标准 `sing-box 1.14` 配置编译层（自动展开 `outbound_providers`、迁移 DNS/路由 Rule Actions/WireGuard Endpoints，零弃用警告），并新增 **AnyTLS** 订阅解析支持。
- **Magisk / KernelSU / APatch 一键在线更新**：`module.prop` 已集成 `updateJson`，刷入后后续有新版本时模块管理器会自动显示「更新」按钮并展示更新日志。
- **自动发布说明**：GitHub Actions 自动从 `CHANGELOG.md` 提取对应版本的中文更新日志与 `SHA256SUMS.txt` 发布到 Release。
- **P1 后端安全、崩溃修复、降耗电与跨端背景同步**：

- **安全加固**：
  - 修复 `WebController` 漏传 `bindHost` 监听地址导致实际监听 `0.0.0.0` / `::` 的漏洞，真正绑定到配置的 `bindHost`（默认 `127.0.0.1`），并加固 `Host` 校验防止畸形请求崩溃。
  - 收紧 CORS 策略（不再全开放 `*`），仅允许本机回环或同源地址访问管理接口，阻断第三方网页跨站探测。
  - 移除后端启动核心时硬编码的 `chmod 7777`，收敛为 `chmod 0755`。
  - `/api/maho` 增加 `defaultPassword` 标记与实际版本号；当口令仍为默认 `node` 时，面板顶部自动弹出安全提醒。
- **核心代码 Bug 修复**：
  - 修复 TUN 热点模式（`apMode`）下 `/data/misc/net` 监听路径参数写反、`_4()` 漏传网卡名、初始路由表号未查询（`lookup -1`）导致热点转发失效的 Bug。
  - 修复 `/dev/net/tun` 软链判断条件写反的问题。
  - 修复删除 DNS 服务器时 `n.fallback_rules` 触发 `ReferenceError` 崩溃、清空 FakeIP `inet6_range` 时 `tempObj` 未定义崩溃。
  - 修复 `OutputSingBoxConfig` 中 `ip_rules` 覆盖 `rules` 与 `fakeip` 数组过滤失效、Geo 更新 `n > 0` 未等待 `Promise.all`、TProxy 无限递归、启动异常无退避死循环、以及负值/非法 `:id` 越界问题。
  - 同步更新后端内置默认模板的 11 条规则集为 `MetaCubeX/meta-rules-dat`（SRS v2）和非免流默认模式。
- **后台降耗电与瘦身**：
  - 去掉每 1 秒 `execSync` 调用 Termux `ps` 查 CPU，改为零子进程异步读取 `/proc/<pid>/stat`（3 秒间隔）。
  - 去掉 TProxy 每 500 ms `execSync` 调用 `ip address`，改为零子进程 `os.networkInterfaces()`（2 秒间隔）。
  - 去掉每 100 ms 看门狗忙轮询，改为由 `singBox` 子进程 `close` 事件驱动。
  - `AppLabelCache` 改为非阻塞异步执行（15 秒间隔）并补齐路径引号与容错保护。
  - 剥离 `sfm/bundle` 与 `handle` 中无源码文本的内联 sourcemap（`sfm/bundle` 从 2.30 MiB 瘦身至约 1.14 MiB）。
- **跨端背景同步**：
  - 新增鉴权接口 `/api/maho/background`（数据持久化在 `/data/adb/sfm/src/maho-bg/`，增量升级自动保留）。
  - 已登录时，自定义背景在配套 App（`localhost:23333`）、KernelSU/APatch WebUI 和手机浏览器（`127.0.0.1:23333`）间自动同步，不再因清缓存或切换入口丢失。

## 选择下载

| 当前情况 | 下载及操作 |
| --- | --- |
| 首次安装 / 完整升级（推荐） | 下载 [SFM-20261224.1.zip](https://github.com/Wodecj/sfm/releases/download/v20261224.1/SFM-20261224.1.zip)，在 Magisk / KernelSU / APatch 中覆盖刷入（或已装 `v20261223.2+` 直接在模块列表点「更新」）。 |
| 单独更新配套 App（开源 `targetSdk=35`） | 下载 [SFM-20261224.1.apk](https://github.com/Wodecj/sfm/releases/download/v20261224.1/SFM-20261224.1.apk)（首次从旧壳切换时需先卸载旧版 `神秘` App）。 |
| 仅更新管理面板（不含核心与后端修复） | 下载单步脚本 [SFM-20261224.1.sh](https://github.com/Wodecj/sfm/releases/download/v20261224.1/SFM-20261224.1.sh)，支持从原版/R1、`v20261222`、`v20261222.1`、`v20261223` 一步升级。 |
| 只需要 P0 基础脚本/规则源修复（保留原版后端） | 下载 [SFM-20261223.zip](https://github.com/Wodecj/sfm/releases/download/v20261223/SFM-20261223.zip)。 |

请从对应 [Release 页面](https://github.com/Wodecj/sfm/releases) 的 `SHA256SUMS.txt` 核对文件校验值。GitHub 自动生成的 Source code 压缩包仅含仓库源码，无法直接刷入。

## 只更新面板（单步升级与回退）

将 `SFM-20261224.1.sh` 保存到手机 `/sdcard/Download/` 目录，在临时授权 Root 的 Termux 中执行：

```sh
# 1. 检查当前面板版本（只读，不修改文件）
su -c 'sh /sdcard/Download/SFM-20261224.1.sh check'

# 2. 一步升级（自动备份更新前版本）
su -c 'sh /sdcard/Download/SFM-20261224.1.sh'

# 3. 如需回退到更新前版本
su -c 'sh /sdcard/Download/SFM-20261224.1.sh restore'
```

## 本地开发、测试与构建

根目录打包脚本无需第三方 npm 依赖（仅需 Node.js >= 20）；前端管理面板位于独立的 [frontend/](frontend/) 工程中：

```sh
# 1. 编译独立 Vue 3 + Vite 管理面板（首次需先 cd frontend && npm install）
npm run build:frontend

# 2. 构建完整模块包 + 单步脚本 + SHA256SUMS.txt
# 首次运行会自动下载并校验 SHA-256 的原版底包 SFM-202408160739.zip 到 vendor/
npm run build

# 仅构建单步面板更新脚本（dist/SFM-<version>.sh）
npm run build:panel-script

# 运行全部自动化测试（含真实 sing-box 1.14 配置校验与 README/产物一致性检查）
npm test
```

## 目录结构

- `frontend/`：完整、独立、可编译的 Vue 3 + Vite + Less 管理面板源码工程（含 Ace 编辑器、Clash API 控制页、主题背景与版本栏）
- `daemon/`：纯 Go 静态编译守护进程源码（`sfm-daemon`：Web API、sing-box 1.14 编译层、AnyTLS/Clash/URI 订阅解析、纯 Go APK 标签读取、核心守护与 TUN/TProxy 网络控制）
- `android-app/`：开源原生 Android WebView 配套 App 源码（`targetSdk=35`、原生相册选择器）
- `module/`：Magisk / KernelSU / APatch 模块脚本、规则集与默认配置
- `panel/`：面向老版本单步覆盖脚本（`SFM-*.sh`）的 `index.html` 与 `Initialization.js` 源码
- `backend/`：P1/P2-1 阶段的 `sing-box 1.14` JS 编译参考实现与历史补丁测试
- `scripts/`：零依赖确定性构建脚本与单步面板脚本生成器
- `tests/`：Node.js 自动化测试套件
- `.github/workflows/`：CI 测试（含 Go 单测/竞态检测、APK 编译与真实 `sing-box v1.14.10 check`）与 Tag 自动构建发布流水线

## 安装前注意事项

- 适用于 ARM64 设备，**从 `v20261223.5` 起已完全不再依赖 Termux / Node.js / aapt**，直接在 Magisk / KernelSU / APatch 刷入即可。
- 首次使用请立即修改默认口令 `node`，避免将管理面板暴露到公网或不可信局域网。
- 安装前请备份 `/data/adb/sfm` 中的重要订阅和配置。

## 历史版本

版本号采用 `vYYYYMMDD` 及当日修订号 `vYYYYMMDD.1`、`vYYYYMMDD.2`。

- [v20261224.1 新增自定义字体大小与字体颜色（支持实时预览与跨端同步）](https://github.com/Wodecj/sfm/releases/tag/v20261224.1)
- [v20261224 完整独立可编译 Vue 3 前端源码工程 & 修复 README 命令版本不一致](https://github.com/Wodecj/sfm/releases/tag/v20261224)
- [v20261223.16 面板首页与设置页显示模块、面板、核心各自版本](https://github.com/Wodecj/sfm/releases/tag/v20261223.16)
- [v20261223.15 加速核心启动自动测速并首屏同步展示（无需点返回重进）](https://github.com/Wodecj/sfm/releases/tag/v20261223.15)
- [v20261223.14 修复编辑出站页「出站嵌套」与「引用出站提供者」列表为空](https://github.com/Wodecj/sfm/releases/tag/v20261223.14)
- [v20261223.13 主题背景新增「子卡片与边框不透明度」独立滑块（默认 46%）](https://github.com/Wodecj/sfm/releases/tag/v20261223.13)
- [v20261223.12 核心启动/重启后自动延迟测速 & 定时健康检查](https://github.com/Wodecj/sfm/releases/tag/v20261223.12)
- [v20261223.11 修复「操作核心 → 出站设置」策略组顺序与「设置 → 出站」不一致](https://github.com/Wodecj/sfm/releases/tag/v20261223.11)
- [v20261223.10 对齐 v20261222.1 清晰透明背景（去除模糊 + 清除旧页面缓存 + 沉浸式状态栏）](https://github.com/Wodecj/sfm/releases/tag/v20261223.10)
- [v20261223.8 修复点击「操作核心」白屏（内置 Clash API 1.14 兼容代理层）](https://github.com/Wodecj/sfm/releases/tag/v20261223.8)
- [v20261223.7 修复开源配套 App 启动闪退（DecorView NPE）](https://github.com/Wodecj/sfm/releases/tag/v20261223.7)
- [v20261223.6 增量升级自动迁移旧版规则集链接 & 消除 1.14 `download_detour` 警告](https://github.com/Wodecj/sfm/releases/tag/v20261223.6)
- [v20261223.5 P2-2 彻底去 Termux 化（纯 Go 静态守护进程版）](https://github.com/Wodecj/sfm/releases/tag/v20261223.5)
- [v20261223.4 P2-3 开源原生 WebView App 版](https://github.com/Wodecj/sfm/releases/tag/v20261223.4)
- [v20261223.3 P2-1 官方 sing-box v1.14.10 核心升级版](https://github.com/Wodecj/sfm/releases/tag/v20261223.3)
- [v20261223.2 支持 Magisk/KSU 在线更新版](https://github.com/Wodecj/sfm/releases/tag/v20261223.2)
- [v20261223.1 P1 后端安全与稳定性修复版](https://github.com/Wodecj/sfm/releases/tag/v20261223.1)
- [v20261223 P0 工程化与基础修复版](https://github.com/Wodecj/sfm/releases/tag/v20261223)
- [v20261222.1 全屏背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222.1)
- [v20261222 自定义背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222)
- [v202408160739.1 修复版 R1](https://github.com/Wodecj/sfm/releases/tag/v202408160739.1)
- [v202408160739 原版](https://github.com/Wodecj/sfm/releases/tag/v202408160739)
