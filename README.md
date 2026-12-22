# SFM 202408160739 · 原版

[查看本版发布说明](https://github.com/Wodecj/sfm/releases/tag/v202408160739) · [SFM-202408160739.zip](https://github.com/Wodecj/sfm/releases/download/v202408160739/SFM-202408160739.zip)

原模块作者为 Puer_Nya。本次仅将原 ZIP 重命名为 `SFM-202408160739.zip`，文件内容保持不变。

## 下载与安装

在下方 Assets 中选择 **SFM-202408160739.zip**。Source code 压缩包无法刷入。

适用于 ARM64 设备，依赖 Termux 中的 Node.js 和 aapt。请先备份重要数据和已有配置。原安装脚本可能报 `unknown operand`，且会把 Node.js 启动失败统一显示为「node 损坏」。需要具体报错时可选用 [修复版 R1](https://github.com/Wodecj/sfm/releases/tag/v202408160739.1)。

原包以 Root 运行后台，递归设置 `7777` 权限，默认安装配套 APK，并包含网络转发及自动更新订阅的逻辑。请确认信任来源，首次使用时修改默认口令，不要将管理面板暴露到公网。

## SHA-256

```text
fdc6ec6824fa7345cf8f35c14535db5fa348e7c8d053d804b81b724f2f8ca0c5  SFM-202408160739.zip
```
