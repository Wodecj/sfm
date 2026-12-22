# SFM 神秘模块

这里分别提供 SingBox For Magisk 的 202408160739 原版和依赖检测修复版。原模块作者为 Puer_Nya，R1 是基于原包制作的社区修订版。

| 版本 | 适用场景 | 下载 |
| --- | --- | --- |
| [修复版 R1](https://github.com/Wodecj/sfm/releases/tag/v202408160739-r1) | 排查 `unknown operand`、`node 损坏` 等安装报错 | [下载 R1 ZIP](https://github.com/Wodecj/sfm/releases/download/v202408160739-r1/SFM-202408160739-diag-r1.zip) |
| [原版](https://github.com/Wodecj/sfm/releases/tag/v202408160739) | 保留原始安装行为，用于版本对照 | [下载原版 ZIP](https://github.com/Wodecj/sfm/releases/download/v202408160739/SFM-202408160739-original.zip) |

两个包的模块 ID 都是 `SingBox_For_Magisk`，请选择其中一个。GitHub 自动生成的 Source code 压缩包只包含仓库说明，无法刷入。每个 Release 都附有模块 ZIP 的 SHA-256。

## 安装前

适用于 ARM64 设备。请先备份重要数据和已有模块配置，在 Termux 中分别运行 `node -v` 和 `aapt v`，确认都能显示版本号。需要安装依赖时可参考 [Termux 软件包管理文档](https://github.com/termux/termux-packages/wiki/Package-Management)。

两版均保留原版的 Root 后台服务、递归 `7777` 权限设置、配套 APK 安装选项和网络转发逻辑。首次使用请修改默认口令，保持管理面板仅在本机访问。请在了解风险并信任包内程序后再安装。

## R1 的验证范围

R1 只修改了 `customize.sh`。当 Magisk 安装进程看不到 Termux 的私有目录时，R1 会报告检查失败。它不会关闭 Android 应用隔离。详见 [R1 安装说明](https://github.com/Wodecj/sfm/releases/tag/v202408160739-r1)。

在 Redmi K50、Android 14、Magisk 31.1 上，从已授权的 Termux 安装 R1 后，模块显示环境正常，本机管理页面返回 HTTP 200。未验证代理转发及其他机型。
