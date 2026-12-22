# SFM 神秘模块 · 202408160739 修复版 R1

基于 Puer_Nya 的 [202408160739 原版](https://github.com/Wodecj/sfm/releases/tag/v202408160739) 制作。R1 改进了 Termux 依赖检测，保留原版面板。

[下载 R1 完整模块 ZIP](https://github.com/Wodecj/sfm/releases/download/v202408160739-r1/SFM-202408160739-diag-r1.zip) · [查看发布说明](https://github.com/Wodecj/sfm/releases/tag/v202408160739-r1)

请下载完整模块，GitHub 自动生成的 Source code 压缩包无法刷入。

## 修复内容

- 修正启动模式判断和依赖包检查，避免包名或空输出引起的 `unknown operand` 报错。
- 分别检查 Termux 中的 dpkg、Node.js 和 aapt。失败时输出 `[SFM-DIAG]` 提示，区分文件不可见、缺少执行权限和程序启动失败。
- 启动失败时临时取消 `LD_LIBRARY_PATH` 做一次对照测试。原检查失败仍会停止安装。

仅 `customize.sh` 有变动，其余 78 个 ZIP 条目的内容与原版一致。模块内部版本号保持不变。原包的 Root 后台、递归 `7777` 权限、配套 APK 和网络转发逻辑均保留。安装前请备份，确认信任包内程序，首次使用后修改默认口令。

## 当 Magisk 找不到 Termux 依赖时

如果 Termux 内 `node -v` 和 `aapt v` 正常，安装日志却同时显示 `dpkg: not found` 和两个文件不可见，请先检查安装进程能否访问 Termux 目录。R1 不会关闭应用隔离。

在 Redmi K50、Android 14、Magisk 31.1 上，以下操作通过了实机验证。

1. 把上面的 R1 模块 ZIP 保存到手机的 Download 目录，保持文件名不变。
2. 在 Magisk 的「超级用户」中临时授权 Termux。在 Termux 中执行 `su -c id`，确认显示 `uid=0`。
3. 在 Termux 中运行下方 [Magisk 安装命令](https://topjohnwu.github.io/Magisk/tools.html)，按提示选择是否安装配套 APK。

```sh
su -c 'magisk --install-module /sdcard/Download/SFM-202408160739-diag-r1.zip'
```

4. 确认安装成功后重启并解锁一次，打开本机面板 `http://127.0.0.1:23333/`。完成后撤销不再需要的临时授权。

实测模块显示「环境正常」，Node 后台运行，本机面板返回 HTTP 200。配套 APK 在测试机上单独补装。未验证代理联网、旧配置迁移或其他设备。

## SHA-256

```text
9ba4388e4db46d65d34bd1f16cd5a596aeb30e3256cb44602e0b4038af35b185  SFM-202408160739-diag-r1.zip
```
