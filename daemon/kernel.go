package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const tproxyTable = 222

var validIfaceNameRe = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,15}$`)

func validIfaceName(dev string) bool {
	return validIfaceNameRe.MatchString(dev)
}

type KernelController struct {
	app *App

	opMu         sync.Mutex
	mu           sync.Mutex
	rt           KernelRuntime
	cmd          *exec.Cmd
	exitDone     chan struct{}
	guardTimer   *time.Timer
	clashProxy   *ClashCompatProxy
	guardActive  bool
	guardBusy    bool
	stopCPU      chan struct{}
	stopAP       chan struct{}
	stopTProxyCh chan struct{}
	tproxyV4     []string
	tproxyV6     []string
	tproxyPort   int
	tproxyMark   int
	tproxyIPv6   bool
	tproxyOn     bool
}

func NewKernelController(app *App) *KernelController {
	return &KernelController{
		app: app,
		rt: KernelRuntime{
			PID:     -1,
			APIndex: -1,
			Loops:   []string{},
		},
	}
}

func (k *KernelController) ActiveTunDevice() string {
	k.mu.Lock()
	dev := k.rt.ActiveDevice
	k.mu.Unlock()
	if dev == "" {
		return "tun1"
	}
	return dev
}

func (k *KernelController) IsRunning() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.rt.Running && k.rt.State == 0
}

func (k *KernelController) Status() map[string]any {
	k.mu.Lock()
	rt := k.rt
	k.mu.Unlock()

	switch rt.State {
	case 1:
		return map[string]any{"status": "starting"}
	case 2:
		return map[string]any{"status": "stopping"}
	case 3:
		return map[string]any{"status": "restarting"}
	default:
		if !rt.Running {
			return map[string]any{"status": "stopped"}
		}
		loops := rt.Loops
		if loops == nil {
			loops = []string{}
		}
		return map[string]any{
			"status":   "working",
			"pid":      rt.PID,
			"apMode":   rt.APEnabled,
			"workMode": rt.WorkMode,
			"port":     rt.ClashPort,
			"secret":   rt.ClashSec,
			"tls":      rt.ClashTLS,
			"sni":      rt.ClashSNI,
			"loops":    loops,
			"cpu":      rt.CPU,
		}
	}
}

type detectedInbound struct {
	Mode   string
	Device string
	Port   int
	Mark   int
}

func (k *KernelController) detectInboundMode(compiled map[string]any) detectedInbound {
	res := detectedInbound{Mode: "kernel", Device: "tun0", Port: -1, Mark: 2333}
	if routeMap, ok := compiled["route"].(map[string]any); ok {
		if m, ok := routeMap["default_mark"].(float64); ok {
			res.Mark = int(m)
		} else if m, ok := routeMap["default_mark"].(int); ok {
			res.Mark = m
		}
	}
	inbounds, _ := compiled["inbounds"].([]any)
	for _, it := range inbounds {
		inb, ok := it.(map[string]any)
		if !ok {
			continue
		}
		typ, _ := inb["type"].(string)
		if typ == "tun" {
			if ar, ok := inb["auto_route"].(bool); ok && ar {
				dev, _ := inb["interface_name"].(string)
				if dev == "" {
					dev = "tun0"
				}
				res.Mode = "tun"
				res.Device = dev
				return res
			}
		}
		if typ == "tproxy" && res.Mode != "tun" {
			if p, ok := inb["listen_port"].(float64); ok && p > 0 {
				res.Mode = "tproxy"
				res.Port = int(p)
			}
		}
	}
	return res
}

func (k *KernelController) GenerateBoxJSON() (map[string]any, error) {
	compiled, _, err := k.generateBoxJSONWithMeta("")
	return compiled, err
}

func canRouteGlobalIPv6() bool {
	// UDP dial checks the kernel routing table without sending packets on the wire.
	c, err := net.DialTimeout("udp6", "[2400:3200::1]:53", 500*time.Millisecond)
	if err != nil {
		return false
	}
	defer c.Close()
	if ua, ok := c.LocalAddr().(*net.UDPAddr); ok && ua.IP != nil {
		// Ignore private/ULA source (e.g. TUN fdfe:dcba:9876::1 when already running)
		if ua.IP.IsPrivate() || ua.IP.IsLoopback() || ua.IP.IsLinkLocalUnicast() {
			return false
		}
	}
	return true
}

func (k *KernelController) generateBoxJSONWithMeta(internalClashAddr string) (map[string]any, map[string][]string, error) {
	k.app.logInfo("开始生成核心工作配置")
	k.app.mu.RLock()
	raw := deepCloneMap(k.app.baseCfg)
	bindHost := k.app.cfg.BindHost
	ipv6Enabled := k.app.cfg.IPv6
	k.app.mu.RUnlock()

	effectiveIPv6 := ipv6Enabled
	if effectiveIPv6 && k.app.platform == "android" && !canRouteGlobalIPv6() {
		effectiveIPv6 = false
		k.app.logWarn("当前网络未检测到可用 IPv6 路由，已自动禁用 TUN IPv6 并使用仅 IPv4 解析，避免国内直连不可达")
	}

	// Sync clash_api external_controller bind host
	if exp, ok := raw["experimental"].(map[string]any); ok {
		if ca, ok := exp["clash_api"].(map[string]any); ok {
			if ec, ok := ca["external_controller"].(string); ok {
				if parts := strings.Split(ec, ":"); len(parts) == 2 && bindHost != "" {
					ca["external_controller"] = bindHost + ":" + parts[1]
				}
			}
		}
	}

	compiled, providerNodes := CompileToSingBox114WithOptions(raw, k.app.baseDir, k.app.platform, CompileOptions{IPv6: effectiveIPv6})

	// Extract clash_api info for panel
	port, secret, sni := "9909", "", ""
	tlsOn := false
	fakeipOn := false
	if dnsMap, ok := raw["dns"].(map[string]any); ok {
		if f, ok := dnsMap["fakeip"].(map[string]any); ok {
			fakeipOn, _ = f["enabled"].(bool)
		}
	}
	if exp, ok := compiled["experimental"].(map[string]any); ok {
		if ca, ok := exp["clash_api"].(map[string]any); ok {
			if ec, ok := ca["external_controller"].(string); ok {
				if idx := strings.LastIndex(ec, ":"); idx != -1 {
					port = ec[idx+1:]
				}
			}
			secret, _ = ca["secret"].(string)
			if t, ok := ca["tls"].(map[string]any); ok {
				tlsOn, _ = t["enabled"].(bool)
				sni, _ = t["server_name"].(string)
			}
			if internalClashAddr != "" && !tlsOn {
				ca["external_controller"] = internalClashAddr
			}
		}
	}

	data, err := json.MarshalIndent(compiled, "", "  ")
	if err != nil {
		return nil, nil, fmt.Errorf("模块工作配置序列化失败：%w", err)
	}
	if err := writeFileAtomic(k.app.pathBoxJSON(), data, 0o644); err != nil {
		return nil, nil, fmt.Errorf("模块工作配置写入失败：%w", err)
	}

	k.mu.Lock()
	k.rt.ClashPort = port
	k.rt.ClashSec = secret
	k.rt.ClashTLS = tlsOn
	k.rt.ClashSNI = sni
	k.rt.FakeIPUsed = fakeipOn
	k.mu.Unlock()

	k.app.logInfo("核心工作配置生成完毕")
	return compiled, providerNodes, nil
}

func (k *KernelController) swapNewSingBox() {
	sb := k.app.pathSingBox()
	sbNew := sb + ".new"
	if _, err := os.Stat(sbNew); err == nil {
		k.app.logInfo("检测到新版核心，现在换上")
		_ = os.Rename(sbNew, sb)
	}
}

func (k *KernelController) backupBoxLog(compiled map[string]any) {
	logMap, ok := compiled["log"].(map[string]any)
	if !ok {
		return
	}
	if dis, ok := logMap["disabled"].(bool); ok && dis {
		return
	}
	outPath, _ := logMap["output"].(string)
	if outPath == "" {
		return
	}
	if !filepath.IsAbs(outPath) {
		outPath = filepath.Join(k.app.baseDir, outPath)
	}
	if data, err := os.ReadFile(outPath); err == nil {
		_ = os.WriteFile(outPath+".old", data, 0o644)
		_ = os.Remove(outPath)
	}
}

func (k *KernelController) ensureDevTun() {
	if k.app.platform != "android" {
		return
	}
	_ = os.MkdirAll("/dev/net", 0o755)
	if _, err := os.Stat("/dev/net/tun"); os.IsNotExist(err) {
		if _, err2 := os.Stat("/dev/tun"); err2 == nil {
			_ = os.Symlink("/dev/tun", "/dev/net/tun")
		}
	}
}

func (k *KernelController) stopClashProxy() {
	k.mu.Lock()
	cp := k.clashProxy
	k.clashProxy = nil
	k.mu.Unlock()
	if cp != nil {
		cp.Close()
	}
}

func (k *KernelController) startInner() error {
	k.swapNewSingBox()
	k.stopClashProxy()

	// Allocate an internal loopback port for sing-box's native Clash API so sfm-daemon
	// can front it on the panel-visible Clash port with PuerNya compatibility endpoints.
	internalClashAddr, _ := allocFreeLoopbackAddr()
	compiled, providerNodes, err := k.generateBoxJSONWithMeta(internalClashAddr)
	if err != nil {
		return err
	}
	sb := k.app.pathSingBox()
	if k.app.platform != "win" {
		_ = os.Chmod(sb, 0o755)
	}
	k.ensureDevTun()

	// Validate box.json before launching
	checkBoxJSON := func() error {
		checkCmd := exec.Command(sb, "check", "-D", k.app.baseDir, "-c", "box.json")
		if out, err := checkCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("box.json 校验失败，原因是：%s (%v)", strings.TrimSpace(string(out)), err)
		}
		return nil
	}
	if err := checkBoxJSON(); err != nil {
		return err
	}
	k.backupBoxLog(compiled)

	// Start Clash API compatibility proxy on bindHost:clashPort -> internalClashAddr
	k.app.mu.RLock()
	bindHost := k.app.cfg.BindHost
	k.app.mu.RUnlock()
	if bindHost == "" {
		bindHost = "127.0.0.1"
	}
	k.mu.Lock()
	clashPort := k.rt.ClashPort
	clashSec := k.rt.ClashSec
	clashTLS := k.rt.ClashTLS
	k.mu.Unlock()
	if internalClashAddr != "" && !clashTLS && clashPort != "" {
		listenAddr := net.JoinHostPort(bindHost, clashPort)
		if cp, err := StartClashCompatProxy(listenAddr, internalClashAddr, clashSec, k.app, providerNodes, compiled); err == nil {
			k.mu.Lock()
			k.clashProxy = cp
			k.mu.Unlock()
		} else {
			k.app.logWarn("Clash API 兼容代理启动失败，回退直连核心端口：" + err.Error())
			compiled, _, err = k.generateBoxJSONWithMeta("")
			if err != nil {
				return err
			}
			if err := checkBoxJSON(); err != nil {
				return err
			}
		}
	}

	k.app.mu.RLock()
	unifiedDelay := k.app.cfg.IsUnifiedDelay()
	k.app.mu.RUnlock()

	cmd := exec.Command(sb, "run", "--disable-color", "-D", k.app.baseDir, "-c", "box.json")
	env := make([]string, 0, len(os.Environ())+1)
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "SFM_UNIFIED_DELAY=") {
			env = append(env, e)
		}
	}
	if unifiedDelay {
		env = append(env, "SFM_UNIFIED_DELAY=1")
	} else {
		env = append(env, "SFM_UNIFIED_DELAY=0")
	}
	cmd.Env = env
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		k.stopClashProxy()
		return fmt.Errorf("核心启动失败：%w", err)
	}

	mode := k.detectInboundMode(compiled)
	exitDone := make(chan struct{})
	k.mu.Lock()
	k.cmd = cmd
	k.exitDone = exitDone
	if k.guardTimer != nil {
		k.guardTimer.Stop()
		k.guardTimer = nil
	}
	k.rt.Running = true
	k.rt.PID = cmd.Process.Pid
	k.rt.WorkMode = mode.Mode
	k.rt.ActiveDevice = mode.Device
	k.rt.CPU = ""
	k.mu.Unlock()

	k.app.logInfo("核心开始工作")

	k.mu.Lock()
	activeProxy := k.clashProxy
	k.mu.Unlock()
	if activeProxy != nil {
		activeProxy.StartAutoHealthcheck()
	}

	go func() {
		sc := bufio.NewScanner(stdout)
		for sc.Scan() {
			k.app.logInfo("核心输出：" + sc.Text())
		}
	}()
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			line := sc.Text()
			switch {
			case strings.Contains(line, "WARN["):
				k.app.logWarn("核心警告：" + line)
			case strings.Contains(line, "INFO["):
				k.app.logInfo("核心输出：" + line)
			default:
				k.app.logErr("核心报错：" + line)
			}
		}
	}()

	k.startCPUMonitor(cmd.Process.Pid)

	k.app.mu.RLock()
	apCfg := k.app.cfg.APMode
	ipv6 := k.app.cfg.IPv6
	imm := k.app.cfg.ImmediateProtect
	k.app.mu.RUnlock()

	if k.app.platform == "android" {
		if mode.Mode == "tun" && apCfg.Enabled {
			go k.EnableTunAPMode(mode.Device, apCfg.CompatibilityMode, true)
		} else if mode.Mode == "tproxy" && mode.Port > 0 {
			go func() {
				if err := k.startTProxy(mode.Port, mode.Mark, ipv6, apCfg.Enabled); err != nil {
					k.app.logErr("tproxy 模式启动失败：" + err.Error())
					_ = cmd.Process.Kill()
				}
			}()
		}
	}

	if imm {
		k.mu.Lock()
		k.guardActive = true
		k.mu.Unlock()
	} else {
		k.mu.Lock()
		k.guardTimer = time.AfterFunc(2*time.Second, func() {
			k.mu.Lock()
			if k.rt.Running && k.cmd == cmd {
				k.guardActive = true
			}
			k.guardTimer = nil
			k.mu.Unlock()
		})
		k.mu.Unlock()
	}

	// Event-driven process exit & watchdog (replaces 100ms busy polling)
	go func(c *exec.Cmd, done chan struct{}) {
		_ = c.Wait()
		k.onProcessExit(c, done)
	}(cmd, exitDone)

	return nil
}

func (k *KernelController) onProcessExit(c *exec.Cmd, done chan struct{}) {
	k.stopCPUMonitor()
	k.stopClashProxy()

	k.mu.Lock()
	if k.guardTimer != nil {
		k.guardTimer.Stop()
		k.guardTimer = nil
	}
	if k.cmd != c {
		k.mu.Unlock()
		close(done)
		return
	}
	wasAP := k.rt.APEnabled && k.rt.APMode == "tun"
	wasTProxy := k.tproxyOn
	shouldGuard := k.guardActive && k.rt.State == 0
	k.rt.Running = false
	k.rt.PID = -1
	k.rt.CPU = ""
	k.cmd = nil
	k.exitDone = nil
	k.mu.Unlock()

	if wasAP {
		k.DisableTunAPMode()
	}
	if wasTProxy {
		k.stopTProxy()
	}
	k.app.logInfo("核心关闭")
	close(done)

	if shouldGuard {
		k.runWatchdog()
	}
}

func (k *KernelController) runWatchdog() {
	k.mu.Lock()
	if k.guardBusy || !k.guardActive {
		k.mu.Unlock()
		return
	}
	k.guardBusy = true
	k.mu.Unlock()

	defer func() {
		k.mu.Lock()
		k.guardBusy = false
		k.mu.Unlock()
	}()

	k.app.logWarn("检测到核心关闭，现开始尝试重启核心")
	for i := 1; i <= 3; i++ {
		k.opMu.Lock()
		k.mu.Lock()
		active := k.guardActive && !k.rt.Running && k.rt.State == 0
		if active {
			k.rt.State = 3
		}
		k.mu.Unlock()
		if !active {
			k.opMu.Unlock()
			return
		}
		k.app.logInfo(fmt.Sprintf("进行第 %d 次重启", i))
		err := k.startInner()
		k.mu.Lock()
		k.rt.State = 0
		k.mu.Unlock()
		k.opMu.Unlock()

		if err == nil {
			time.Sleep(3 * time.Second)
			if k.IsRunning() {
				k.app.logInfo("守护成功")
				return
			}
		}
		time.Sleep(2 * time.Second)
	}
	k.mu.Lock()
	k.guardActive = false
	k.mu.Unlock()
	k.app.logErr("守护失败喵，请查看日志并检查您的配置")
}

func (k *KernelController) Start() error {
	k.opMu.Lock()
	defer k.opMu.Unlock()

	k.mu.Lock()
	if k.rt.State != 0 {
		st := k.rt.State
		k.mu.Unlock()
		return fmt.Errorf("核心正在切换状态(%d)", st)
	}
	if k.rt.Running {
		k.mu.Unlock()
		return fmt.Errorf("核心正在工作 喵")
	}
	k.rt.State = 1
	k.mu.Unlock()

	err := k.startInner()

	k.mu.Lock()
	k.rt.State = 0
	k.mu.Unlock()
	return err
}

func (k *KernelController) stopInner() {
	k.mu.Lock()
	k.guardActive = false
	if k.guardTimer != nil {
		k.guardTimer.Stop()
		k.guardTimer = nil
	}
	cmd := k.cmd
	done := k.exitDone
	k.mu.Unlock()

	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		if done != nil {
			select {
			case <-done:
				return
			case <-time.After(5 * time.Second):
			}
			_ = cmd.Process.Kill()
			select {
			case <-done:
			case <-time.After(2 * time.Second):
			}
			return
		}
		_ = cmd.Process.Kill()
	}
}

func (k *KernelController) Stop() error {
	// Cancel watchdog immediately before waiting for opMu
	k.mu.Lock()
	k.guardActive = false
	if k.guardTimer != nil {
		k.guardTimer.Stop()
		k.guardTimer = nil
	}
	k.mu.Unlock()

	k.opMu.Lock()
	defer k.opMu.Unlock()

	k.mu.Lock()
	if k.rt.State != 0 {
		st := k.rt.State
		k.mu.Unlock()
		return fmt.Errorf("核心正在切换状态(%d)", st)
	}
	if !k.rt.Running {
		k.mu.Unlock()
		return fmt.Errorf("核心已关闭")
	}
	k.rt.State = 2
	k.mu.Unlock()

	k.stopInner()

	k.mu.Lock()
	k.rt.State = 0
	k.mu.Unlock()
	return nil
}

func (k *KernelController) Restart() error {
	k.mu.Lock()
	k.guardActive = false
	if k.guardTimer != nil {
		k.guardTimer.Stop()
		k.guardTimer = nil
	}
	k.mu.Unlock()

	k.opMu.Lock()
	defer k.opMu.Unlock()

	k.mu.Lock()
	if k.rt.State != 0 {
		st := k.rt.State
		k.mu.Unlock()
		return fmt.Errorf("核心正在切换状态(%d)", st)
	}
	running := k.rt.Running
	k.rt.State = 3
	k.mu.Unlock()

	if running {
		k.stopInner()
		time.Sleep(400 * time.Millisecond)
	}
	err := k.startInner()

	k.mu.Lock()
	k.rt.State = 0
	k.mu.Unlock()
	return err
}

// Zero-fork /proc/<pid>/stat CPU usage monitor (3s interval)
func (k *KernelController) startCPUMonitor(pid int) {
	if k.app.platform != "linux" && k.app.platform != "android" {
		return
	}
	k.stopCPUMonitor()
	ch := make(chan struct{})
	k.mu.Lock()
	k.stopCPU = ch
	k.mu.Unlock()

	readTicks := func() (uint64, bool) {
		raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
		if err != nil {
			return 0, false
		}
		s := string(raw)
		idx := strings.LastIndex(s, ")")
		if idx < 0 || idx+2 >= len(s) {
			return 0, false
		}
		fields := strings.Fields(s[idx+2:])
		if len(fields) < 13 {
			return 0, false
		}
		utime, _ := strconv.ParseUint(fields[11], 10, 64)
		stime, _ := strconv.ParseUint(fields[12], 10, 64)
		return utime + stime, true
	}

	go func() {
		var prevTicks uint64
		var prevTime time.Time
		hasPrev := false
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case now := <-ticker.C:
				ticks, ok := readTicks()
				if !ok {
					return
				}
				if hasPrev && now.After(prevTime) {
					dt := now.Sub(prevTime).Seconds()
					pct := (float64(ticks-prevTicks) / 100.0 / dt) * 100.0
					if pct < 0 {
						pct = 0
					}
					k.mu.Lock()
					k.rt.CPU = fmt.Sprintf("%.1f", pct)
					k.mu.Unlock()
				}
				prevTicks = ticks
				prevTime = now
				hasPrev = true
			}
		}
	}()
}

func (k *KernelController) stopCPUMonitor() {
	k.mu.Lock()
	ch := k.stopCPU
	k.stopCPU = nil
	k.mu.Unlock()
	if ch != nil {
		close(ch)
	}
}

// --- Android TUN APMode (fixed rt_tables lookup) ---

func runCmdQuiet(bin string, args ...string) {
	_ = exec.Command(bin, args...).Run()
}

func lookupRTTable(dev string) int {
	raw, err := os.ReadFile("/data/misc/net/rt_tables")
	if err != nil {
		return -1
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == dev {
			if id, err := strconv.Atoi(fields[0]); err == nil {
				return id
			}
		}
	}
	return -1
}

func applyTunAPRules(dev string, idx int, add bool) {
	if !validIfaceName(dev) {
		return
	}
	op := "-D"
	ipOp := "del"
	if add {
		op = "-I"
		ipOp = "add"
	}
	for _, cidr := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16"} {
		runCmdQuiet("iptables", "-w", "100", op, "FORWARD", "-s", cidr, "-o", dev, "-j", "ACCEPT")
		runCmdQuiet("iptables", "-w", "100", op, "PREROUTING", "-t", "nat", "!", "-i", dev, "-s", cidr, "-p", "udp", "--dport", "53", "-j", "DNAT", "--to", "1.1.1.1")
	}
	runCmdQuiet("iptables", "-w", "100", op, "FORWARD", "-i", dev, "-j", "ACCEPT")
	runCmdQuiet("ip", "rule", ipOp, "iif", "lo", "goto", "6000", "pref", "5000")
	runCmdQuiet("ip", "rule", ipOp, "iif", dev, "lookup", "main", "suppress_prefixlength", "0", "pref", "5010")
	runCmdQuiet("ip", "rule", ipOp, "iif", dev, "goto", "6000", "pref", "5020")
	if idx > 0 {
		idxStr := strconv.Itoa(idx)
		runCmdQuiet("ip", "rule", ipOp, "from", "10.0.0.0/8", "lookup", idxStr, "pref", "5030")
		runCmdQuiet("ip", "rule", ipOp, "from", "172.16.0.0/12", "lookup", idxStr, "pref", "5040")
		runCmdQuiet("ip", "rule", ipOp, "from", "192.168.0.0/16", "lookup", idxStr, "pref", "5050")
	}
	runCmdQuiet("ip", "rule", ipOp, "nop", "pref", "6000")
	runCmdQuiet("ip6tables", "-w", "100", op, "FORWARD", "-j", "REJECT", "--reject-with", "icmp6-no-route")
}

func (k *KernelController) EnableTunAPCompat(dev string) {
	if !validIfaceName(dev) {
		k.app.logWarn("跳过兼容模式规则：网卡名不合法")
		return
	}
	runCmdQuiet("ip", "rule", "add", "from", "all", "iif", dev, "lookup", "main", "suppress_prefixlength", "0", "pref", "8000")
	runCmdQuiet("ip", "rule", "add", "lookup", "main", "pref", "7000")
	k.mu.Lock()
	k.rt.APCompat = true
	k.mu.Unlock()
	k.app.logInfo("兼容模式已开启")
}

func (k *KernelController) DisableTunAPCompat() {
	runCmdQuiet("ip", "rule", "del", "pref", "8000")
	runCmdQuiet("ip", "rule", "del", "pref", "7000")
	k.mu.Lock()
	k.rt.APCompat = false
	k.mu.Unlock()
	k.app.logInfo("兼容模式已关闭")
}

func (k *KernelController) EnableTunAPMode(dev string, compat bool, delay bool) {
	if delay {
		time.Sleep(2 * time.Second)
	}
	if !validIfaceName(dev) {
		k.app.logErr("APMode 启动失败：网卡名不合法：" + dev)
		return
	}
	idx := lookupRTTable(dev)
	ch := make(chan struct{})
	k.mu.Lock()
	if k.stopAP != nil {
		close(k.stopAP)
	}
	k.stopAP = ch
	k.rt.APEnabled = true
	k.rt.APMode = "tun"
	k.rt.APDevice = dev
	k.rt.APIndex = idx
	k.mu.Unlock()

	if compat {
		k.EnableTunAPCompat(dev)
	}
	if idx > 0 {
		applyTunAPRules(dev, idx, true)
	}
	k.app.logInfo("APMode 已开启")

	// Lightweight polling of /data/misc/net/rt_tables mtime (3s)
	go func() {
		var lastMtime time.Time
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case <-ticker.C:
				fi, err := os.Stat("/data/misc/net/rt_tables")
				if err != nil {
					continue
				}
				if fi.ModTime().Equal(lastMtime) {
					continue
				}
				lastMtime = fi.ModTime()
				newIdx := lookupRTTable(dev)
				k.mu.Lock()
				oldIdx := k.rt.APIndex
				k.mu.Unlock()
				if newIdx > 0 && newIdx != oldIdx {
					if oldIdx > 0 {
						applyTunAPRules(dev, oldIdx, false)
					}
					k.mu.Lock()
					k.rt.APIndex = newIdx
					k.mu.Unlock()
					applyTunAPRules(dev, newIdx, true)
				}
			}
		}
	}()
}

func (k *KernelController) DisableTunAPMode() {
	k.mu.Lock()
	ch := k.stopAP
	k.stopAP = nil
	dev := k.rt.APDevice
	idx := k.rt.APIndex
	compat := k.rt.APCompat
	k.rt.APEnabled = false
	k.rt.APMode = ""
	k.rt.APDevice = ""
	k.rt.APIndex = -1
	k.mu.Unlock()

	if ch != nil {
		close(ch)
	}
	if dev != "" {
		applyTunAPRules(dev, idx, false)
	}
	if compat {
		k.DisableTunAPCompat()
	}
	k.app.logInfo("APMode 已关闭")
}

// --- Zero-fork TProxy using net.Interfaces() ---

func collectNonLoopbackCIDRs() ([]string, []string) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, nil
	}
	v4Seen, v6Seen := map[string]bool{}, map[string]bool{}
	var v4, v6 []string
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok || ipNet.IP.IsLoopback() {
				continue
			}
			cidr := ipNet.String()
			if ip4 := ipNet.IP.To4(); ip4 != nil {
				if !v4Seen[cidr] {
					v4Seen[cidr] = true
					v4 = append(v4, cidr)
				}
			} else if !ipNet.IP.IsLinkLocalUnicast() {
				if !v6Seen[cidr] {
					v6Seen[cidr] = true
					v6 = append(v6, cidr)
				}
			}
		}
	}
	return v4, v6
}

func (k *KernelController) applyTProxyRules(ver int, bypass []string, port, mark int, apMode bool) {
	ipt := "iptables"
	ipArgs := []string{}
	if ver == 6 {
		ipt = "ip6tables"
		ipArgs = []string{"-6"}
	}
	tblStr := strconv.Itoa(tproxyTable)
	portStr := strconv.Itoa(port)
	markStr := strconv.Itoa(mark)

	runCmdQuiet("ip", append(append([]string{}, ipArgs...), "rule", "add", "fwmark", tblStr, "table", tblStr, "pref", tblStr)...)
	runCmdQuiet("ip", append(append([]string{}, ipArgs...), "route", "add", "local", "default", "dev", "lo", "table", tblStr)...)
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-N", "BOX_EXTERNAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-F", "BOX_EXTERNAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-m", "mark", "--mark", markStr, "-j", "RETURN")
	for _, c := range bypass {
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-d", c, "-p", "udp", "!", "--dport", "53", "-j", "RETURN")
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-d", c, "!", "-p", "udp", "-j", "RETURN")
	}
	if apMode {
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "tcp", "-j", "TPROXY", "--on-port", portStr, "--tproxy-mark", tblStr)
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "udp", "-j", "TPROXY", "--on-port", portStr, "--tproxy-mark", tblStr)
	} else {
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "tcp", "-i", "lo", "-j", "TPROXY", "--on-port", portStr, "--tproxy-mark", tblStr)
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_EXTERNAL", "-p", "udp", "-i", "lo", "-j", "TPROXY", "--on-port", portStr, "--tproxy-mark", tblStr)
	}
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-I", "PREROUTING", "-j", "BOX_EXTERNAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-N", "BOX_LOCAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-F", "BOX_LOCAL")
	for _, c := range bypass {
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_LOCAL", "-d", c, "-p", "udp", "!", "--dport", "53", "-j", "RETURN")
		runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_LOCAL", "-d", c, "!", "-p", "udp", "-j", "RETURN")
	}
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-I", "BOX_LOCAL", "-m", "mark", "--mark", markStr, "-j", "RETURN")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_LOCAL", "-p", "tcp", "-j", "MARK", "--set-mark", tblStr)
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "BOX_LOCAL", "-p", "udp", "-j", "MARK", "--set-mark", tblStr)
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-I", "OUTPUT", "-j", "BOX_LOCAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-N", "DIVERT")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-F", "DIVERT")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "DIVERT", "-j", "MARK", "--set-mark", tblStr)
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-A", "DIVERT", "-j", "ACCEPT")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-I", "PREROUTING", "-p", "tcp", "-m", "socket", "-j", "DIVERT")
}

func (k *KernelController) cleanTProxyRules(ver int) {
	ipt := "iptables"
	ipArgs := []string{}
	if ver == 6 {
		ipt = "ip6tables"
		ipArgs = []string{"-6"}
	}
	tblStr := strconv.Itoa(tproxyTable)
	runCmdQuiet("ip", append(append([]string{}, ipArgs...), "rule", "del", "fwmark", tblStr, "table", tblStr)...)
	runCmdQuiet("ip", append(append([]string{}, ipArgs...), "route", "flush", "table", tblStr)...)
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-D", "PREROUTING", "-j", "BOX_EXTERNAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-D", "PREROUTING", "-p", "tcp", "-m", "socket", "-j", "DIVERT")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-D", "OUTPUT", "-j", "BOX_LOCAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-F", "BOX_EXTERNAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-X", "BOX_EXTERNAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-F", "BOX_LOCAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-X", "BOX_LOCAL")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-F", "DIVERT")
	runCmdQuiet(ipt, "-w", "100", "-t", "mangle", "-X", "DIVERT")
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	m := make(map[string]bool, len(a))
	for _, s := range a {
		m[s] = true
	}
	for _, s := range b {
		if !m[s] {
			return false
		}
	}
	return true
}

func (k *KernelController) startTProxy(port, mark int, ipv6, apMode bool) error {
	k.cleanTProxyRules(4)
	k.cleanTProxyRules(6)
	v4, v6 := collectNonLoopbackCIDRs()

	baseV4 := append([]string{"0.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "192.168.0.0/16"}, v4...)
	baseV6 := append([]string{"::/128", "::1/128", "fe80::/10"}, v6...)
	k.applyTProxyRules(4, baseV4, port, mark, apMode)
	if ipv6 {
		k.applyTProxyRules(6, baseV6, port, mark, apMode)
	}

	ch := make(chan struct{})
	k.mu.Lock()
	if k.stopTProxyCh != nil {
		close(k.stopTProxyCh)
	}
	k.stopTProxyCh = ch
	k.tproxyOn = true
	k.tproxyPort = port
	k.tproxyMark = mark
	k.tproxyIPv6 = ipv6
	k.tproxyV4 = v4
	k.tproxyV6 = v6
	if apMode {
		k.rt.APEnabled = true
		k.rt.APMode = "tproxy"
	}
	k.mu.Unlock()

	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case <-ticker.C:
				nv4, nv6 := collectNonLoopbackCIDRs()
				k.mu.Lock()
				changed := !sameStringSet(k.tproxyV4, nv4) || (k.tproxyIPv6 && !sameStringSet(k.tproxyV6, nv6))
				k.mu.Unlock()
				if changed {
					k.app.mu.RLock()
					apNow := k.app.cfg.APMode.Enabled
					k.app.mu.RUnlock()
					k.cleanTProxyRules(4)
					if ipv6 {
						k.cleanTProxyRules(6)
					}
					bv4 := append([]string{"0.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8", "192.168.0.0/16"}, nv4...)
					bv6 := append([]string{"::/128", "::1/128", "fe80::/10"}, nv6...)
					k.applyTProxyRules(4, bv4, port, mark, apNow)
					if ipv6 {
						k.applyTProxyRules(6, bv6, port, mark, apNow)
					}
					k.mu.Lock()
					k.tproxyV4 = nv4
					k.tproxyV6 = nv6
					k.mu.Unlock()
				}
			}
		}
	}()
	return nil
}

func (k *KernelController) stopTProxy() {
	k.mu.Lock()
	ch := k.stopTProxyCh
	k.stopTProxyCh = nil
	k.tproxyOn = false
	if k.rt.APMode == "tproxy" {
		k.rt.APEnabled = false
		k.rt.APMode = ""
	}
	k.mu.Unlock()
	if ch != nil {
		close(ch)
	}
	k.cleanTProxyRules(4)
	k.cleanTProxyRules(6)
}

func (k *KernelController) ReloadTProxyAP(apMode bool) {
	k.opMu.Lock()
	defer k.opMu.Unlock()

	k.mu.Lock()
	on := k.tproxyOn
	port := k.tproxyPort
	mark := k.tproxyMark
	ipv6 := k.tproxyIPv6
	k.mu.Unlock()
	if !on {
		return
	}
	k.stopTProxy()
	_ = k.startTProxy(port, mark, ipv6, apMode)
}
