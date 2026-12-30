# `sing-box` 补丁维护说明

本目录保存 SFM 基于官方 `SagerNet/sing-box` 源码构建时应用的轻量补丁。

## 当前补丁

- **`sing-box-unified-delay.patch`**（仅修改 `common/urltest/urltest.go`）
  - 作用：实现与 `ClashMetaForAndroid`（`mihomo` `unified-delay: true`）一致的**统一延迟（热连接）测速**——在**同一条 keep-alive TCP/TLS/代理连接**上连续发送两次 `HEAD` 请求，丢弃第一次握手耗时，仅统计第二次纯 RTT。若目标站点不支持长连接复用（尝试第二次建连时被 `dialed` 守卫拦截），则安全回退返回第一次冷连接延迟，不会误判节点超时。
  - 运行时开关：由 `SFM_UNIFIED_DELAY` 环境变量控制（`1`/`true`/`yes` 开启，其他值或未设置时回退为官方原版冷连接测速）。`sfm-daemon` 会根据「模块设置 → 统一延迟测速」（`config.yaml` 中 `unifiedDelay`，默认 `true`）自动传入，**无需修改 `box.json` 格式**。
  - 注意：启用本补丁后，模块内打包的 `sfm/singBox` 由 GitHub Actions 基于官方源码现编，SHA-256 与官方原包二进制不再逐字节一致。

## 升级 `sing-box` 大版本时的维护清单

每次修改 `version.json` 中的 `singBoxCore.version` 时，请按顺序检查：

1. **检查 `common/urltest/urltest.go` 上下文是否变化**：确认 CI 中 `git apply --check patches/sing-box-unified-delay.patch` 是否通过；若上游重构了 `urlTest()`，请基于新 tag 重新生成补丁。
2. **检查官方 `go.mod` 的 Go 版本要求**：同步更新 `.github/workflows/ci.yml` 和 `.github/workflows/release.yml` 中的 `setup-go` `go-version`。
3. **检查官方 `release/DEFAULT_BUILD_TAGS_OTHERS` 与 `release/LDFLAGS`**：确认跨平台构建 `GOOS=android GOARCH=arm64 CGO_ENABLED=0` 的 tag 与 `-ldflags`（如 `-checklinkname=0`）仍兼容。
4. **验证两种模式**：确认 `SFM_UNIFIED_DELAY=0`（冷连接）与 `SFM_UNIFIED_DELAY=1`（热连接）均正常测速且不破坏节点可用性判断，并通过真实 `sing-box check`。
5. **如未来官方原生支持 `unified-delay`**：直接切换为官方配置项并移除本补丁与 CI 源码编译步骤，恢复官方 SHA-256 校验原包。
