# 使用说明

## 从这里开始

- 刷入模块
- 重启
- 访问自动安装的神秘 app 或本机浏览器 `http://127.0.0.1:23333`，输入初始密码 `node`（首次登录后请立即修改默认口令）

## 出现问题检查步骤

- 检查 node 进程是否存在：

```shell
su -c 'pidof node'
```

- 检查 singBox 进程是否存在：

```shell
su -c 'pidof singBox'
```

- 查看神秘面板最下方的 log，或检查 `/data/adb/sfm/src/log/run.log` 和 `/data/adb/sfm/src/log/box.log`
- 检查配置文件有无出错：

```shell
su -c '/data/adb/sfm/singBox check -D /data/adb/sfm -c box.json'
```

- 前台运行检查运行时错误：

```shell
su -c '/data/adb/sfm/singBox run -D /data/adb/sfm -c box.json'
```

## 热点相关

神秘面板打开热点模式及兼容模式。
