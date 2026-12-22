# SFM 神秘模块

SingBox For Magisk 原作者为 Puer_Nya。本仓库保存原版和社区修订版。最新的 [20261222 自定义背景版](https://github.com/Wodecj/sfm/releases/tag/v20261222) 在 R1 基础上只更新了管理面板，模块内部版本仍显示 202408160739。

## 选择一个下载

| 使用情况 | 下载 | 使用方法 |
| --- | --- | --- |
| 已安装 202408160739 原版或 R1 | [面板更新脚本](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.sh) | 在 Termux 运行，无需重新刷入或重启手机 |
| 首次安装，需要自定义背景 | [完整模块 ZIP](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.zip) | 先阅读下方安装说明，保留 ZIP 格式 |
| 需要旧版 | [修复版 R1](https://github.com/Wodecj/sfm/releases/tag/v202408160739-r1) · [原版](https://github.com/Wodecj/sfm/releases/tag/v202408160739) | 两版都使用原始面板 |

每个版本的校验值都在对应的 Release 说明里。各版模块 ID 均为 `SingBox_For_Magisk`。GitHub 自动生成的 Source code 压缩包只含仓库说明，无法刷入。

## 修改背景

1. 在主页或「出站设置」底部点击「背景」，打开「主题背景」。
2. 选择海洋、森林、晚霞，或点击「选择背景图片」导入不超过 20 MiB 的本地图片。图片会以静态副本保存，长边最多 2560 像素。
3. 选择完整显示、裁剪铺满或拉伸铺满。裁剪时可拖动图片、双指缩放或使用滑杆放大至 4 倍。
4. 分别调节背景遮罩和卡片不透明度，点击「保存并应用」。要撤销自定义效果，点「恢复默认」后保存。

背景功能参考 [ClashMetaForAndroid](https://github.com/Wodecj/ClashMetaForAndroid)。图片由当前面板在本地处理。App 和浏览器分别保存设置，切换访问地址或清除站点数据后可能需要重新选择。若 App 无法唤起相册，可用浏览器打开本机面板并在浏览器内使用。

## 只更新面板

将 `SFM-20261222.sh` 保存到手机内部存储的 Download 目录。核对发布页的 SHA-256，临时授权 Termux 使用 Root，然后执行以下命令。

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh'
```

出现 `SFM_UPDATED` 或 `SFM_ALREADY_UPDATED` 后，刷新页面或重新打开面板。脚本只替换 `/data/adb/sfm/src/maho/index.html.gz`，更新前备份到 `/data/adb/sfm-panel-before-20261222.gz`。若文件和已知版本不匹配，脚本会停止。它不修改订阅、代理设置或配套 APK。

仅检查面板版本可执行

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh check'
```

如需从脚本生成的备份回退，执行以下命令并刷新。直接安装新版完整包的设备没有这份备份。

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh restore'
```

操作完成后可关闭 Termux 的临时 Root 授权。

## 完整模块安装前

适用于 ARM64 设备。请先备份重要数据和已有模块配置，在 Termux 中分别运行 `node -v` 和 `aapt v`，确认都能显示版本号。需要安装依赖时可参考 [Termux 软件包管理文档](https://github.com/termux/termux-packages/wiki/Package-Management)。

各版完整模块均保留原版的 Root 后台服务、递归 `7777` 权限设置、配套 APK 安装选项和网络转发逻辑。首次使用请修改默认口令，保持管理面板仅在本机访问。请在了解风险并信任包内程序后再安装。

## R1 的验证范围

R1 只修改了 `customize.sh`。当 Magisk 安装进程看不到 Termux 的私有目录时，R1 会报告检查失败。它不会关闭 Android 应用隔离。详见 [R1 安装说明](https://github.com/Wodecj/sfm/releases/tag/v202408160739-r1)。

在 Redmi K50、Android 14、Magisk 31.1 上，从已授权的 Termux 安装 R1 后，模块显示环境正常，本机管理页面返回 HTTP 200。未验证代理转发及其他机型。
