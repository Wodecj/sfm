package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestPureGoAPKLabelReader(t *testing.T) {
	apkPath := filepath.Join("..", "dist", "base.apk")
	if _, err := os.Stat(apkPath); err != nil {
		t.Skip("dist/base.apk not present yet")
	}
	label := ReadAPKLabel(apkPath)
	if label != "神秘" {
		t.Fatalf("expected APK label '神秘', got %q", label)
	}
}

func TestSubscriptionParsersIncludingAnyTLS(t *testing.T) {
	// Native URIs
	native := strings.Join([]string{
		"anytls://mysecret@hk.example.com:443?sni=hk.example.com&alpn=h2#HK-AnyTLS",
		"vless://11111111-1111-1111-1111-111111111111@us.example.com:443?security=reality&sni=www.microsoft.com&pbk=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA&sid=abcd&flow=xtls-rprx-vision#US-Reality",
		"hy2://pw123@jp.example.com:443?sni=jp.example.com#JP-Hy2",
		"trojan://tpw@sg.example.com:443?sni=sg.example.com#SG-Trojan",
	}, "\n")
	nodes, err := ParseSubscriptionContent(native)
	if err != nil {
		t.Fatalf("native parse failed: %v", err)
	}
	if len(nodes) != 4 {
		t.Fatalf("expected 4 nodes, got %d", len(nodes))
	}
	if nodes[0]["type"] != "anytls" || nodes[0]["tag"] != "HK-AnyTLS" {
		t.Fatalf("unexpected anytls node: %+v", nodes[0])
	}

	// Clash YAML with AnyTLS + WireGuard
	clashYAML := `
proxies:
  - name: Clash-AnyTLS
    type: anytls
    server: c.example.com
    port: 443
    password: secret
    sni: c.example.com
    min-idle-session: 2
  - name: Clash-WG
    type: wireguard
    server: 1.2.3.4
    port: 51820
    ip: 10.0.0.2
    private-key: AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=
    public-key: BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=
`
	cnodes, err := ParseSubscriptionContent(clashYAML)
	if err != nil {
		t.Fatalf("clash parse failed: %v", err)
	}
	if len(cnodes) != 2 || cnodes[0]["type"] != "anytls" || cnodes[1]["type"] != "wireguard" {
		t.Fatalf("unexpected clash nodes: %+v", cnodes)
	}
}

func TestGoCompilerValidatedByRealSingBox114(t *testing.T) {
	sbBin := os.Getenv("SING_BOX_BIN")
	if sbBin == "" {
		t.Skip("SING_BOX_BIN not set")
	}

	tmpDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmpDir, "src", "log"), 0o755)
	_ = os.MkdirAll(filepath.Join(tmpDir, "ProxyProviders"), 0o755)
	_ = os.MkdirAll(filepath.Join(tmpDir, "RuleProviders"), 0o755)
	_ = os.MkdirAll(filepath.Join(tmpDir, "Dashboard"), 0o755)

	// Copy real baseConfig.yaml and JSON RuleProviders
	rawBase, err := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "baseConfig.yaml"), rawBase, 0o644)

	rpSrc := filepath.Join("..", "module", "sfm", "RuleProviders")
	if ents, err := os.ReadDir(rpSrc); err == nil {
		for _, e := range ents {
			b, _ := os.ReadFile(filepath.Join(rpSrc, e.Name()))
			_ = os.WriteFile(filepath.Join(tmpDir, "RuleProviders", e.Name()), b, 0o644)
		}
	}
	// Minimal empty local binary SRS files for HTTPDNS & Huya PCDN if base ZIP isn't unpacked
	for _, srsName := range []string{"HTTPDNS-域名.srs", "虎牙-PCDN｜MCDN-域名.srs"} {
		// Valid minimal SRS v1 (empty ruleset) or copy from repo/dist if present
		dst := filepath.Join(tmpDir, "RuleProviders", srsName)
		if _, err := os.Stat(dst); os.IsNotExist(err) {
			// Replace local binary rulesets in test with source rulesets only if srs missing
		}
	}

	app := NewApp(tmpDir)
	if err := app.LoadBaseConfig(); err != nil {
		t.Fatalf("LoadBaseConfig failed: %v", err)
	}
	// Remove local .srs entries only if absent in tmpDir
	if rm, ok := app.baseCfg["route"].(map[string]any); ok {
		if rsList, ok := rm["rule_set"].([]any); ok {
			kept := make([]any, 0, len(rsList))
			for _, it := range rsList {
				m := it.(map[string]any)
				if m["type"] == "local" && m["format"] == "binary" {
					// Convert to minimal empty source ruleset in unit sandbox
					m["format"] = "source"
					p := filepath.Join(tmpDir, asStr(m["path"])+".json")
					_ = os.WriteFile(p, []byte(`{"version":1,"rules":[{"domain":["example.invalid"]}]}`), 0o644)
					m["path"] = asStr(m["path"]) + ".json"
				}
				kept = append(kept, m)
			}
			rm["rule_set"] = kept
		}
	}

	// Add sample provider with AnyTLS & WireGuard
	_ = os.WriteFile(filepath.Join(tmpDir, "ProxyProviders", "demo.json"), []byte(`{
		"outbounds": [
			{"tag":"HK-AnyTLS","type":"anytls","server":"hk.example.com","server_port":443,"password":"secret","tls":{"enabled":true,"server_name":"hk.example.com"}},
			{"tag":"SG-WG","type":"wireguard","server":"1.2.3.4","server_port":51820,"local_address":["10.0.0.2/32"],"private_key":"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=","peer_public_key":"BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB="}
		]
	}`), 0o644)
	app.baseCfg["outbound_providers"] = []any{
		map[string]any{"enabled": true, "tag": "demo", "type": "local", "path": "./ProxyProviders/demo.json"},
	}
	for _, it := range app.baseCfg["outbounds"].([]any) {
		if ob := it.(map[string]any); ob["tag"] == "国外出口" {
			ob["providers"] = []any{"demo"}
		}
	}

	if _, err := app.kernel.GenerateBoxJSON(); err != nil {
		t.Fatalf("GenerateBoxJSON failed: %v", err)
	}
	out, err := exec.Command(sbBin, "check", "-D", tmpDir, "-c", "box.json").CombinedOutput()
	if err != nil {
		t.Fatalf("sing-box check failed: %v\n%s", err, string(out))
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("expected zero warnings from sing-box check, got: %s", string(out))
	}
}

func TestLegacy2024RuleSetAutoMigrationAndHttpClient(t *testing.T) {
	tmpDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmpDir, "src", "log"), 0o755)
	legacyYAML := `
outbounds:
  - tag: 本机直连
    type: direct
  - tag: 国外出口
    type: selector
    outbounds:
      - 本机直连
dns:
  servers:
    - tag: direct-dns
      address: 223.5.5.5
  rules: []
route:
  rule_set:
    - tag: 广告拦截
      type: remote
      format: binary
      path: ./RuleProviders/广告拦截.srs
      url: https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_site/category-ads-all.srs
      download_detour: 国外出口
    - tag: 海外公司-域名
      type: remote
      format: binary
      url: https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn.srs
      download_detour: 国外出口
    - tag: 海外公司-大陆服务-域名
      type: remote
      format: binary
      url: https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn@cn.srs
      download_detour: 国外出口
    - tag: 大陆相关-海外服务-域名
      type: remote
      format: binary
      url: https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn@!cn.srs
      download_detour: 国外出口
    - tag: 苹果-域名
      type: remote
      format: binary
      url: https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-apple.srs
      download_detour: 国外出口
    - tag: tiktok-域名
      type: remote
      format: binary
      url: https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-tiktok@!cn.srs
      download_detour: 国外出口
  rules: []
  final: 国外出口
`
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "baseConfig.yaml"), []byte(legacyYAML), 0o644)

	app := NewApp(tmpDir)
	if err := app.LoadBaseConfig(); err != nil {
		t.Fatalf("LoadBaseConfig failed: %v", err)
	}
	// Verify baseConfig.yaml itself was persisted with migrated URLs
	saved, _ := os.ReadFile(filepath.Join(tmpDir, "src", "baseConfig.yaml"))
	savedStr := string(saved)
	for _, dead := range []string{"UptonEdward", "Yuu518", "CHIZI-0618"} {
		if strings.Contains(savedStr, dead) {
			t.Fatalf("saved baseConfig.yaml still contains dead source %q", dead)
		}
	}
	if !strings.Contains(savedStr, "category-companies@cn.srs") || !strings.Contains(savedStr, "category-companies@!cn.srs") {
		t.Fatalf("expected MetaCubeX category-companies mappings in saved baseConfig.yaml")
	}

	compiled := CompileToSingBox114(app.baseCfg, tmpDir, "linux")
	rm := compiled["route"].(map[string]any)
	for _, it := range rm["rule_set"].([]any) {
		rs := it.(map[string]any)
		if _, hasOld := rs["download_detour"]; hasOld {
			t.Fatalf("remote rule_set %v must not keep deprecated download_detour", rs["tag"])
		}
		hc, ok := rs["http_client"].(map[string]any)
		if !ok || hc["detour"] != "国外出口" {
			t.Fatalf("remote rule_set %v expected http_client.detour=国外出口, got %+v", rs["tag"], rs["http_client"])
		}
	}
}

func TestHTTPAPIEndpointsSecurityAndCRUD(t *testing.T) {
	tmpDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmpDir, "src", "log"), 0o755)
	_ = os.MkdirAll(filepath.Join(tmpDir, "src", "maho"), 0o755)
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "maho", "index.html"), []byte("<html>ok</html>"), 0o644)
	rawCfg, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "config.yaml"))
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "config.yaml"), rawCfg, 0o600)
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "baseConfig.yaml"), rawBase, 0o644)

	app := NewApp(tmpDir)
	_ = app.LoadConfig()
	_ = app.LoadBaseConfig()

	srv := httptest.NewServer(app.Handler())
	defer srv.Close()

	// 1. Unauthorized rejected
	res, err := http.Get(srv.URL + "/api/maho")
	if err != nil || res.StatusCode != 401 {
		t.Fatalf("expected 401, got %v %d", err, res.StatusCode)
	}
	res.Body.Close()

	// 2. Strict CORS rejects evil origin, allows loopback
	req, _ := http.NewRequest("GET", srv.URL+"/api/maho", nil)
	req.Header.Set("authorization", "node")
	req.Header.Set("Origin", "https://evil.example")
	res, _ = http.DefaultClient.Do(req)
	if res.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("evil origin must not get ACAO")
	}
	var info map[string]any
	_ = json.NewDecoder(res.Body).Decode(&info)
	res.Body.Close()
	if info["defaultPassword"] != true {
		t.Fatalf("expected defaultPassword=true, got %+v", info)
	}

	// 3. Background & typography persistence CRUD
	tinyPng := "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
	putBody, _ := json.Marshal(map[string]any{"theme": 4, "veil": 25, "glass": 70, "tile": 30, "fontSize": 115, "fontColor": "#1D4ED8", "mode": "fill", "w": 1, "h": 1, "image": tinyPng})
	req, _ = http.NewRequest("PUT", srv.URL+"/api/maho/background", bytes.NewReader(putBody))
	req.Header.Set("authorization", "node")
	req.Header.Set("Content-Type", "application/json")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("PUT background expected 200, got %d", res.StatusCode)
	}
	res.Body.Close()

	req, _ = http.NewRequest("GET", srv.URL+"/api/maho/background", nil)
	req.Header.Set("authorization", "node")
	res, _ = http.DefaultClient.Do(req)
	var bg map[string]any
	_ = json.NewDecoder(res.Body).Decode(&bg)
	res.Body.Close()
	if bg["image"] != tinyPng || bg["empty"] != false || int(bg["tile"].(float64)) != 30 || int(bg["fontSize"].(float64)) != 115 || bg["fontColor"] != "#1d4ed8" {
		t.Fatalf("GET background mismatch: %+v", bg)
	}

	// 4. DNS delete with fallback_rules + FakeIP empty inet6_range + negative ID bounds
	req, _ = http.NewRequest("DELETE", srv.URL+"/api/box/dns/servers/0", nil)
	req.Header.Set("authorization", "node")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 200 {
		t.Fatalf("DELETE dns server expected 200, got %d", res.StatusCode)
	}
	res.Body.Close()

	req, _ = http.NewRequest("PUT", srv.URL+"/api/box/dns/fakeip", strings.NewReader(`{"enabled":true,"inet4_range":"28.0.0.0/8","inet6_range":""}`))
	req.Header.Set("authorization", "node")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 204 {
		t.Fatalf("PUT fakeip expected 204, got %d", res.StatusCode)
	}
	res.Body.Close()

	req, _ = http.NewRequest("GET", srv.URL+"/api/subs/list/-1", nil)
	req.Header.Set("authorization", "node")
	res, _ = http.DefaultClient.Do(req)
	if res.StatusCode != 500 {
		t.Fatalf("negative ID expected 500, got %d", res.StatusCode)
	}
	res.Body.Close()

	// 5. /api/proxies never returns null outbounds AND preserves baseConfig.yaml order (not alphabetical)
	app.mu.Lock()
	app.baseCfg["outbounds"] = []any{
		map[string]any{"tag": "本机直连", "type": "direct"},
		map[string]any{"tag": "国外出口", "type": "selector", "outbounds": []any{"本机直连"}},
		map[string]any{"tag": "一分QQ", "type": "selector", "outbounds": []any{"本机直连"}},
		map[string]any{"tag": "国内出口", "type": "selector", "outbounds": []any{"本机直连"}},
		map[string]any{"tag": "全局代理", "type": "selector", "outbounds": []any{"本机直连"}},
	}
	app.mu.Unlock()
	req, _ = http.NewRequest("GET", srv.URL+"/api/proxies", nil)
	req.Header.Set("authorization", "node")
	res, _ = http.DefaultClient.Do(req)
	var rawPx bytes.Buffer
	_, _ = rawPx.ReadFrom(res.Body)
	res.Body.Close()
	rawPxStr := rawPx.String()
	idx1 := strings.Index(rawPxStr, `"国外出口"`)
	idx2 := strings.Index(rawPxStr, `"一分QQ"`)
	idx3 := strings.Index(rawPxStr, `"国内出口"`)
	idx4 := strings.Index(rawPxStr, `"全局代理"`)
	if !(idx1 > 0 && idx1 < idx2 && idx2 < idx3 && idx3 < idx4) {
		t.Fatalf("/api/proxies must preserve exact outbound order, got indices %d,%d,%d,%d in %s", idx1, idx2, idx3, idx4, rawPxStr)
	}
	var px map[string]any
	_ = json.Unmarshal(rawPx.Bytes(), &px)
	obs := px["outbounds"].(map[string]any)
	for tag, v := range obs {
		m := v.(map[string]any)
		if m["type"] == "selector" || m["type"] == "urltest" {
			if _, ok := m["outbounds"].([]any); !ok {
				t.Fatalf("selector/urltest %q must have non-null outbounds array, got %T", tag, m["outbounds"])
			}
		}
	}

	// 6. /api/subs/infos must omit nil `enabled` instead of serializing `"enabled":null`
	// (otherwise JS `{ enabled = true }` destructuring evaluates to null/falsy and hides all outbounds & providers!)
	app.mu.Lock()
	app.baseCfg["outbound_providers"] = []any{
		map[string]any{"name": "一分QQ", "type": "remote", "subLink": "https://example.com/sub"},
	}
	app.mu.Unlock()
	req, _ = http.NewRequest("GET", srv.URL+"/api/subs/infos", nil)
	req.Header.Set("authorization", "node")
	res, _ = http.DefaultClient.Do(req)
	var rawInfos bytes.Buffer
	_, _ = rawInfos.ReadFrom(res.Body)
	res.Body.Close()
	if strings.Contains(rawInfos.String(), `"enabled":null`) {
		t.Fatalf("/api/subs/infos must never emit \"enabled\":null, got: %s", rawInfos.String())
	}
}

func TestClashCompatProxySynthesizesProvidersAndRules(t *testing.T) {
	tmpDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmpDir, "src", "log"), 0o755)
	_ = os.MkdirAll(filepath.Join(tmpDir, "ProxyProviders"), 0o755)
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "baseConfig.yaml"), rawBase, 0o644)
	_ = os.WriteFile(filepath.Join(tmpDir, "ProxyProviders", "demo.json"), []byte(`{
		"outbounds": [{"tag":"HK-01","type":"anytls","server":"hk.example.com","server_port":443,"password":"secret","tls":{"enabled":true,"server_name":"hk.example.com"}}]
	}`), 0o644)

	app := NewApp(tmpDir)
	_ = app.LoadBaseConfig()
	app.baseCfg["outbound_providers"] = []any{
		map[string]any{"enabled": true, "name": "demo", "type": "remote"},
	}

	compiled, provNodes := CompileToSingBox114WithMeta(app.baseCfg, tmpDir, "linux")

	// Mock official sing-box 1.14 Clash API (returns 404 for /providers/proxies and /rules!)
	mockSingBox := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/configs":
			writeJSON(w, 200, map[string]any{"mode": "规则模式-我不免流-FakeIP"})
		case "/proxies":
			writeJSON(w, 200, map[string]any{"proxies": map[string]any{
				"HK-01": map[string]any{"name": "HK-01", "type": "AnyTLS", "history": []any{map[string]any{"delay": 42}}},
			}})
		case "/proxies/HK-01/delay":
			writeJSON(w, 200, map[string]any{"delay": 55})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockSingBox.Close()

	listenAddr, err := allocFreeLoopbackAddr()
	if err != nil {
		t.Fatal(err)
	}
	upstreamAddr := strings.TrimPrefix(mockSingBox.URL, "http://")
	proxy, err := StartClashCompatProxy(listenAddr, upstreamAddr, "singBox", app, provNodes, compiled)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	doGet := func(p string) (*http.Response, map[string]any) {
		req, _ := http.NewRequest("GET", "http://"+listenAddr+p, nil)
		req.Header.Set("Authorization", "Bearer singBox")
		req.Header.Set("Origin", "http://127.0.0.1:23333")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("GET %s failed: %v", p, err)
		}
		var out map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		return resp, out
	}

	// 1. /configs gets modes array injected + CORS
	resp, cfg := doGet("/configs")
	if resp.StatusCode != 200 || resp.Header.Get("Access-Control-Allow-Origin") != "http://127.0.0.1:23333" {
		t.Fatalf("unexpected /configs response: status=%d acao=%q", resp.StatusCode, resp.Header.Get("Access-Control-Allow-Origin"))
	}
	if modes, ok := cfg["modes"].([]any); !ok || len(modes) == 0 {
		t.Fatalf("expected non-empty modes in /configs, got %+v", cfg)
	}

	// 2. /providers/proxies synthesized cleanly (no 404!)
	resp, pp := doGet("/providers/proxies")
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200 for /providers/proxies, got %d", resp.StatusCode)
	}
	provs := pp["providers"].(map[string]any)
	demo := provs["demo"].(map[string]any)
	if len(demo["proxies"].([]any)) != 1 {
		t.Fatalf("expected 1 proxy in demo provider, got %+v", demo)
	}

	// 3. /providers/proxies/demo/healthcheck tests real upstream delay
	resp, hc := doGet("/providers/proxies/demo/healthcheck")
	if resp.StatusCode != 200 || int(hc["HK-01"].(float64)) != 55 {
		t.Fatalf("unexpected healthcheck: status=%d body=%+v", resp.StatusCode, hc)
	}

	// 4. /rules returns both DNS and Route rules
	resp, rl := doGet("/rules")
	if resp.StatusCode != 200 || len(rl["rules"].([]any)) == 0 {
		t.Fatalf("expected non-empty /rules, got status=%d body=%+v", resp.StatusCode, rl)
	}
}

func TestClashCompatProxyAutoHealthcheckOnStartup(t *testing.T) {
	tmpDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(tmpDir, "src", "log"), 0o755)
	_ = os.MkdirAll(filepath.Join(tmpDir, "ProxyProviders"), 0o755)
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.WriteFile(filepath.Join(tmpDir, "src", "baseConfig.yaml"), rawBase, 0o644)
	_ = os.WriteFile(filepath.Join(tmpDir, "ProxyProviders", "demo.json"), []byte(`{
		"outbounds": [{"tag":"HK-Auto","type":"anytls","server":"hk.example.com","server_port":443,"password":"secret","tls":{"enabled":true,"server_name":"hk.example.com"}}]
	}`), 0o644)

	app := NewApp(tmpDir)
	_ = app.LoadBaseConfig()
	app.baseCfg["outbound_providers"] = []any{
		map[string]any{"enabled": true, "name": "demo", "type": "remote", "healthcheck_url": "https://www.gstatic.com/generate_204"},
	}

	compiled, provNodes := CompileToSingBox114WithMeta(app.baseCfg, tmpDir, "linux")

	var delayHits atomic.Int32
	mockSingBox := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/configs":
			writeJSON(w, 200, map[string]any{"mode": "规则模式-我不免流-FakeIP"})
		case "/proxies/HK-Auto/delay":
			time.Sleep(150 * time.Millisecond)
			delayHits.Add(1)
			writeJSON(w, 200, map[string]any{"delay": 38})
		case "/proxies":
			hist := []any{}
			if delayHits.Load() > 0 {
				hist = []any{map[string]any{"delay": 38}}
			}
			writeJSON(w, 200, map[string]any{"proxies": map[string]any{
				"HK-Auto": map[string]any{"name": "HK-Auto", "type": "AnyTLS", "history": hist},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer mockSingBox.Close()

	listenAddr, err := allocFreeLoopbackAddr()
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := StartClashCompatProxy(listenAddr, strings.TrimPrefix(mockSingBox.URL, "http://"), "singBox", app, provNodes, compiled)
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()

	proxy.StartAutoHealthcheck()

	// Calling GET /proxies immediately right after startup must wait for startup healthcheck
	// and return non-empty delay history on the very first call (no Back + Re-enter needed).
	req, _ := http.NewRequest("GET", "http://"+listenAddr+"/proxies", nil)
	req.Header.Set("Authorization", "Bearer singBox")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /proxies failed: %v", err)
	}
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	hk := out["proxies"].(map[string]any)["HK-Auto"].(map[string]any)
	if len(hk["history"].([]any)) == 0 {
		t.Fatalf("expected GET /proxies to return tested history on first call, got %+v", hk)
	}
}

func TestVersionDetectionModulePanelCore(t *testing.T) {
	if got := parseSingBoxVersionOutput("sing-box version 1.14.10\n\nEnvironment: go1.26.12\n"); got != "1.14.10" {
		t.Fatalf("parseSingBoxVersionOutput mismatch: got %q", got)
	}
	if got := parseSingBoxVersionOutput("sing-box version 1.10.0-alpha.20-PuerNya\n"); got != "1.10.0-alpha.20-PuerNya" {
		t.Fatalf("parseSingBoxVersionOutput fork mismatch: got %q", got)
	}

	root := t.TempDir()
	baseDir := filepath.Join(root, "sfm")
	_ = os.MkdirAll(filepath.Join(baseDir, "src", "maho"), 0o755)
	_ = os.MkdirAll(filepath.Join(baseDir, "src", "log"), 0o755)
	_ = os.WriteFile(filepath.Join(root, "module.prop"), []byte("id=SingBox_For_Magisk\nversion=20261223.99\nversionCode=99\n"), 0o644)

	var gzBuf bytes.Buffer
	gw := gzip.NewWriter(&gzBuf)
	_, _ = gw.Write([]byte(`<!DOCTYPE html><html><head><meta name="sfm-panel-version" content="20261223.88"></head></html>`))
	_ = gw.Close()
	_ = os.WriteFile(filepath.Join(baseDir, "src", "maho", "index.html.gz"), gzBuf.Bytes(), 0o644)

	// Fake singBox binary outputting official sing-box version line (Unix CI)
	expectCore := ""
	if runtime.GOOS != "windows" {
		sbPath := filepath.Join(baseDir, "singBox")
		_ = os.WriteFile(sbPath, []byte("#!/bin/sh\necho 'sing-box version 1.14.10'\n"), 0o755)
		expectCore = "1.14.10"
	}

	app := NewApp(baseDir)
	_ = app.LoadConfig()
	srv := httptest.NewServer(app.Handler())
	defer srv.Close()

	req, _ := http.NewRequest("GET", srv.URL+"/api/maho", nil)
	req.Header.Set("authorization", "node")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != 200 {
		t.Fatalf("GET /api/maho failed: err=%v status=%d", err, res.StatusCode)
	}
	var info map[string]any
	_ = json.NewDecoder(res.Body).Decode(&info)
	res.Body.Close()

	if info["moduleVersion"] != "20261223.99" || info["moduleVersionCode"] != "99" {
		t.Fatalf("unexpected moduleVersion: %+v", info)
	}
	if info["panelVersion"] != "20261223.88" {
		t.Fatalf("unexpected panelVersion: %+v", info)
	}
	if info["coreVersion"] != expectCore {
		t.Fatalf("unexpected coreVersion: got %v want %q", info["coreVersion"], expectCore)
	}
	if info["daemonVersion"] != Version {
		t.Fatalf("unexpected daemonVersion: %+v", info)
	}
}

func TestValidIfaceNameRejectsInjection(t *testing.T) {
	for _, good := range []string{"tun0", "tun1", "wlan0", "eth0.10", "wg-home"} {
		if !validIfaceName(good) {
			t.Fatalf("expected valid iface name %q", good)
		}
	}
	for _, bad := range []string{"", "tun0;id", "tun0 && rm", "tun0$(id)", "../eth0", "a b", "abcdefghijklmnop"} {
		if validIfaceName(bad) {
			t.Fatalf("expected invalid iface name %q to be rejected", bad)
		}
	}
}

func TestUpdateProviderSkipsDeletedOrChangedProvider(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "src", "log"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "ProxyProviders"), 0o755)
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.WriteFile(filepath.Join(dir, "src", "baseConfig.yaml"), rawBase, 0o644)

	fetched := make(chan struct{})
	proceed := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(fetched)
		<-proceed
		_, _ = w.Write([]byte("ss://YWVzLTI1Ni1nY206cGFzcw==@1.2.3.4:8388#TestNode"))
	}))
	defer srv.Close()

	app := NewApp(dir)
	_ = app.LoadBaseConfig()
	prov := map[string]any{"name": "ghost", "type": "remote", "subLink": srv.URL}
	app.baseCfg["outbound_providers"] = []any{prov}

	errCh := make(chan error, 1)
	go func() {
		errCh <- app.UpdateProvider(prov)
	}()

	<-fetched
	// Delete provider while HTTP fetch is in flight
	app.mu.Lock()
	app.baseCfg["outbound_providers"] = []any{}
	app.mu.Unlock()
	close(proceed)

	if err := <-errCh; err == nil {
		t.Fatalf("expected error when provider is deleted during fetch")
	}
	if _, err := os.Stat(filepath.Join(dir, "ProxyProviders", "ghost.json")); !os.IsNotExist(err) {
		t.Fatalf("deleted provider cache file must not be recreated")
	}
}

func TestSaveConfigFailureReturns500(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "src", "log"), 0o755)
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	basePath := filepath.Join(dir, "src", "baseConfig.yaml")
	_ = os.WriteFile(basePath, rawBase, 0o644)

	app := NewApp(dir)
	_ = app.LoadConfig()
	_ = app.LoadBaseConfig()
	// Replace baseConfig.yaml with a directory so os.Rename(tmp, basePath) fails deterministically (even as root)
	_ = os.Remove(basePath)
	_ = os.MkdirAll(basePath, 0o755)
	_ = os.WriteFile(filepath.Join(basePath, "lock"), []byte("x"), 0o644)

	srv := httptest.NewServer(app.Handler())
	defer srv.Close()

	req, _ := http.NewRequest("PUT", srv.URL+"/api/box/log", strings.NewReader(`{"level":"warn","disabled":false}`))
	req.Header.Set("authorization", "node")
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT /api/box/log failed: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 when baseConfig.yaml save fails, got %d", res.StatusCode)
	}
}

func TestOutboundRenameSyncsRefsAndRejectsDuplicateTags(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "src", "log"), 0o755)
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.WriteFile(filepath.Join(dir, "src", "baseConfig.yaml"), rawBase, 0o644)

	app := NewApp(dir)
	_ = app.LoadConfig()
	_ = app.LoadBaseConfig()
	app.baseCfg["outbounds"] = []any{
		map[string]any{"tag": "direct", "type": "direct"},
		map[string]any{"tag": "GroupA", "type": "selector", "outbounds": []any{"direct"}},
		map[string]any{"tag": "GroupB", "type": "selector", "outbounds": []any{"GroupA"}, "default": "GroupA"},
	}
	app.baseCfg["route"] = map[string]any{
		"final": "GroupA",
		"rules": []any{map[string]any{"domain": []any{"example.com"}, "outbound": "GroupA"}},
	}
	app.baseCfg["dns"] = map[string]any{
		"servers": []any{map[string]any{"tag": "d1", "address": "https://dns.google/dns-query", "detour": "GroupA"}},
		"rules":   []any{},
	}

	srv := httptest.NewServer(app.Handler())
	defer srv.Close()

	// 1. Duplicate outbound tag rejected
	req, _ := http.NewRequest("PUT", srv.URL+"/api/box/outbounds", strings.NewReader(`{"type":"add","outbound":{"tag":"GroupA","type":"selector"}}`))
	req.Header.Set("authorization", "node")
	res, err := http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 for duplicate outbound tag, got err=%v status=%d", err, res.StatusCode)
	}
	res.Body.Close()

	// 2. Duplicate DNS server tag rejected
	req, _ = http.NewRequest("PUT", srv.URL+"/api/box/dns/servers", strings.NewReader(`{"type":"add","server":{"tag":"d1","address":"1.1.1.1"}}`))
	req.Header.Set("authorization", "node")
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected 500 for duplicate DNS tag, got err=%v status=%d", err, res.StatusCode)
	}
	res.Body.Close()

	// 3. Rename GroupA -> GroupNew updates route.final, route.rules, GroupB.outbounds, GroupB.default, and dns.servers[].detour
	req, _ = http.NewRequest("PUT", srv.URL+"/api/box/outbounds", strings.NewReader(`{"type":"edit","id":0,"outbound":{"tag":"GroupNew","type":"selector","outbounds":["direct"]}}`))
	req.Header.Set("authorization", "node")
	res, err = http.DefaultClient.Do(req)
	if err != nil || res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 for outbound rename, got err=%v status=%d", err, res.StatusCode)
	}
	res.Body.Close()

	app.mu.RLock()
	rm := app.baseCfg["route"].(map[string]any)
	gb := app.baseCfg["outbounds"].([]any)[2].(map[string]any)
	d1 := app.baseCfg["dns"].(map[string]any)["servers"].([]any)[0].(map[string]any)
	r0 := rm["rules"].([]any)[0].(map[string]any)
	app.mu.RUnlock()

	if rm["final"] != "GroupNew" || r0["outbound"] != "GroupNew" || gb["default"] != "GroupNew" || gb["outbounds"].([]any)[0] != "GroupNew" || d1["detour"] != "GroupNew" {
		t.Fatalf("rename did not update all refs: final=%v r0=%v gb=%+v d1=%+v", rm["final"], r0["outbound"], gb, d1)
	}
}

func TestFakeIPClearedInet6StaysDisabled(t *testing.T) {
	dir := t.TempDir()
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "src", "baseConfig.yaml"), rawBase, 0o644)

	app := NewApp(dir)
	_ = app.LoadBaseConfig()
	dm := app.baseCfg["dns"].(map[string]any)
	fip := dm["fakeip"].(map[string]any)
	delete(fip, "inet6_range")

	compiled := CompileToSingBox114(app.baseCfg, dir, "linux")
	srvs := compiled["dns"].(map[string]any)["servers"].([]map[string]any)
	for _, s := range srvs {
		if s["type"] == "fakeip" {
			if _, hasV6 := s["inet6_range"]; hasV6 {
				t.Fatalf("cleared inet6_range must not be re-injected, got %+v", s)
			}
			return
		}
	}
	t.Fatalf("expected fakeip dns server in compiled config")
}

func TestCompileIPv6DisabledPreventsUnreachableDomesticIPv6(t *testing.T) {
	dir := t.TempDir()
	rawBase, _ := os.ReadFile(filepath.Join("..", "module", "sfm", "src", "baseConfig.yaml"))
	_ = os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "src", "baseConfig.yaml"), rawBase, 0o644)

	app := NewApp(dir)
	_ = app.LoadBaseConfig()

	// 1. IPv6 disabled -> strip TUN IPv6, omit FakeIP inet6_range, block AAAA with NOERROR, default_domain_resolver ipv4_only
	compiledV4, _ := CompileToSingBox114WithOptions(app.baseCfg, dir, "android", CompileOptions{IPv6: false})
	inbs := compiledV4["inbounds"].([]any)
	foundTun := false
	for _, it := range inbs {
		m := it.(map[string]any)
		if m["type"] == "tun" {
			foundTun = true
			addrs := m["address"].([]string)
			for _, a := range addrs {
				if strings.Contains(a, ":") {
					t.Fatalf("expected no IPv6 TUN address when IPv6=false, got %v", addrs)
				}
			}
		}
	}
	if !foundTun {
		t.Fatalf("expected tun inbound")
	}
	dnsV4 := compiledV4["dns"].(map[string]any)
	for _, s := range dnsV4["servers"].([]map[string]any) {
		if s["type"] == "fakeip" {
			if _, hasV6 := s["inet6_range"]; hasV6 {
				t.Fatalf("expected no inet6_range on fakeip when IPv6=false, got %+v", s)
			}
		}
	}
	rulesV4 := dnsV4["rules"].([]map[string]any)
	if len(rulesV4) == 0 || rulesV4[0]["action"] != "predefined" || rulesV4[0]["rcode"] != "NOERROR" {
		t.Fatalf("expected first DNS rule to return empty NOERROR for AAAA when IPv6=false, got %+v", rulesV4)
	}
	resV4 := compiledV4["route"].(map[string]any)["default_domain_resolver"].(map[string]any)
	if resV4["strategy"] != "ipv4_only" {
		t.Fatalf("expected ipv4_only default_domain_resolver when IPv6=false, got %+v", resV4)
	}

	// 2. IPv6 enabled -> keep TUN IPv6 and use prefer_ipv4 for domestic direct stability
	compiledV6, _ := CompileToSingBox114WithOptions(app.baseCfg, dir, "android", CompileOptions{IPv6: true})
	resV6 := compiledV6["route"].(map[string]any)["default_domain_resolver"].(map[string]any)
	if resV6["strategy"] != "prefer_ipv4" {
		t.Fatalf("expected prefer_ipv4 default_domain_resolver when IPv6=true, got %+v", resV6)
	}
}

func TestAndroidFallbackDNSAndIPv4Ordering(t *testing.T) {
	sorted := sortIPv4First([]string{"2400:3200::1", "223.5.5.5", "2001:4860::8888", "119.29.29.29"})
	if sorted[0] != "223.5.5.5" || sorted[1] != "119.29.29.29" {
		t.Fatalf("expected IPv4 addresses first, got %v", sorted)
	}
	ips, err := lookupHostWithFallback(context.Background(), "127.0.0.1", nil)
	if err != nil || len(ips) != 1 || ips[0] != "127.0.0.1" {
		t.Fatalf("expected IP literal passthrough, got %v err=%v", ips, err)
	}
	tr := newOutboundTransport(nil)
	if tr.TLSClientConfig == nil || tr.TLSClientConfig.RootCAs == nil {
		t.Fatalf("expected outbound transport to configure RootCAs")
	}
	if tr.DialContext == nil {
		t.Fatalf("expected outbound transport to configure custom DialContext")
	}
}

func TestUnifiedDelayDefaultAndToggleAndGlobalConcurrency(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "src"), 0o755)
	// Legacy config.yaml without unifiedDelay must default to true
	_ = os.WriteFile(filepath.Join(dir, "src", "config.yaml"), []byte("bindHost: 127.0.0.1\nauthorizationKey: secret\n"), 0o600)
	app := NewApp(dir)
	if err := app.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if !app.cfg.IsUnifiedDelay() {
		t.Fatalf("expected unifiedDelay to default to true when omitted")
	}

	srv := httptest.NewServer(app.Handler())
	defer srv.Close()

	// PATCH unifiedDelay -> false
	req, _ := http.NewRequest(http.MethodPatch, srv.URL+"/api/maho", strings.NewReader(`{"unifiedDelay":false}`))
	req.Header.Set("authorization", "secret")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("expected 204 from PATCH unifiedDelay, got %d", res.StatusCode)
	}
	if app.cfg.IsUnifiedDelay() {
		t.Fatalf("expected unifiedDelay to become false after PATCH")
	}

	// Verify global healthcheck concurrency cap is 16
	lnAddr, err := allocFreeLoopbackAddr()
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := StartClashCompatProxy(lnAddr, "127.0.0.1:9", "sec", app, map[string][]string{}, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	if cap(proxy.hcSem) != 16 {
		t.Fatalf("expected global healthcheck semaphore cap 16, got %d", cap(proxy.hcSem))
	}
}

func TestClashCompatProxyRejectsUnauthorizedProxiesImmediately(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "src", "log"), 0o755)
	app := NewApp(dir)
	mockSB := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"proxies": map[string]any{}})
	}))
	defer mockSB.Close()

	listenAddr, err := allocFreeLoopbackAddr()
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := StartClashCompatProxy(listenAddr, strings.TrimPrefix(mockSB.URL, "http://"), "topsecret", app, map[string][]string{"demo": {"n1"}}, map[string]any{})
	if err != nil {
		t.Fatal(err)
	}
	defer proxy.Close()
	// Simulate an active startup healthcheck channel
	proxy.startupMu.Lock()
	proxy.startupDone = make(chan struct{})
	proxy.startupMu.Unlock()

	start := time.Now()
	res, err := http.Get("http://" + listenAddr + "/proxies")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without secret, got %d", res.StatusCode)
	}
	if time.Since(start) > time.Second {
		t.Fatalf("unauthorized /proxies waited on startup healthcheck: %v", time.Since(start))
	}
}

func TestMalformedSubscriptionsDoNotPanic(t *testing.T) {
	for _, bad := range []string{"", "   ", "not-base64!!!", "ss://bad", "vless://", "vmess://###", "trojan://example.com"} {
		if nodes, err := ParseSubscriptionContent(bad); err == nil && len(nodes) > 0 {
			t.Fatalf("expected malformed input %q to produce no nodes, got %+v", bad, nodes)
		}
	}
}
