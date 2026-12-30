# 更新日志（Changelog）

## [v20261230] - 新增真统一延迟测速（对齐 ClashMetaForAndroid）+ 开关 + 全局并发限流 16

- **基于官方 `sing-box v1.14.10` 源码应用轻量 `unified-delay` 补丁（[patches/sing-box-unified-delay.patch](patches/sing-box-unified-delay.patch)、[patches/README.md](patches/README.md)）**：
  - 仅修改 `common/urltest/urltest.go`：开启时在**同一条 keep-alive 连接**上连续发送两次 `HEAD` 请求，丢弃第一次握手耗时，仅统计第二次纯 RTT，与 `ClashMetaForAndroid`（`unified-delay: true`）测速口径完全一致；若目标不支持连接复用，自动回退返回第一次冷连接延迟，不会误判超时。
  - GitHub Actions CI/Release 切换为 Go 1.26 + 缓存构建 `linux/amd64` 与 `android/arm64` 核心（[ci.yml](.github/workflows/ci.yml)、[release.yml](.github/workflows/release.yml)、[build.mjs](scripts/build.mjs)）。
  - **维护提示**：以后升级 `sing-box` 大版本时需同步核对 `patches/sing-box-unified-delay.patch` 与 `patches/README.md` 中的升级检查清单；此时模块内 `sfm/singBox` 不再与官方原包二进制逐字节 SHA-256 相同。
- **「模块设置」新增「统一延迟测速（对齐 Clash Meta）」开关（默认开启）（[state.go](daemon/state.go)、[api_maho.go](daemon/api_maho.go)、[kernel.go](daemon/kernel.go)、[EditMahoConfig.vue](frontend/src/components/EditMahoConfig.vue)）**：
  - 默认开启（旧版 `config.yaml` 缺失该字段时自动视为开启），通过 `SFM_UNIFIED_DELAY=1/0` 环境变量传入核心，无需改动 `box.json` 结构；可随时关闭并重启核心切回冷连接测速。
- **启动自动测速改为全局限流并发 `16`（[clash_proxy.go](daemon/clash_proxy.go)）**：
  - 将原每订阅独立 `64` 并发（`64 × 订阅数`）收敛为共享信号量 `16`，消除多订阅并发 TLS 握手排队导致的延迟虚高。
- **补充测试（[daemon_test.go](daemon/daemon_test.go)、[module.test.mjs](tests/module.test.mjs)）**。

## [v20261225.7] - 修复 Android 下纯 Go 守护进程无法解析域名（`[::1]:53`）导致订阅拉取失败

- **新增 Android DNS 回退解析与系统 CA 证书加载（[android_net.go](daemon/android_net.go)、[main.go](daemon/main.go)、[parsers.go](daemon/parsers.go)）**：
  - 根因：Android 无 `/etc/resolv.conf`，`CGO_ENABLED=0` 静态编译的 `sfm-daemon` 默认回退到 `[::1]:53` 解析域名，导致核心开启或关闭时拉取订阅均报错 `connection refused`。
  - 修复：当缺少 `/etc/resolv.conf` 时自动配置多组可靠公网 DNS 顺序回退解析（`223.5.5.5` / `119.29.29.29` / `114.114.114.114` / `1.1.1.1` / `8.8.8.8`，IPv4 优先）；显式加载 `/apex/com.android.conscrypt/cacerts` 与 `/system/etc/security/cacerts` 根证书；直连失败且核心运行时自动回退经本机 `mixed`/`http` 入站代理重试一次。
- **完善报错提示与解压完整性校验（[api_subs.go](daemon/api_subs.go)、[SubsPart.vue](frontend/src/components/Index/SubsPart.vue)、[customize.sh](module/customize.sh)）**：
  - 单个订阅拉取失败时同步写入日志并弹窗提示具体原因。
  - `customize.sh` 检查 `unzip` 返回码，安装包下载截断时直接给出清晰中文提示。
- **补充测试（[daemon_test.go](daemon/daemon_test.go)、[module.test.mjs](tests/module.test.mjs)）**。

## [v20261225.6] - 修复无 IPv6 路由网络下开启核心后国内直连报错（network is unreachable）

- **自动适配 IPv4-only 网络并让 TUN 模式真正遵循 `ipv6` 开关（[compiler.go](daemon/compiler.go)、[kernel.go](daemon/kernel.go)）**：
  - 根因：在仅 IPv4 网络下（或用户已关闭 `ipv6` 开关），TUN 仍分配了 `fdfe:dcba:9876::1/126` 且 FakeIP 仍分配 `fc00::/18`，导致系统及核心向国内直连地址（如 `240e:...`）发起 IPv6 连接并大量报错 `dial tcp [...]: connect: network is unreachable`，而国外流量经代理节点转发仍正常。
  - 修复：启动核心前通过零发包 UDP6 路由表探测当前网络是否具备可用公网 IPv6 路由；当关闭 `ipv6` 或未检测到公网 IPv6 路由时，自动移除 TUN IPv6 地址与 FakeIP `inet6_range`、对 `AAAA` 查询返回空 `NOERROR`、并将 `route.default_domain_resolver` 设为 `ipv4_only`；双栈网络下默认设为 `prefer_ipv4` 提升国内直连稳定性。
- **优化默认直连 DNS 优先级（[baseConfig.yaml](module/sfm/src/baseConfig.yaml)）**：将 `direct-dns` 首位从 `114.dns` 调整为更稳定的 `dns.alidns.com`（`223.5.5.5`）。
- **补充单元测试（[daemon_test.go](daemon/daemon_test.go)）**：新增 `TestCompileIPv6DisabledPreventsUnreachableDomesticIPv6`。

## [v20261225.5] - 统一首页快捷节点与出站设置的延迟分级与配色风格

- **统一全局延迟区间与配色（[style.css](frontend/src/style.css)、[QuickNodeSelector.vue](frontend/src/components/Index/QuickNodeSelector.vue)、[ProxyItem.vue](frontend/src/components/ClashApiPart/PickupProxies/ProxyItem.vue)、[ProxySquare.vue](frontend/src/components/ClashApiPart/PickupProxies/ProxySquare.vue)）**：
  - 沿用原版配色变量（`--n-g: #67c23a`、`--n-y: #d4b75c`、`--n-o: #e67f3c`、`--n-r: #888888`），新增同色系 `--n-red: #f56c6c`。
  - 统一所有位置的延迟分级：`0～100ms` 绿、`101～200ms` 黄、`201～500ms` 橙、`> 500ms` 红、未测速或超时灰，彻底消除首页快捷节点与「出站设置」颜色不一致的问题。
- **补充回归测试（[panel.test.mjs](tests/panel.test.mjs)）**。

## [v20261225.4] - 首页新增轻量级「快捷节点」区域与底部节点选择面板

- **首页快捷切换卡片（[QuickNodeSelector.vue](frontend/src/components/Index/QuickNodeSelector.vue)、[SingBoxPart.vue](frontend/src/components/Index/SingBoxPart.vue)）**：
  - 核心运行期间，在首页状态信息与操作按钮之间展示紧凑透明的快捷节点卡片，可直接切换策略组、一键 `⚡ 测速`、查看当前节点与实时延迟，点击卡片打开底部节点面板，无需反复进入「操作核心 → 出站设置」。
- **底部节点选择面板（参考 Clash Meta 体验）**：
  - 支持手势下拉或点击遮罩关闭、关键词即时搜索、**全部 / 最近 / 低延迟** 三类筛选、**延迟排序 / 名称排序 / 默认排序**（自动记忆上次所选策略组与排序方式）、一键测速（优先组测速接口并兼容分批单节点测速回退）、当前节点高亮与 `✓` 标记、切换成功自动关闭并清理关联旧连接。
- **实时同步与完整主题适配（[CommonFunction.js](frontend/src/components/ClashApiPart/CommonFunction.js)）**：
  - 与原「出站设置」共用同一套 Clash API 与策略组顺序（`GET /api/proxies`），切换节点时双向同步「最近使用」记录并自动定时刷新；修复 `CommonFunction.js` 中策略组名未执行 `encodeURIComponent` 的潜在问题。
  - 完整适配默认浅/深色主题、自定义背景、卡片/子卡片透明度、自定义字体大小及自定义字体颜色（含 `Teleport` 弹层）。
- **支持关闭首页快捷节点（[EditMahoConfig.vue](frontend/src/components/EditMahoConfig.vue)）**：
  - 在「模块设置」新增「首页显示快捷节点」开关（默认开启），关闭后首页隐藏快捷节点区域。
- **补充回归测试（[panel.test.mjs](tests/panel.test.mjs)）**。

## [v20261225.3] - 新增完整升级预构建校验与自动回退机制（含重启后延迟升级回退）

- **完整升级备份与原子切换（[customize.sh](module/customize.sh)）**：
  - 备份时间戳由分钟级升级为**秒级唯一目录**（`YYYYMMDDHHMMSS`，同秒冲突自动追加 `-1`/`-2`），杜绝重复刷入时备份目录互相覆盖污染。
  - **改为预构建 + 校验 + 原子 `mv` 切换**：先在临时目录 `/data/adb/sfm.stage.$$` 完成新文件拷贝、保留旧版 `singBox`（新核心写入 `singBox.new`）、全量拷贝全部用户数据（`ProxyProviders/`、`RuleProviders/`、`Dashboard/`、`src/FileProviders/`、`src/maho-bg/`、`src/log/`、`box.json` 与各类 `.db`/`yaml`）及权限设置，并校验 `sfm-daemon --version` 与关键配置完整性；任意步骤失败（如空间不足）直接删除临时目录并中止，**原 `/data/adb/sfm` 零改动**。
  - 通过原子目录重命名将**完整的旧版 `/data/adb/sfm`（含 `singBox`、`sfm-daemon`、全部用户配置与自定义文件）**快照至 `/data/adb/sfm.old/<timestamp>`，并写入 `.sfm-backup-complete` 标记与 `.sfm-old-module.prop`。
- **升级失败自动完整回退（[customize.sh](module/customize.sh)、[service.sh](module/service.sh)）**：
  - **立即重启升级**：启动新版本后轮询进程存活与本机回环 HTTP 健康状态（最多 10 秒）；若启动失败、退出或健康检查未通过，自动停止故障进程、保存故障日志至 `/data/adb/sfm/src/log/upgrade-failed.log`、原子回退全部旧版数据目录、重启旧版后端，并调用 `abort` 让 Magisk/KSU/APatch 自动丢弃 `modules_update` 中的新模块；同时通过 `EXIT` trap 兜底异常中断，并将配套 App 更新延后至后端健康检查通过后执行。
  - **「下次启动时更新」延迟回退**：写入 `.pending_upgrade` 标记；下次开机 `service.sh` 验证新 `sfm-daemon` 存活与 HTTP 就绪，若缺失、无权限或启动失败，自动回退旧版数据目录与 `module.prop`、保存 `upgrade-failed.log` 并拉起旧版后端，仅在确认健康后才清理标记并保留最近 2 份有效备份。
- **补充回归测试（[module.test.mjs](tests/module.test.mjs)）**：新增静态约束与 Unix/CI 实测 POSIX `sh` 行为测试（覆盖延迟升级开机回退、备份目录防碰撞与 `stage_upgrade` 全量保留验证）。

## [v20261225.2] - 修复配套 APK 版本号长期停留在 20261223.4 (100) 的构建问题

- **修复配套 APK `versionName` / `versionCode` 未跟随发版更新（[AndroidManifest.xml](android-app/AndroidManifest.xml)、[build-apk.sh](android-app/build-apk.sh)）**：
  - 根因：`AndroidManifest.xml` 中写死了 `versionName="20261223.4"` 与 `versionCode="100"`，而 `aapt2 link` 未传 `--replace-version`，导致历次构建的 `SFM-*.apk` 内部版本始终被清单文件覆盖为 `20261223.4 (100)`。
  - 修复：移除清单中的硬编码版本号、`aapt2 link` 增加 `--replace-version`，并在构建脚本末尾新增 `aapt2 dump badging` 强校验（不匹配直接失败），本版 APK 正确输出 **`20261225.2`（`versionCode: 130`）**。
  - 同步在 [app.test.mjs](tests/app.test.mjs) 添加防回归断言。

## [v20261225.1] - 完成审计改进项 #9～#19（引用联动、安全与可复现构建、Vite 6 零漏洞、后台省电）

- **出站组改名引用联动与重名校验（[api_box.go](daemon/api_box.go)）**：重命名 `selector`/`urltest` 策略组时自动同步更新 `route.final`、`route.rules`（含嵌套）、其他策略组 `outbounds`/`default`、`rule_set.download_detour` 和 `dns.servers.detour`；添加/编辑 DNS 服务器与出站组时拒绝重复 `tag`，避免破坏排序。
- **尊重 FakeIP IPv6 留空设置（[compiler.go](daemon/compiler.go)）**：清空 FakeIP `inet6_range` 后不再被编译器强行写回 `fc00::/18`。
- **更稳健的原子写入与背景并发锁（[state.go](daemon/state.go)、[api_maho.go](daemon/api_maho.go)）**：`writeFileAtomic` 改为 `os.CreateTemp` + `Chmod` + `Sync` + `Close` + `Rename`，防止并发写临时文件冲突或断电损坏；`handleBackground` 增加 `bgMu` 互斥锁保护 `meta.json` 与 `image.bin` 成对读写。
- **鉴权与代理细节加固（[main.go](daemon/main.go)、[clash_proxy.go](daemon/clash_proxy.go)、[kernel.go](daemon/kernel.go)）**：API 与 Clash 代理密钥校验改用 `crypto/subtle.ConstantTimeCompare`；HTTP 服务配置 `ReadHeaderTimeout: 10s`；`GET /proxies` 先鉴权再等待启动测速；上游请求透传 `r.Context()`；兼容代理失败回退直连后同样执行 `singBox check`。
- **前端请求层加固与后台省电（[pfetch.js](frontend/src/lib/pfetch.js)、[SingBoxPart.vue](frontend/src/components/Index/SingBoxPart.vue)、[LogPart.vue](frontend/src/components/Index/LogPart.vue)）**：超时接入 `AbortController`；默认仅对 `GET`/`HEAD` 重试（不再误重试 `POST`/`PUT`/`DELETE`）；修复空 JSON 返回 `FormData`；页面切后台时轮询放宽至 `10s`，回前台立即刷新。
- **可复现构建与零依赖漏洞（`daemon/go.sum`、[ci.yml](.github/workflows/ci.yml)、[release.yml](.github/workflows/release.yml)、[frontend/package.json](frontend/package.json)）**：提交 `daemon/go.sum` 并移除 CI 中的 `go mod tidy`，恢复 Go 缓存；升级 `vite` 至 `6.4.6`，`npm --prefix frontend audit` 达成 **0 漏洞**。
- **补充回归测试（[daemon_test.go](daemon/daemon_test.go)、[panel.test.mjs](tests/panel.test.mjs)）**：新增出站改名/重名、FakeIP IPv6 留空、未授权 `/proxies` 快速拒绝、畸形订阅防崩溃及 `pfetch` 超时/重试校验。

## [v20261225] - 稳定性与安全加固（修复 #1～#8）及大幅精简遗留冗余代码

- **核心生命周期与网络安全加固（[kernel.go](daemon/kernel.go)）**：
  - 消除核心启停/重启/守护竞态：增加 `opMu` 串行化启停与 `ReloadTProxyAP`，`stopInner()` 等待 `exitDone` 确保旧进程退出回调清理完毕再启动新核心；保存 `guardTimer` 并在手动停止/重启时立即取消，避免 2 秒内快速重启误触发守护。
  - 移除 `sh -c` 拼接执行 `iptables`/`ip6tables`/`ip`：改为直接传参执行 `exec.Command` 并校验合法网卡名（`validIfaceName`），杜绝 root 命令注入风险并减少子进程 shell 开销。
- **配置保存错误处理与订阅拉取竞态修复（[api_box.go](daemon/api_box.go)、[api_maho.go](daemon/api_maho.go)、[api_subs.go](daemon/api_subs.go)、[parsers.go](daemon/parsers.go)）**：
  - 补齐全部 26+ 处 `SaveConfigLocked()` / `SaveBaseConfigLocked()` 错误检查，磁盘满或权限异常时明确记录日志并返回 `500`，不再静默吞错丢失配置（`PATCH /api/maho` 失败时同步回滚内存状态）。
  - `UpdateProvider` 先在加锁状态下拷贝订阅字段快照再拉取，写回缓存文件与元数据前再次校验订阅仍存在且链接未变，避免数据竞争及删改后复活僵尸缓存文件。
- **前端实时连接与 XSS 修复（[ClashWS.js](frontend/src/components/ClashWS.js)、[Textarea.vue](frontend/src/components/CommonComponents/Textarea.vue)）**：
  - `ClashWS.js` 实时清理已关闭连接条目（解决长时间打开内存与流量计算持续膨胀），兼容 `connections: null` 与缺失 `processPath`，并在 `stopWS()` / `error` / `close` 时正确清理重试定时器与连接状态。
  - `Textarea.vue` 移除 `v-html` 未转义渲染与未定义的 `@keydown.enter="addBlank"`，改为纯文本 `pre-wrap` 安全撑高。
- **自动清理旧版备份（[customize.sh](module/customize.sh)）**：
  - 增量升级时自动清理 `/data/adb/sfm.old/` 旧备份，仅保留最近 **2 份**，防止长期升级占用手机存储空间。
- **大幅精简遗留冗余代码（约 -1,900 行）**：
  - 彻底移除已退役的 Termux Node.js 后端补丁目录 `backend/` 及其测试（`tests/backend.test.mjs`、`tests/singbox114.test.mjs`），仅保留纯 Go 守护进程与真实 `sing-box 1.14` 校验。
  - 移除与 `frontend/` 重复且不兼容 `v20261224+` 产物的旧版单步脚本流水线（`panel/`、`scripts/generate-panel-script.mjs` 与 `SFM-*.sh` 构建目标），全仓统一以独立可编译 Vue 3 `frontend/` 为唯一前端源码，升级统一走 Magisk 在线更新 / `SFM-*.zip`。

## [v20261224.1] - 新增自定义字体大小与字体颜色（支持实时预览与跨端同步）

- **外观弹窗新增「文字样式」设置（[personalize.js](frontend/src/personalize.js) / [personalize.css](frontend/src/personalize.css)）**：
  - **自定义字体大小**：支持 `80% – 140%`（步进 `5%`，默认 `100%`）全局等比缩放，首页、订阅、出站节点、日志与设置页全部平滑跟随，弹窗实时预览；默认主题与自定义壁纸主题下均可独立生效。
  - **自定义字体颜色**：提供 `自动（跟随主题）` + 7 组精选配色预设（深墨、纯白、雾银、海蓝、樱粉、翠绿、琥珀）以及原生自由取色器，自动保留日志级别徽章与透明占位元素的可读性。
  - **持久化与跨端同步（[api_maho.go](daemon/api_maho.go)）**：`/api/maho/background` 接口新增 `fontSize`、`fontColor` 校验与持久化，配套 App 与手机浏览器自动同步，「恢复默认」一键还原。

## [v20261224] - 完整独立可编译 Vue 3 前端源码工程 & 修复 README 命令版本不一致

- **前端完整源码化与独立可编译工程（[frontend/](frontend/)）**：
  - 将原本仅以编译产物形式打包在 2024 底包中的 Vue 3 + Vue Router + Less + Ace 编辑器管理面板完整还原并整理为独立 Vite 工程（`frontend/`），包含全部 60+ `.vue`/`.js`/`.less` 源码、静态字体/图标资源、`pfetch` 封装及模块化 `personalize.js` / `personalize.css`。
  - 支持独立 `cd frontend && npm install && npm run dev`（内置 `/api -> http://127.0.0.1:23333` 开发代理）与 `npm run build` 生产编译；CI 与 Release 流水线已全面切换为从 `frontend/` 现编产物打包进入 `SFM-*.zip`。
  - 彻底剥离原版编译产物中高达数 MB 的内联 base64 sourcemap 冗余：主入口包 `index.js` 从 `487 KB gz` 瘦身至约 `95 KB gz`（缩小 5 倍），编辑器包 `Editor.js` 从 `693 KB gz` 瘦身至约 `153 KB gz`，移动端加载更快。
  - 编译时自动从根目录 `version.json` 注入 `sfm-panel-version` 元数据，确保面板版本号始终与发行版同步。
- **修复 README 单步更新脚本命令版本落后**：
  - 同步更新 `README.md` 中的单步面板更新命令文件名（原残留 `SFM-20261223.2.sh`）至当前版本号，并在 `tests/module.test.mjs` 新增自动化校验，杜绝后续版本 `README.md` 下载链接与命令示例脱节。

## [v20261223.16] - 面板首页与设置页显示模块、面板、核心各自版本

- **新增模块 / 面板 / 核心三端实时版本展示**：
  - 后端 `/api/maho` 新增实时版本探测（`daemon/versions.go`）：自动读取已刷入模块的 `module.prop` 版本（兼容热更新 `modules_update` 与 `modules` 目录，含 `versionCode`）、面板 `index.html` 版本元数据以及实际 `singBox version` 核心版本，并按文件修改时间与大小缓存，零额外开销；手动替换核心或单独更新面板时自动刷新对应版本号。
  - 前端面板在**首页顶部状态卡片底部**以及**「设置」「模块设置」页面底部**自动展示 `模块 · 面板 · 核心` 三个版本号，无论核心处于运行或关闭状态均可直接查看，并完整适配浅色/深色与自定义透明背景主题。

## [v20261223.15] - 加速核心启动自动测速并首屏同步展示（无需点返回重进）

- **解决刚启动/重启核心立刻点进「操作核心」看不到测速结果、必须点返回重进的问题**：
  - 启动自动测速提速：去掉 500ms 人工等待、核心就绪探测周期由 350ms 缩至 100ms、多订阅并行测速且并发数由 8 提升至 64（单节点超时 3s），几十个节点一轮并行测完。
  - 首屏同步等待：若刚启动核心立刻进入「操作核心」，`/proxies` 与 `/providers/proxies` 请求会自动等待正在进行的启动测速完成（上限 4s）后再返回，**第一次点进「操作核心」即直接亮出全部彩点**，无需返回重进；测速完成后所有后续请求 0 延迟直通。

## [v20261223.14] - 修复编辑出站页「出站嵌套」与「引用出站提供者」列表为空

- **修复 Go JSON 输出 `"enabled": null` 导致前端隐藏全部出站与订阅项**：
  - 根因定位：`baseConfig.yaml` 中省略 `enabled` 字段表示默认启用；Go 的 `map[string]any` 将缺失键序列化为 `"enabled": null`，而前端 Vue 使用 JS 解构默认值 `{ enabled = true }`（仅对 `undefined` 生效，遇到 `null` 会判定为禁用），导致「修改出站」页面的「出站嵌套」与「引用出站提供者 → 部分」均显示为空。
  - 现统一通过 `pickNonNil` 过滤所有列表接口（`/api/subs/infos`、`/api/subs/list`、`/api/box/outbounds`、`/api/box/dns/servers`、`/api/proxies`）的空字段，缺失键直接省略而非输出 `null`，完整恢复「出站嵌套」与「引用出站提供者」列表显示。

## [v20261223.13] - 主题背景新增「子卡片与边框不透明度」独立滑块（默认 46%）

- **子卡片与边框不透明度独立可调**：
  - 在「主题背景」弹窗中新增第 3 个滑块 **「子卡片与边框不透明度」**（`0%–100%`，默认 `46%`，默认视觉与 `v20261222.1` 完全一致）。
  - 可独立调节外层大卡片（`卡片不透明度`）与内部列表项/设置页子卡片及边框（`子卡片与边框不透明度`），需要全透明时拉至 `0%`，需要保留清晰文字底色时可保留 `46%` 或任意数值。
  - 后端 `/api/maho/background` 接口同步支持 `tile` 字段持久化与跨端同步。

## [v20261223.12] - 核心启动/重启后自动延迟测速 & 定时健康检查

- **恢复原版「启动/重启核心后自动立即测速」体验**：
  - 核心启动或重启就绪后，`sfm-daemon` 后台自动按每个已启用订阅配置的 `healthcheck_url`（默认 `https://www.gstatic.com/generate_204`）限流并发测一遍全部节点延迟，实时写入 `sing-box` 延迟记录，打开「操作核心」即可直接看到节点彩点，并在面板日志输出可用节点数（如 `核心启动自动测速完成：38/42 个节点可用`）。
  - 同时支持各订阅配置的 `healthcheck_interval` 定时测速；关闭或重启核心时立即取消在途请求，零残留不耗电。

## [v20261223.11] - 修复「操作核心 → 出站设置」策略组顺序与「设置 → 出站」不一致

- **修复出站策略组与出站提供者排序错乱**：
  - 根因定位：Go 标准库 `encoding/json` 序列化 `map[string]any` 时会按 UTF-8 键名字典序自动排序，导致 `/api/proxies` 返回的策略组顺序（以及 `/providers/proxies` 的提供者顺序）变成字典序，与用户在「设置 → 出站」调整的顺序不一致。
  - 现改用有序 JSON 序列化器（`orderedJSONMap`），严格按 `baseConfig.yaml` 中的顺序输出策略组与提供者。

## [v20261223.10] - 对齐 v20261222.1 清晰透明背景（去除模糊 + 清除旧页面缓存 + 沉浸式状态栏）

- **彻底恢复与 `v20261222.1` 一致的清晰透明背景**：
  - 去掉 `#app > .outside` / `.auth` 及预览卡片上多余的高斯模糊（`backdrop-filter: blur(10px)`），背景不再糊成毛玻璃。
  - 列表项卡片（`.outside .list`）和外框边框/阴影随「卡片不透明度」滑块等比缩放：默认 `68%` 时与 `v20261222.1` 视觉一致，拉低到 `0%` 时彻底透明无白底。
- **修复 WebView 缓存导致更新面板样式不生效的问题**：
  - `sfm-daemon` 对 `index.html` 与 `Initialization.js` 固定下发 `Cache-Control: no-store, no-cache, must-revalidate`。
  - 配套 App 冷启动自动清理 HTTP 缓存（保留登录口令与本地背景数据），确保每次模块升级后新版界面立即生效。
- **配套 App 沉浸式全屏背景**：状态栏与底部导航栏全透明，背景图延伸铺满整块屏幕并自动避让顶部时钟和手势条。

## [v20261223.8] - 修复点击「操作核心」白屏（内置 Clash API 1.14 兼容代理层）

- **彻底修复点击「操作核心」页面白屏问题**：
  - 根因定位：面板进入「操作核心」时会请求原 PuerNya 魔改内核独有的 Clash API 接口 `/providers/proxies`（以及「DNS 规则 / 路由规则」页的 `/rules`），而官方 `SagerNet/sing-box v1.14.10` 对这些非标准路径返回 `404`；同时旧 `/api/proxies` 在部分选择器无显式 `outbounds` 时返回 `null` 导致前端读取 `.length` 异常，触发 Vue `<Suspense>` 白屏。
  - **新增内置 Clash API 1.14 兼容代理层（`daemon/clash_proxy.go`）**：`sfm-daemon` 启动核心时自动在原 Clash API 端口（默认 `127.0.0.1:9909`）承载轻量 HTTP/WebSocket 兼容代理，所有标准接口（`/proxies`、`/connections` WebSocket、`/traffic`、`/group/*/delay`、`/ui`）透明直通官方 `sing-box 1.14`，并实时补齐 `/providers/proxies`、`/providers/proxies/:name/healthcheck`（并发真测速）、`/rules` 与 `/configs` `modes` 列表。
  - **加固 `/api/proxies` 返回结构**：保证所有 `selector`/`urltest` 均返回非空数组 `outbounds` 且过滤无效标签，避免前端 `fp()` 抛空指针。

## [v20261223.7] - 修复开源配套 App 启动闪退（DecorView 未初始化空指针）

- **修复新版开源「神秘」App 在 Android 11–16 真机启动瞬间闪退**：
  - 原 `MainActivity.onCreate()` 在 `setContentView()` 之前调用了 `window.getInsetsController()`，导致部分机型 `PhoneWindow.mDecor` 尚未创建而抛出 `NullPointerException: DecorView.getWindowInsetsController() on a null object reference`。
  - 现将系统栏外观配置移至 `setContentView()` 之后，并通过 `decor.getWindowInsetsController()` + `decor.post(...)` 空值保护彻底杜绝闪退。
- **优化 APK 启动速度**：构建脚本改为未压缩存储 `classes.dex`（`zip -0`），符合 Android 10–16 ART 直接 mmap 规范。

## [v20261223.6] - 增量升级自动迁移旧版失效规则集链接 & 消除 sing-box 1.14 `download_detour` 警告

- **修复从旧版覆盖升级后 `sing-box 1.14` 报 `404 Not Found` 导致核心启动失败的问题**：
  - 增量升级会保留用户原有的 `/data/adb/sfm/src/baseConfig.yaml`（以保护订阅与自建规则），导致从 2024 原版升级的老配置里仍残留已失效的 `UptonEdward/sing-geosite`（404）、`Yuu518/sing-box-rules`（SRS v4）和过期 `CHIZI-0618` 规则集链接。
  - 现 `sfm-daemon` 启动加载 `baseConfig.yaml` 与编译 `box.json` 时，会自动检测并将全部旧版失效规则集链接无损迁移为已验证可用的 `MetaCubeX/meta-rules-dat/sing` 规则源，同时自动写回持久化，无需手动重置配置或重新添加订阅。
- **消除 `sing-box 1.14` 运行时 `legacy download_detour remote rule-set option is deprecated` 警告**：
  - 配置编译层现自动将远程 `rule_set` 的 `download_detour` 转换为 `sing-box 1.14` 标准 `http_client: { detour }` 写法，实现检查与运行双零弃用警告。
- **核心日志级别区分**：`singBox` 输出的 `WARN[...]` 与 `INFO[...]` 不再全部标红为 `err 核心报错`，分别归类为 `warn 核心警告` 与 `info 核心输出`。

## [v20261223.5] - P2-2 彻底去 Termux 化：纯 Go 静态守护进程与内置 APK 标签解析

- **彻底告别 Termux、`Node.js` 与 `aapt` 依赖**：
  - 在仓库 [daemon/](https://github.com/Wodecj/sfm/tree/main/daemon) 中使用纯 Go（`CGO_ENABLED=0`，Linux/ARM64 静态二进制）重写整个后端守护进程 `sfm-daemon`，完全替代旧版 `sfm/bundle`（Node.js）、`handle` 和 `converter`。
  - **刷入模块不再需要安装 Termux、不再需要 `pkg install nodejs aapt`**，开机自启更稳定、内存与耗电大幅降低，也不再因 Termux 升级或 `LD_LIBRARY_PATH` 报错而罢工。
  - **纯 Go 原生 APK 应用名解析器**：直接解析 APK 内的 `AndroidManifest.xml` 与 `resources.arsc`（优先提取 `zh-CN` / 中文应用名），完全替代外部 `aapt` 工具；支持 `sfm-daemon --gen-labels` 与 30 秒轻量增量刷新。
- **完整保留并增强全部后端能力**：
  - 100% 兼容现有管理面板全部 `/api/*` 接口（含核心启停、订阅管理、DNS/入站/出站/路由配置、应用黑白名单与 P1 跨端背景同步 `/api/maho/background`）及预压缩 `.gz` SPA 静态资源服务。
  - 内置官方 `sing-box v1.14.10` 标准配置编译层（自动展开 `outbound_providers`、迁移 DNS/路由 Rule Actions 与 WireGuard Endpoints，零弃用警告）以及 **AnyTLS / VLESS Reality / Hysteria2 / TUIC / WireGuard / Clash YAML / Base64** 订阅解析器。
  - 保留全部 P1 安全与低耗电改进：严格 `bindHost` 监听、严格 CORS 与 Host 校验、零子进程 `/proc/<pid>/stat` CPU 读取、零子进程 `net.Interfaces()` TProxy 网卡监听、事件驱动核心守护（含 `SIGTERM` 优雅停止核心与清理规则），以及修复后的 Android TUN 热点模式 `rt_tables` 查表。
- **无痛覆盖升级**：`customize.sh` 升级时会自动检测并平滑关闭旧版 Termux `node /data/adb/sfm/bundle` 进程，自动保留用户订阅、配置、规则与自定义背景。

## [v20261223.4] - P2-3 开源原生 WebView 配套 App（targetSdk=35 + 原生相册选择器）

- **彻底替换老旧第三方闭源 `base.apk`（原 `targetSdk=29` 一个木函壳）**：
  - 在仓库 [android-app/](https://github.com/Wodecj/sfm/tree/main/android-app) 中新增极简纯开源 Android WebView 源码，由 GitHub Actions 直接使用 Android SDK 35 编译并使用固定仓库密钥签名（APK 仅约 40 KB，较原版 654 KB 瘦身 90%+）。
  - **彻底解决 App 内无法唤起相册选背景图的问题**：Android 13–16 原生调用系统 `MediaStore.ACTION_PICK_IMAGES` Photo Picker（无需任何存储权限），Android 5–12 自动回退 `ACTION_GET_CONTENT`。
  - **统一访问地址为 `http://127.0.0.1:23333`**：与 KernelSU / APatch WebUI 和浏览器保持同源，配合 P1 后端背景 API 实现无缝跨端同步。
  - **适配 Android 15 / 16（`targetSdk=35`）**：正确处理 Edge-to-Edge 状态栏/导航栏安全区（`WindowInsets`）、深浅色系统栏自动跟随、禁用 `file://` 访问、通过 `network_security_config` 仅允许本机回环明文 HTTP、后端未启动时显示友好的中文重试页面。
- **平滑替换旧壳**：`customize.sh` 升级检测到旧版 `webapp.shenmi`（`versionCode < 100`）时会自动完成签名切换与替换，同时在 Release 附件中提供独立 `SFM-20261223.4.apk` 方便单独安装。

## [v20261223.3] - P2-1 升级官方 sing-box v1.14.10 核心与标准配置编译层

- **升级核心至官方 `SagerNet/sing-box v1.14.10`（ARM64 / Go 1.26）**：彻底摆脱 2024 年 `1.10.0-alpha.29` 魔改内核，支持新版协议（含 **AnyTLS**）、新版 SRS v1–v4 规则集以及近两年的路由/性能/安全更新。
- **新增标准 `sing-box 1.14` 配置编译层（零警告、向后兼容现有面板）**：
  - 保留管理面板对 `baseConfig.yaml` 的完整编辑兼容性，写入 `box.json` 时自动将旧魔改字段无损编译为官方 `sing-box 1.14` 标准配置：
    - **自动展开 `outbound_providers`**：直接读取 `./ProxyProviders/*.json` 节点并按 `providers` / `includes` / `excludes` / `types` / `ports` 解析进 `selector` / `urltest`，不再依赖魔改内核的 `outbound_providers` 字段；旧式 `wireguard` 出站自动迁移至 1.14 `endpoints`。
    - **DNS 全面迁移至 1.14 新格式**：自动转换为 `type: hosts / udp / https / tcp / fakeip` 类型化服务器、补齐 `domain_resolver` 与 `route.default_domain_resolver`、`rcode://` 转为 `action: predefined`、剥离已废弃的 `independent_cache` 与魔改 `fallback_rules`。
    - **路由与入站迁移至 Rule Actions**：入站去掉已废弃的 `sniff` 字段，路由自动注入 `action: sniff`、`action: hijack-dns`、`action: reject`，展开多值 `clash_mode` 数组，并移除远程 `rule_set` 不允许的 `path` 字段。
- **订阅解析器新增 `AnyTLS` 支持**：同时支持原生链接 `anytls://...` 与 Clash YAML `type: anytls` 节点；订阅更新后自动防抖热重载核心，立即生效。
- **真内核 CI 校验**：本地测试与 GitHub Actions 均使用真实 `sing-box v1.14.10 check` 验证编译产物（0 错误、0 弃用警告）。

## [v20261223.2] - 支持 Magisk / KernelSU 在线更新与自动发布说明

- **Magisk / KernelSU / APatch 在线更新支持**：在 `module.prop` 中新增 `updateJson`，并在仓库根目录提供 [update.json](https://raw.githubusercontent.com/Wodecj/sfm/main/update.json)。刷入本版后，后续有新版本时模块管理器会自动显示「更新」按钮，支持一键在线下载更新并预览更新日志。
- **GitHub Actions 自动生成详细 Release 说明**：新增 `CHANGELOG.md` 与 `scripts/extract-changelog.mjs`，每次推送版本 Tag 时自动提取对应版本更新日志、合并更新指南与 `SHA256SUMS.txt` 发布到 GitHub Releases。
- **完整包含 P0 + P1 全部改进**：内置 P0 规则源/脚本/面板修复与 P1 后端安全加固、崩溃修复、降耗电和跨端背景同步，可直接一步覆盖刷入升级。

## [v20261223.1] - P1 后端安全、稳定性与低耗电修复版

- **安全加固**：
  - 修复 `WebController` 漏传 `bindHost` 导致实际监听 `0.0.0.0` / `::` 的漏洞，现严格绑定 `config.yaml` 中的 `bindHost`（默认 `127.0.0.1`），并加固 `Host` 头解析。
  - 收紧 CORS 策略，仅放行本机回环或同源地址，阻断外部网页跨站操控面板。
  - 移除后端启动核心时硬编码的 `chmod 7777`，改为 `chmod 0755`。
  - `/api/maho` 新增 `defaultPassword` 标记；口令仍为默认 `node` 时面板顶部弹出安全提醒。
- **后端 Bug 修复**：
  - 修复 TUN 热点模式（`apMode`）下 `/data/misc/net/rt_tables` 监听路径参数写反、`_4()` 漏传网卡名与初始 `lookup -1` 问题。
  - 修复 `/dev/net/tun` 软链判断条件写反。
  - 修复删除 DNS 服务器时 `n.fallback_rules` 触发 `ReferenceError`、清空 FakeIP `inet6_range` 时 `tempObj` 未定义崩溃。
  - 修复 `OutputSingBoxConfig` 中 `ip_rules` 覆盖 `rules` 与 `fakeip` 数组过滤失效、Geo 更新 `n > 0` 未等待 `Promise.all`、TProxy 无限递归、启动无退避死循环及负数/`NaN` 路由 `:id` 越界。
  - 同步更新后端内置默认模板的 11 条规则集为 `MetaCubeX/meta-rules-dat`（SRS v2）及非免流默认模式。
- **后台降耗电与瘦身**：
  - 零子进程 `/proc/<pid>/stat`（3 秒）替代每秒 `execSync ps`；零子进程 `os.networkInterfaces()`（2 秒）替代每 500ms `execSync ip address`；子进程 `close` 事件替代 100ms 看门狗轮询；`AppLabelCache` 异步化（15 秒）并补齐路径引号。
  - 剥离无源码文本的内联 sourcemap，`sfm/bundle` 从 2249 KiB 瘦身至 1115 KiB。
- **跨端背景同步**：新增鉴权接口 `GET/PUT/DELETE /api/maho/background`（保存在 `/data/adb/sfm/src/maho-bg/`，覆盖升级自动保留），App、KernelSU/APatch WebUI 与浏览器登录后自动同步背景。

## [v20261223] - P0 工程化与基础修复版

- **规则源与默认配置修复**：`baseConfig.yaml` 全部 11 条远程规则集统一升级为 `MetaCubeX/meta-rules-dat`（SRS v2），清理 3 个未引用的 Bilibili `.srs`；默认模式改为 `规则模式-我不免流-FakeIP`，`outbound-unknown` 默认走 `本机直连`。
- **安装与启动脚本修复**：修复 `customize.sh` 无效 `goto`、未定义 `${BUSYBOX}`、无参 `kill_node`、缺失 `modulePath`，去掉暴力 `pm clear` 清除 KernelSU / APatch 管理器数据；`service.sh` 同步 R1 依赖检查、自动创建日志目录、去除 bashism；移除递归 `7777` 权限。
- **面板与自定义背景优化**：修复 `refresh()` 逻辑 Bug，IndexedDB 改存 `Blob` + `ObjectURL`（兼容旧 Base64），支持 `createImageBitmap` 与 WebP→JPEG 回退，增加卡片毛玻璃；修复 `Initialization.js` 未知 WebView UA 白屏；合并为单步面板升级脚本。
- **项目工程化**：全部源码、配置、测试与 GitHub Actions CI/Release 流水线纳入 Git 管理。

## [v20261222.1] - 全屏背景版

- 新增自定义背景默认「裁剪铺满」、双指缩放、拖动裁剪与横竖屏自适应。

## [v20261222] - 自定义背景版

- 面板新增「背景」入口，支持海洋/森林/晚霞预设与本地图片导入、遮罩与卡片不透明度调节。

## [v202408160739.1] - 修复版 R1

- 修正 `customize.sh` 启动模式与 Termux 依赖包检查，增加 `[SFM-DIAG]` 诊断提示。

## [v202408160739] - 原版

- 保存 Puer_Nya 原版 `202408160739` 模块包。
