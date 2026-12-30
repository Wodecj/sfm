package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Version is overridden at build time via -ldflags "-X main.Version=..."
var Version = "20261223.5"

type APModeConfig struct {
	Enabled           bool `yaml:"enabled" json:"enabled"`
	CompatibilityMode bool `yaml:"compatibilityMode" json:"compatibilityMode"`
}

type AutoDownGeoConfig struct {
	Enabled      bool  `yaml:"enabled" json:"enabled"`
	LastDownTime int64 `yaml:"lastDownTime" json:"lastDownTime"`
}

type MahoConfig struct {
	APMode           APModeConfig      `yaml:"apMode" json:"apMode"`
	StartWithSingBox bool              `yaml:"startWithSingBox" json:"startWithSingBox"`
	BindHost         string            `yaml:"bindHost" json:"bindHost"`
	AuthorizationKey string            `yaml:"authorizationKey" json:"authorizationKey"`
	AutoDownSub      bool              `yaml:"autoDownSub" json:"autoDownSub"`
	AutoDownGeo      AutoDownGeoConfig `yaml:"autoDownGeo" json:"autoDownGeo"`
	IPv6             bool              `yaml:"ipv6" json:"ipv6"`
	ImmediateProtect bool              `yaml:"immediateProtect" json:"immediateProtect"`
	UnifiedDelay     *bool             `yaml:"unifiedDelay,omitempty" json:"unifiedDelay,omitempty"`
}

func boolPtr(v bool) *bool { return &v }

// IsUnifiedDelay defaults to true when unset in legacy config.yaml files.
func (c MahoConfig) IsUnifiedDelay() bool {
	return c.UnifiedDelay == nil || *c.UnifiedDelay
}

type LogItem struct {
	Level    string   `json:"level"`
	Time     string   `json:"time"`
	Contents []string `json:"contents"`
	ID       string   `json:"id"`
}

type KernelRuntime struct {
	State      int // 0=idle, 1=starting, 2=stopping, 3=restarting
	Running    bool
	PID        int
	WorkMode     string
	ActiveDevice string
	APEnabled    bool
	APMode     string
	APCompat   bool
	APDevice   string
	APIndex    int
	CPU        string
	ClashPort  string
	ClashSec   string
	ClashTLS   bool
	ClashSNI   string
	Loops      []string
	FakeIPUsed bool
}

type App struct {
	mu       sync.RWMutex
	baseDir  string
	platform string

	cfg     MahoConfig
	baseCfg map[string]any // raw baseConfig.yaml structure preserved for panel compatibility

	logMu       sync.RWMutex
	logUpdateTs int64
	logs        []LogItem

	labelsMu   sync.RWMutex
	labels     map[string]string
	labelsTime int64

	kernelMu sync.Mutex
	kernel   *KernelController

	subCancel   chan struct{}
	reloadMu    sync.Mutex
	reloadTimer *time.Timer

	verMu    sync.Mutex
	verCache versionCache

	bgMu sync.Mutex
}

func detectPlatform() string {
	switch runtime.GOOS {
	case "windows":
		return "win"
	case "darwin":
		return "mac"
	case "linux":
		if _, err1 := os.Stat("/system/framework/framework.jar"); err1 == nil {
			if _, err2 := os.Stat("/system/framework/services.jar"); err2 == nil {
				return "android"
			}
		}
		return "linux"
	default:
		return "unknown"
	}
}

func defaultMahoConfig() MahoConfig {
	return MahoConfig{
		APMode:           APModeConfig{Enabled: false, CompatibilityMode: true},
		StartWithSingBox: true,
		BindHost:         "127.0.0.1",
		AuthorizationKey: "node",
		AutoDownSub:      true,
		AutoDownGeo:      AutoDownGeoConfig{Enabled: false, LastDownTime: 0},
		IPv6:             true,
		ImmediateProtect: false,
		UnifiedDelay:     boolPtr(true),
	}
}

func NewApp(baseDir string) *App {
	a := &App{
		baseDir:  baseDir,
		platform: detectPlatform(),
		cfg:      defaultMahoConfig(),
		baseCfg:  map[string]any{},
		logs:     make([]LogItem, 0, 128),
		labels:   make(map[string]string),
	}
	a.kernel = NewKernelController(a)
	return a
}

func (a *App) pathSrc(parts ...string) string {
	all := append([]string{a.baseDir, "src"}, parts...)
	return filepath.Join(all...)
}

func (a *App) pathConfigYAML() string     { return a.pathSrc("config.yaml") }
func (a *App) pathBaseConfigYAML() string { return a.pathSrc("baseConfig.yaml") }
func (a *App) pathSharedBaseYAML() string { return a.pathSrc("sharedBaseConfig.yaml") }
func (a *App) pathLogFile() string        { return a.pathSrc("log", "node.log") }
func (a *App) pathAppLabels() string      { return a.pathSrc("appLabels.json") }
func (a *App) pathFileProviders() string  { return a.pathSrc("FileProviders") }
func (a *App) pathProxyProviders() string { return filepath.Join(a.baseDir, "ProxyProviders") }
func (a *App) pathBoxJSON() string        { return filepath.Join(a.baseDir, "box.json") }
func (a *App) pathMahoDir() string        { return a.pathSrc("maho") }
func (a *App) pathBgDir() string          { return a.pathSrc("maho-bg") }

func (a *App) pathSingBox() string {
	name := "singBox"
	if a.platform == "win" {
		name = "singBox.exe"
	}
	return filepath.Join(a.baseDir, name)
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (a *App) addLog(level string, msgs ...string) {
	now := time.Now()
	ts := now.Format("01-02 15:04:05")
	item := LogItem{
		Level:    level,
		Time:     ts,
		Contents: msgs,
		ID:       newID(),
	}
	a.logMu.Lock()
	a.logUpdateTs = now.UnixMilli()
	a.logs = append(a.logs, item)
	if len(a.logs) > 500 {
		a.logs = a.logs[len(a.logs)-500:]
	}
	a.logMu.Unlock()

	_ = os.MkdirAll(a.pathSrc("log"), 0o755)
	f, err := os.OpenFile(a.pathLogFile(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		_, _ = fmt.Fprintf(f, "[%s] %s：%s 喵\n", ts, level, strings.Join(msgs, " "))
		_ = f.Close()
	}
}

func (a *App) logInfo(msgs ...string) { a.addLog("info", msgs...) }
func (a *App) logWarn(msgs ...string) { a.addLog("warn", msgs...) }
func (a *App) logErr(msgs ...string)  { a.addLog("err", msgs...) }

func (a *App) backupOldLog() {
	p := a.pathLogFile()
	if data, err := os.ReadFile(p); err == nil {
		_ = os.WriteFile(p+".old", data, 0o644)
		_ = os.WriteFile(p, nil, 0o644)
	}
}

func (a *App) LoadConfig() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := defaultMahoConfig()
	data, err := os.ReadFile(a.pathConfigYAML())
	if err != nil {
		a.cfg = cfg
		return err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		a.cfg = defaultMahoConfig()
		return err
	}
	if cfg.BindHost == "" {
		cfg.BindHost = "127.0.0.1"
	}
	if cfg.AuthorizationKey == "" {
		cfg.AuthorizationKey = "node"
	}
	a.cfg = cfg
	return nil
}

func (a *App) SaveConfigLocked() error {
	data, err := yaml.Marshal(&a.cfg)
	if err != nil {
		return err
	}
	return writeFileAtomic(a.pathConfigYAML(), data, 0o600)
}

func (a *App) LoadBaseConfig() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	data, err := os.ReadFile(a.pathBaseConfigYAML())
	if err != nil {
		return err
	}
	var raw any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return err
	}
	norm := normalizeYAML(raw)
	m, ok := norm.(map[string]any)
	if !ok {
		return fmt.Errorf("baseConfig.yaml root must be an object")
	}
	// Migrate legacy proxy_providers -> outbound_providers
	if pp, exists := m["proxy_providers"]; exists {
		if _, hasOP := m["outbound_providers"]; !hasOP {
			m["outbound_providers"] = pp
		}
		delete(m, "proxy_providers")
	}
	if _, ok := m["outbound_providers"].([]any); !ok {
		m["outbound_providers"] = []any{}
	}
	if _, ok := m["packages_list"].(map[string]any); !ok {
		m["packages_list"] = map[string]any{"mode": "black", "black": []any{}, "white": []any{}}
	}
	if _, ok := m["outbounds"].([]any); !ok {
		m["outbounds"] = []any{}
	}
	if _, ok := m["inbounds"].([]any); !ok {
		m["inbounds"] = []any{}
	}
	if _, ok := m["dns"].(map[string]any); !ok {
		m["dns"] = map[string]any{"servers": []any{}, "rules": []any{}}
	}
	if _, ok := m["route"].(map[string]any); !ok {
		m["route"] = map[string]any{"rules": []any{}, "rule_set": []any{}}
	}
	// Auto-migrate legacy 2024 dead rule_set URLs preserved across incremental upgrades
	migratedCount := 0
	if rm, ok := m["route"].(map[string]any); ok {
		if rsList, ok := rm["rule_set"].([]any); ok {
			for _, it := range rsList {
				if rs, ok := it.(map[string]any); ok && rs["type"] == "remote" {
					if u, ok := rs["url"].(string); ok {
						fixed := migrateLegacyRuleSetURL(u)
						if fixed != u {
							rs["url"] = fixed
							migratedCount++
						}
					}
				}
			}
		}
	}
	a.baseCfg = m
	if migratedCount > 0 {
		if err := a.SaveBaseConfigLocked(); err != nil {
			a.logWarn("保存迁移后的 baseConfig.yaml 失败：" + err.Error())
		} else {
			a.logInfo(fmt.Sprintf("已自动迁移 %d 条旧版失效规则集链接至 MetaCubeX 规则源", migratedCount))
		}
	}
	return nil
}

func (a *App) SaveBaseConfigLocked() error {
	data, err := yaml.Marshal(a.baseCfg)
	if err != nil {
		return err
	}
	return writeFileAtomic(a.pathBaseConfigYAML(), data, 0o644)
}

func writeFileAtomic(target string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(target)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".sfm-tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Chmod(perm); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		return err
	}
	cleanup = false
	return nil
}

// normalizeYAML recursively converts yaml.v3 decoded maps into JSON-compatible map[string]any.
func normalizeYAML(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[k] = normalizeYAML(val)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, val := range x {
			out[fmt.Sprint(k)] = normalizeYAML(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = normalizeYAML(val)
		}
		return out
	default:
		return v
	}
}

func deepCloneMap(m map[string]any) map[string]any {
	b, _ := json.Marshal(m)
	var out map[string]any
	_ = json.Unmarshal(b, &out)
	if out == nil {
		out = map[string]any{}
	}
	return out
}

func (a *App) scheduleReloadIfRunning() {
	a.reloadMu.Lock()
	defer a.reloadMu.Unlock()
	if a.reloadTimer != nil {
		a.reloadTimer.Stop()
	}
	a.reloadTimer = time.AfterFunc(1500*time.Millisecond, func() {
		if a.kernel.IsRunning() {
			if err := a.kernel.Restart(); err != nil {
				a.logErr("订阅更新后重启核心失败：" + err.Error())
			}
		}
	})
}
