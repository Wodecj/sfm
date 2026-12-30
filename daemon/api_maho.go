package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeText(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, msg)
}

func readJSONBody(r *http.Request, maxBytes int64, dst any) error {
	defer r.Body.Close()
	lim := io.LimitReader(r.Body, maxBytes)
	dec := json.NewDecoder(lim)
	return dec.Decode(dst)
}

func (a *App) handleLogTimestamp(w http.ResponseWriter, r *http.Request) {
	a.logMu.RLock()
	ts := a.logUpdateTs
	a.logMu.RUnlock()
	writeJSON(w, http.StatusOK, ts)
}

func (a *App) handleLogDetails(w http.ResponseWriter, r *http.Request) {
	a.logMu.RLock()
	cp := make([]LogItem, len(a.logs))
	copy(cp, a.logs)
	a.logMu.RUnlock()
	writeJSON(w, http.StatusOK, cp)
}

func (a *App) handleKernel(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.kernel.Status())
	case http.MethodPost:
		var body struct {
			Method string `json:"method"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || body.Method == "" {
			writeText(w, http.StatusInternalServerError, "请求体需要包含 method 术式 喵")
			return
		}
		var err error
		switch body.Method {
		case "start":
			err = a.kernel.Start()
		case "stop":
			err = a.kernel.Stop()
		case "restart":
			err = a.kernel.Restart()
		default:
			writeText(w, http.StatusInternalServerError, "method 不合法 喵")
			return
		}
		if err != nil {
			writeText(w, http.StatusInternalServerError, err.Error()+" 喵")
			return
		}
		writeText(w, http.StatusOK, "好了 喵")
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleMaho(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		cfg := a.cfg
		a.mu.RUnlock()
		modVer, modCode := a.detectModuleVersion()
		panelVer := a.detectPanelVersion()
		coreVer := a.detectCoreVersion()
		writeJSON(w, http.StatusOK, map[string]any{
			"platform":          a.platform,
			"apMode":            cfg.APMode,
			"startWithSingBox":  cfg.StartWithSingBox,
			"bindHost":          cfg.BindHost,
			"authorizationKey":  cfg.AuthorizationKey,
			"autoDownSub":       cfg.AutoDownSub,
			"autoDownGeo":       cfg.AutoDownGeo,
			"ipv6":              cfg.IPv6,
			"immediateProtect":  cfg.ImmediateProtect,
			"unifiedDelay":      cfg.IsUnifiedDelay(),
			"version":           Version,
			"moduleVersion":     modVer,
			"moduleVersionCode": modCode,
			"daemonVersion":     Version,
			"panelVersion":      panelVer,
			"coreVersion":       coreVer,
			"defaultPassword":   cfg.AuthorizationKey == "node",
		})
	case http.MethodPut:
		// Create sanitized sharedBaseConfig.yaml
		a.mu.RLock()
		cp := deepCloneMap(a.baseCfg)
		a.mu.RUnlock()
		if ops, ok := cp["outbound_providers"].([]any); ok {
			for _, it := range ops {
				if m, ok := it.(map[string]any); ok && asStr(m["type"]) == "remote" {
					m["subLink"] = "https://www.baidu.com"
					m["subInfo"] = map[string]any{"check": false}
				}
			}
		}
		data, err := yaml.Marshal(cp)
		if err != nil {
			writeText(w, http.StatusInternalServerError, err.Error())
			return
		}
		if err := writeFileAtomic(a.pathSharedBaseYAML(), data, 0o644); err != nil {
			writeText(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case http.MethodPatch:
		var patch map[string]any
		if err := readJSONBody(r, 1<<20, &patch); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		a.mu.Lock()
		oldCfg := a.cfg
		next := a.cfg
		for k, v := range patch {
			switch k {
			case "apMode.enabled":
				if b, ok := v.(bool); ok {
					next.APMode.Enabled = b
				} else {
					a.mu.Unlock()
					writeText(w, http.StatusInternalServerError, "apMode.enabled 类型不合法 喵")
					return
				}
			case "apMode.compatibilityMode":
				if b, ok := v.(bool); ok {
					next.APMode.CompatibilityMode = b
				} else {
					a.mu.Unlock()
					writeText(w, http.StatusInternalServerError, "apMode.compatibilityMode 类型不合法 喵")
					return
				}
			case "startWithSingBox":
				if b, ok := v.(bool); ok {
					next.StartWithSingBox = b
				}
			case "bindHost":
				if s, ok := v.(string); ok && s != "" {
					next.BindHost = s
				}
			case "authorizationKey":
				if s, ok := v.(string); ok && s != "" {
					next.AuthorizationKey = s
				}
			case "autoDownSub":
				if b, ok := v.(bool); ok {
					next.AutoDownSub = b
				}
			case "autoDownGeo.enabled":
				if b, ok := v.(bool); ok {
					next.AutoDownGeo.Enabled = b
				}
			case "ipv6":
				if b, ok := v.(bool); ok {
					next.IPv6 = b
				}
			case "immediateProtect":
				if b, ok := v.(bool); ok {
					next.ImmediateProtect = b
				}
			case "unifiedDelay":
				if b, ok := v.(bool); ok {
					next.UnifiedDelay = boolPtr(b)
				} else {
					a.mu.Unlock()
					writeText(w, http.StatusInternalServerError, "unifiedDelay 类型不合法 喵")
					return
				}
			default:
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, k+" 不存在 喵")
				return
			}
		}
		a.cfg = next
		if err := a.SaveConfigLocked(); err != nil {
			a.cfg = oldCfg
			a.mu.Unlock()
			a.handleSaveError(w, "保存模块配置失败", err)
			return
		}
		a.mu.Unlock()

		if next.AutoDownSub != oldCfg.AutoDownSub {
			if next.AutoDownSub {
				a.StartAutoSubLoop()
			} else {
				a.StopAutoSubLoop()
			}
		}

		if a.platform == "android" && a.kernel.IsRunning() {
			st := a.kernel.Status()
			wm, _ := st["workMode"].(string)
			if next.APMode.Enabled != oldCfg.APMode.Enabled {
				if next.APMode.Enabled {
					if wm == "tun" {
						go a.kernel.EnableTunAPMode(a.kernel.ActiveTunDevice(), next.APMode.CompatibilityMode, false)
					} else if wm == "tproxy" {
						go a.kernel.ReloadTProxyAP(true)
					}
				} else {
					if wm == "tun" {
						go a.kernel.DisableTunAPMode()
					} else if wm == "tproxy" {
						go a.kernel.ReloadTProxyAP(false)
					}
				}
			} else if next.APMode.CompatibilityMode != oldCfg.APMode.CompatibilityMode && next.APMode.Enabled && wm == "tun" {
				if next.APMode.CompatibilityMode {
					go a.kernel.EnableTunAPCompat(a.kernel.ActiveTunDevice())
				} else {
					go a.kernel.DisableTunAPCompat()
				}
			}
		}

		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleMahoLabels(w http.ResponseWriter, r *http.Request) {
	a.labelsMu.RLock()
	cp := make(map[string]string, len(a.labels))
	for k, v := range a.labels {
		cp[k] = v
	}
	a.labelsMu.RUnlock()
	writeJSON(w, http.StatusOK, cp)
}

func (a *App) handleMahoList(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	pl, _ := a.baseCfg["packages_list"].(map[string]any)
	cp := deepCloneMap(pl)
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, cp)
}

func (a *App) handleMahoListMode(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode string `json:"mode"`
	}
	if err := readJSONBody(r, 1<<20, &body); err != nil || (body.Mode != "white" && body.Mode != "black") {
		writeText(w, http.StatusInternalServerError, "Invalid mode")
		return
	}
	a.mu.Lock()
	pl, _ := a.baseCfg["packages_list"].(map[string]any)
	if pl == nil {
		pl = map[string]any{"mode": "black", "black": []any{}, "white": []any{}}
		a.baseCfg["packages_list"] = pl
	}
	pl["mode"] = body.Mode
	err := a.SaveBaseConfigLocked()
	a.mu.Unlock()
	if err != nil {
		a.handleSaveError(w, "保存分应用代理模式失败", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *App) handleMahoListItems(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Mode string   `json:"mode"`
		List []string `json:"list"`
	}
	if err := readJSONBody(r, 2<<20, &body); err != nil || (body.Mode != "white" && body.Mode != "black") || body.List == nil {
		writeText(w, http.StatusInternalServerError, "Invalid list")
		return
	}
	a.labelsMu.RLock()
	hasLabels := len(a.labels) > 0
	filtered := make([]any, 0, len(body.List))
	for _, pkg := range body.List {
		if !hasLabels {
			filtered = append(filtered, pkg)
		} else if _, ok := a.labels[pkg]; ok {
			filtered = append(filtered, pkg)
		}
	}
	a.labelsMu.RUnlock()

	a.mu.Lock()
	pl, _ := a.baseCfg["packages_list"].(map[string]any)
	if pl == nil {
		pl = map[string]any{"mode": "black", "black": []any{}, "white": []any{}}
		a.baseCfg["packages_list"] = pl
	}
	pl[body.Mode] = filtered
	err := a.SaveBaseConfigLocked()
	a.mu.Unlock()
	if err != nil {
		a.handleSaveError(w, "保存分应用代理列表失败", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var bgImageRe = regexp.MustCompile(`^data:(image/(?:webp|jpeg|png));base64,([A-Za-z0-9+/]+=*)$`)
var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func clampF(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func (a *App) handleBackground(w http.ResponseWriter, r *http.Request) {
	a.bgMu.Lock()
	defer a.bgMu.Unlock()

	bgDir := a.pathBgDir()
	metaFile := filepath.Join(bgDir, "meta.json")
	imgFile := filepath.Join(bgDir, "image.bin")

	switch r.Method {
	case http.MethodGet:
		raw, err := os.ReadFile(metaFile)
		if err != nil {
			writeJSON(w, http.StatusOK, map[string]any{"empty": true})
			return
		}
		var meta map[string]any
		if json.Unmarshal(raw, &meta) != nil {
			writeJSON(w, http.StatusOK, map[string]any{"empty": true})
			return
		}
		imgStr := ""
		if asBool(meta["hasImage"]) && asStr(meta["mime"]) != "" {
			if imgBytes, err := os.ReadFile(imgFile); err == nil && len(imgBytes) > 0 {
				imgStr = "data:" + asStr(meta["mime"]) + ";base64," + base64.StdEncoding.EncodeToString(imgBytes)
			}
		}
		meta["image"] = imgStr
		meta["empty"] = false
		writeJSON(w, http.StatusOK, meta)

	case http.MethodPut:
		var body map[string]any
		if err := readJSONBody(r, 16*1024*1024, &body); err != nil {
			writeText(w, http.StatusBadRequest, "Invalid payload")
			return
		}
		d := map[string]any{
			"theme":         0,
			"veil":          18.0,
			"glass":         68.0,
			"tile":          46.0,
			"fontSize":      100.0,
			"fontColor":     "",
			"layoutVersion": 2,
			"mode":          "fill",
			"x":             0.5,
			"y":             0.5,
			"z":             1.0,
			"w":             0,
			"h":             0,
			"hasImage":      false,
			"mime":          "",
			"updatedAt":     time.Now().UnixMilli(),
		}
		for _, spec := range []struct {
			k      string
			lo, hi float64
		}{
			{"veil", 0, 100}, {"glass", 0, 100}, {"tile", 0, 100}, {"fontSize", 75, 150}, {"x", 0, 1}, {"y", 0, 1}, {"z", 1, 4},
		} {
			if fv, ok := body[spec.k].(float64); ok {
				d[spec.k] = clampF(fv, spec.lo, spec.hi)
			}
		}
		if fc := strings.TrimSpace(asStr(body["fontColor"])); hexColorRe.MatchString(fc) {
			d["fontColor"] = strings.ToLower(fc)
		}
		if mode := asStr(body["mode"]); mode == "fill" || mode == "fit" || mode == "stretch" {
			d["mode"] = mode
		}
		if wv := asInt(body["w"]); wv > 0 && wv <= 8192 {
			d["w"] = wv
		}
		if hv := asInt(body["h"]); hv > 0 && hv <= 8192 {
			d["h"] = hv
		}
		if tv := asInt(body["theme"]); tv >= 0 && tv <= 4 {
			d["theme"] = tv
		}

		_ = os.MkdirAll(bgDir, 0o755)
		imgStr := asStr(body["image"])
		if imgStr != "" {
			m := bgImageRe.FindStringSubmatch(imgStr)
			if m == nil {
				writeText(w, http.StatusBadRequest, "Unsupported image format")
				return
			}
			raw, err := base64.StdEncoding.DecodeString(m[2])
			if err != nil || len(raw) == 0 || len(raw) > 10*1024*1024 {
				writeText(w, http.StatusRequestEntityTooLarge, "Image too large")
				return
			}
			if err := writeFileAtomic(imgFile, raw, 0o644); err != nil {
				writeText(w, http.StatusInternalServerError, err.Error())
				return
			}
			d["hasImage"] = true
			d["mime"] = m[1]
		} else if asBool(body["keepImage"]) {
			if prevRaw, err := os.ReadFile(metaFile); err == nil {
				var prev map[string]any
				if json.Unmarshal(prevRaw, &prev) == nil {
					if _, err := os.Stat(imgFile); err == nil {
						d["hasImage"] = asBool(prev["hasImage"])
						d["mime"] = asStr(prev["mime"])
						if asInt(d["w"]) == 0 {
							d["w"] = asInt(prev["w"])
						}
						if asInt(d["h"]) == 0 {
							d["h"] = asInt(prev["h"])
						}
					}
				}
			}
		} else {
			_ = os.Remove(imgFile)
			d["hasImage"] = false
			d["mime"] = ""
			d["w"] = 0
			d["h"] = 0
			if asInt(d["theme"]) == 4 {
				d["theme"] = 0
			}
		}

		metaBytes, _ := json.MarshalIndent(d, "", "  ")
		if err := writeFileAtomic(metaFile, metaBytes, 0o644); err != nil {
			writeText(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "updatedAt": d["updatedAt"]})

	case http.MethodDelete:
		_ = os.Remove(metaFile)
		_ = os.Remove(imgFile)
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
