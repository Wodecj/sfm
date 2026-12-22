# SFM 神秘模块

**[20261222.1 全屏背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222.1)** 支持自选图片、双指缩放和横竖屏自动适配。新选的图片默认等比例裁剪，铺满整个面板。

SingBox For Magisk 原作者为 Puer_Nya。本仓库保存原版和社区修订版。全屏版在 R1 基础上只更新管理面板，模块内部版本仍显示 `202408160739`。可通过下方的检查命令识别面板版本。

旧版 `v20261222-fullscreen` 对应新版 `v20261222.1`，已安装全屏版的设备无需重复更新。

## 选择下载

| 当前情况 | 下载及操作 |
| --- | --- |
| 首次安装 | 下载 [全屏版完整模块 ZIP](https://github.com/Wodecj/sfm/releases/download/v20261222.1/SFM-20261222.1.zip)，先阅读[安装注意事项](#完整模块安装前)。装好后无需再运行脚本。 |
| 已有原版或 R1，面板没有「背景」入口 | 下载 [① 自定义背景脚本](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.sh) 和 [② 全屏版脚本](https://github.com/Wodecj/sfm/releases/download/v20261222.1/SFM-20261222.1.sh)，依次执行。 |
| 已有 v20261222 自定义背景版 | 只下载 [② 全屏版脚本](https://github.com/Wodecj/sfm/releases/download/v20261222.1/SFM-20261222.1.sh)，从第 ② 步开始。 |
| 已有 v20261222.1 全屏版 | 无需更新，直接打开「背景」调整显示方式。 |

请从对应的 [Release 页面](https://github.com/Wodecj/sfm/releases) 核对文件的 SHA-256。各版模块 ID 均为 `SingBox_For_Magisk`。GitHub 自动生成的 Source code 压缩包只含仓库说明，无法刷入。

## 修改背景

1. 在主页或「出站设置」底部点击「背景」，打开「主题背景」。
2. 选择海洋、森林、晚霞，或导入不超过 20 MiB 的本地图片。面板保存静态副本，长边最多 2560 像素。
3. 默认「裁剪铺满」会保留图片比例，超出屏幕的部分会被裁掉。点击「调整裁剪位置」可拖动图片、双指缩放或使用滑杆放大至 4 倍。要保留整张图片可选「完整显示」，允许变形时可选「拉伸铺满」。
4. 分别调节背景遮罩和卡片不透明度，点击「保存并应用」。要恢复原始外观，点击「恢复默认」后保存。

从上一版升级时，原有「完整显示」会先按「裁剪铺满」显示。可手动切回「完整显示」并保存。原有裁剪位置、缩放比例和拉伸模式会保留。

背景功能参考 [ClashMetaForAndroid](https://github.com/Wodecj/ClashMetaForAndroid)。图片由当前面板在本地处理。App 和浏览器分别保存设置，切换访问地址或清除站点数据后可能需要重新选择。若 App 无法唤起相册，可用浏览器打开本机面板并在浏览器内使用。

## 只更新面板

将所需的 `.sh` 文件按原名保存到手机内部存储的 Download 目录。核对校验值后，在临时授权 Root 的 Termux 中执行。脚本只备份并替换 `/data/adb/sfm/src/maho/index.html.gz`，不改订阅、代理设置或配套 APK。

**① 原版或 R1 升级到自定义背景版**

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh'
```

看到 `SFM_UPDATED` 或 `SFM_ALREADY_UPDATED` 后再做第 ② 步。已有自定义背景版的设备可跳过第 ① 步。

**② 自定义背景版升级到全屏版**

```sh
su -c 'sh /sdcard/Download/SFM-20261222.1.sh'
```

看到 `SFM_UPDATED` 或 `SFM_ALREADY_UPDATED` 后刷新面板即可，无需重启手机。若出现 `SFM_ERROR`，请停止并核对当前版本及备份。脚本遇到不匹配的文件时会停止，避免覆盖自定义改动。

### 检查面板版本

以下命令只检查文件，不会安装更新。

```sh
su -c 'sh /sdcard/Download/SFM-20261222.1.sh check'
```

`SFM_FULLSCREEN` 表示已是全屏版，`SFM_THEME` 表示可以执行第 ② 步。全屏版脚本只识别这两个版本。原版或 R1 可改用 `SFM-20261222.sh check` 检查，输出 `SFM_BASE` 时从第 ① 步开始。

### 回退面板

每个脚本单独保存更新前的面板。仅当对应备份存在且校验通过时才能回退。直接安装完整包不会生成这些备份。

从全屏版退回自定义背景版，使用备份 `/data/adb/sfm-panel-before-20261222-fullscreen.gz`。

```sh
su -c 'sh /sdcard/Download/SFM-20261222.1.sh restore'
```

如需继续退回原版或 R1 面板，使用备份 `/data/adb/sfm-panel-before-20261222.gz`。

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh restore'
```

操作完成后刷新面板，并关闭 Termux 的临时 Root 授权。

## 完整模块安装前

适用于 ARM64 设备。请先备份重要数据和已有模块配置，在 Termux 中分别运行 `node -v` 和 `aapt v`，确认都能显示版本号。需要安装依赖时可参考 [Termux 软件包管理文档](https://github.com/termux/termux-packages/wiki/Package-Management)。

各版完整模块均保留原版的 Root 后台服务、递归 `7777` 权限设置、配套 APK 安装选项和网络转发逻辑。首次使用请修改默认口令，保持管理面板仅在本机访问。请在了解风险并信任包内程序后再安装。

## R1 的验证范围

R1 只修改了 `customize.sh`。当 Magisk 安装进程看不到 Termux 的私有目录时，R1 会报告检查失败。它不会关闭 Android 应用隔离。详见 [R1 安装说明](https://github.com/Wodecj/sfm/releases/tag/v202408160739.1)。

在 Redmi K50、Android 14、Magisk 31.1 上，从已授权的 Termux 安装 R1 后，模块显示环境正常，本机管理页面返回 HTTP 200。未验证代理转发及其他机型。

## 历史版本

版本号采用日期加当日修订号。当天首版用 `v20261222`，后续依次用 `v20261222.1`、`v20261222.2`、`v20261222.3`。每个版本对应一个独立提交。

- [20261222 自定义背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222)
- [202408160739.1 修复版 R1](https://github.com/Wodecj/sfm/releases/tag/v202408160739.1)
- [202408160739 原版](https://github.com/Wodecj/sfm/releases/tag/v202408160739)
