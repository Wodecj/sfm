# SFM 神秘模块

SingBox For Magisk 原作者为 Puer_Nya。本仓库将 SFM 的脚本、配置、管理面板源码和自动化构建/测试流程纳入版本管理，并提供持续维护的社区版本。

当前最新版本：**[v20261223（P0 工程化与基础修复版）](https://github.com/Wodecj/sfm/releases/tag/v20261223)**

## 本版改进（v20261223 / P0）

- **规则源与默认配置修复**：
  - 将 `baseConfig.yaml` 中已 404 失效的 5 个 `UptonEdward/sing-geosite`、不兼容当前内核的 `Yuu518`（SRS v4）以及停更的 `CHIZI-0618` 规则集全部统一替换为活跃维护的 `MetaCubeX/meta-rules-dat`（SRS v2）。
  - 清理未引用的 3 个旧版 Bilibili `.srs` 冗余文件。
  - 默认模式调整为 `规则模式-我不免流-FakeIP`，`outbound-unknown` 默认走 `本机直连`（免流模式与出站仍保留为可选项）。
- **安装与启动脚本修复（`customize.sh` / `service.sh`）**：
  - 修复 `customize.sh` 中无效 POSIX `goto`、未定义 `${BUSYBOX}`、无参 `kill_node`、缺失 `modulePath` 导致覆盖升级异常等问题。
  - 去除安装时暴力 `pm clear` 清除 KernelSU / APatch 管理器全部数据的危险逻辑。
  - `service.sh` 同步 R1 依赖检查、自动确保日志目录存在、去除 bashism 语法。
  - 收敛安装和启动权限：移除递归 `7777`（SUID/SGID 全员可写），改为安全权限（目录/可执行 `0755`，普通文件 `0644`，`config.yaml` `0600`）。
- **面板与自定义背景优化**：
  - 修复全屏裁剪/预览时旋转屏幕或切换深浅色覆盖底层背景的 `refresh()` Bug。
  - IndexedDB 改为直接存 `Blob` + `ObjectURL`（兼容读取旧版 Base64 数据），支持 `createImageBitmap` 解码降内存与 WebP 编码失败自动回退 JPEG，并增加卡片毛玻璃效果提升文字可读性。
  - 修复 `Initialization.js` 在未知 WebView UA 下直接抛异常白屏的问题。
  - 合并为**单步离线面板更新脚本** `SFM-20261223.sh`：无论当前是原版/R1、`v20261222` 还是 `v20261222.1`，均可一步升级并支持回退。
- **项目工程化与自动化发布**：
  - 所有文本源码、配置、面板、测试和构建脚本纳入 Git 管理，通过 GitHub Actions 自动测试、构建完整模块 ZIP、单步 `.sh` 脚本与 `SHA256SUMS.txt`。

## 选择下载

| 当前情况 | 下载及操作 |
| --- | --- |
| 首次安装 / 完整升级（推荐） | 下载 [SFM-20261223.zip](https://github.com/Wodecj/sfm/releases/download/v20261223/SFM-20261223.zip)，在 Magisk / KernelSU / APatch 中刷入。 |
| 仅更新管理面板（不覆盖模块配置与脚本） | 下载单步脚本 [SFM-20261223.sh](https://github.com/Wodecj/sfm/releases/download/v20261223/SFM-20261223.sh)，支持从原版/R1、`v20261222`、`v20261222.1` 直接一步升级。 |

请从对应 [Release 页面](https://github.com/Wodecj/sfm/releases) 的 `SHA256SUMS.txt` 核对文件校验值。GitHub 自动生成的 Source code 压缩包仅含仓库源码，无法直接刷入。

## 只更新面板（单步升级与回退）

将 `SFM-20261223.sh` 保存到手机 `/sdcard/Download/` 目录，在临时授权 Root 的 Termux 中执行：

```sh
# 1. 检查当前面板版本（只读，不修改文件）
su -c 'sh /sdcard/Download/SFM-20261223.sh check'

# 2. 一步升级（自动备份更新前版本）
su -c 'sh /sdcard/Download/SFM-20261223.sh'

# 3. 如需回退到更新前版本
su -c 'sh /sdcard/Download/SFM-20261223.sh restore'
```

## 本地开发、测试与构建

本仓库无需任何第三方 npm 依赖（仅需 Node.js >= 20）：

```sh
# 运行全部自动化测试
npm test

# 仅构建单步面板更新脚本（dist/SFM-<version>.sh）
npm run build:panel-script

# 构建完整模块包 + 单步脚本 + SHA256SUMS.txt
# 首次运行会自动下载并校验 SHA-256 的原版底包 SFM-202408160739.zip 到 vendor/
npm run build
```

## 目录结构

- `module/`：Magisk / KernelSU / APatch 模块脚本、规则集与默认配置
- `panel/`：管理面板 `index.html`（含全屏自定义背景）与 `Initialization.js` 源码
- `scripts/`：零依赖确定性构建脚本与单步面板脚本生成器
- `tests/`：Node.js 自动化测试套件
- `.github/workflows/`：CI 测试与 Tag 自动构建发布流水线

## 安装前注意事项

- 适用于 ARM64 设备，当前版本仍依赖 Termux 中的 `nodejs` 和 `aapt`（请在 Termux 中运行 `node -v` 和 `aapt v` 确认正常）。
- 首次使用请立即修改默认口令 `node`，避免将管理面板暴露到公网或不可信局域网。
- 安装前请备份 `/data/adb/sfm` 中的重要订阅和配置。

## 历史版本

版本号采用 `vYYYYMMDD` 及当日修订号 `vYYYYMMDD.1`、`vYYYYMMDD.2`。

- [v20261222.1 全屏背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222.1)
- [v20261222 自定义背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222)
- [v202408160739.1 修复版 R1](https://github.com/Wodecj/sfm/releases/tag/v202408160739.1)
- [v202408160739 原版](https://github.com/Wodecj/sfm/releases/tag/v202408160739)
