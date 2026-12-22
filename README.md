# SFM 20261222 · 自定义背景版

[查看本版发布说明](https://github.com/Wodecj/sfm/releases/tag/v20261222) · [SFM-20261222.sh](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.sh) · [SFM-20261222.zip](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.zip)

在 SFM 主页或「出站设置」底部点 **背景**。可以选择海洋、森林、晚霞或本地图片，调整裁剪、缩放、背景遮罩和卡片不透明度，再点「保存并应用」。自选图片上限 20 MiB，App 和浏览器各自保存。

### 两个附件选一个

**已安装 202408160739 原版或 R1** 的用户只需下载 [SFM-20261222.sh](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.sh) 到手机 Download 目录。校验后在临时授权 Root 的 Termux 中运行

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh'
```

看到 `SFM_UPDATED` 或 `SFM_ALREADY_UPDATED` 后刷新面板即可，无需重启。脚本备份并替换面板入口 `index.html.gz`，不改订阅、代理和 APK。遇到未知版本会停止。如需回退到脚本备份的面板，请执行

```sh
su -c 'sh /sdcard/Download/SFM-20261222.sh restore'
```

**首次安装** 请下载 [SFM-20261222.zip](https://github.com/Wodecj/sfm/releases/download/v20261222/SFM-20261222.zip)，请先在 Termux 中运行 `node -v` 和 `aapt v`，确认依赖可用。完整包基于 R1，79 个条目中仅面板入口内容有变化。日期标记本次面板发布，模块内部版本仍是 202408160739。完整包保留原有 Root 后台、递归 `7777` 权限、配套 APK 安装选项和网络转发逻辑，请先备份配置、修改默认口令并限制面板访问范围。GitHub 自动打包的 Source code 无法刷入。

### SHA-256

```text
58e4af782c23d720ea2638eb44b2a5a3c330f8cad301978a971ea6f440c4f6bf  SFM-20261222.zip
b63838a5f9673b1258d750c88340b7dde6e5b0eaf8f166e9aa1a5dd245cbfbde  SFM-20261222.sh
```
