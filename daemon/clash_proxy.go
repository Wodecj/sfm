package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ClashCompatProxy bridges official SagerNet/sing-box 1.14's Clash API with
// the PuerNya-specific endpoints expected by SFM's panel UI (/providers/proxies,
// /providers/proxies/:name/healthcheck, /rules, and /configs modes list), while
// transparently reverse-proxying all standard HTTP and WebSocket traffic.
type ClashCompatProxy struct {
	app           *App
	ln            net.Listener
	srv           *http.Server
	upstreamURL   *url.URL
	proxy         *httputil.ReverseProxy
	httpClient    *http.Client
	secret        string
	providerNodes map[string][]string
	compiled      map[string]any
	ctx           context.Context
	cancel        context.CancelFunc
	closeOnce     sync.Once
	startupMu     sync.Mutex
	startupDone   chan struct{}
	hcSem         chan struct{}
}

func allocFreeLoopbackAddr() (string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr, nil
}

func StartClashCompatProxy(
	listenAddr string,
	upstreamAddr string,
	secret string,
	app *App,
	providerNodes map[string][]string,
	compiled map[string]any,
) (*ClashCompatProxy, error) {
	u, err := url.Parse("http://" + upstreamAddr)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", listenAddr)
	if err != nil {
		return nil, err
	}
	rp := httputil.NewSingleHostReverseProxy(u)
	rp.ModifyResponse = func(resp *http.Response) error {
		// Prevent duplicate ACAO headers when proxy wrapper sets CORS
		resp.Header.Del("Access-Control-Allow-Origin")
		resp.Header.Del("Access-Control-Allow-Methods")
		resp.Header.Del("Access-Control-Allow-Headers")
		return nil
	}
	rp.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
		writeText(w, http.StatusBadGateway, "sing-box Clash API 暂未就绪: "+e.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	p := &ClashCompatProxy{
		app:           app,
		ln:            ln,
		upstreamURL:   u,
		proxy:         rp,
		httpClient:    &http.Client{Timeout: 8 * time.Second},
		secret:        secret,
		providerNodes: providerNodes,
		compiled:      compiled,
		ctx:           ctx,
		cancel:        cancel,
		hcSem:         make(chan struct{}, 16),
	}
	p.srv = &http.Server{
		Handler:           http.HandlerFunc(p.serveHTTP),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = p.srv.Serve(ln)
	}()
	return p, nil
}

func (p *ClashCompatProxy) markStartupDone() {
	if p == nil {
		return
	}
	p.startupMu.Lock()
	if p.startupDone != nil {
		close(p.startupDone)
		p.startupDone = nil
	}
	p.startupMu.Unlock()
}

func (p *ClashCompatProxy) waitStartupHealthcheck(ctx context.Context) bool {
	if p == nil {
		return true
	}
	p.startupMu.Lock()
	ch := p.startupDone
	p.startupMu.Unlock()
	if ch == nil {
		return true
	}
	select {
	case <-ch:
		return true
	case <-ctx.Done():
		return false
	case <-time.After(4000 * time.Millisecond):
		return true
	}
}

func (p *ClashCompatProxy) Close() {
	if p == nil {
		return
	}
	p.closeOnce.Do(func() {
		p.markStartupDone()
		if p.cancel != nil {
			p.cancel()
		}
		if p.srv != nil {
			_ = p.srv.Close()
		}
		if p.ln != nil {
			_ = p.ln.Close()
		}
	})
}

func (p *ClashCompatProxy) checkSecret(r *http.Request) bool {
	if p.secret == "" {
		return true
	}
	want := []byte(p.secret)
	auth := r.Header.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		if subtle.ConstantTimeCompare([]byte(auth[7:]), want) == 1 {
			return true
		}
	} else if subtle.ConstantTimeCompare([]byte(auth), want) == 1 {
		return true
	}
	if subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("token")), want) == 1 {
		return true
	}
	return false
}

func (p *ClashCompatProxy) setCORS(w http.ResponseWriter, r *http.Request) {
	origin := p.app.allowedCORSOrigin(r)
	if origin == "" {
		if o := r.Header.Get("Origin"); o != "" {
			if u, err := url.Parse(o); err == nil {
				h := strings.Trim(u.Hostname(), "[]")
				if h == "127.0.0.1" || h == "localhost" || h == "::1" {
					origin = o
				}
			}
		}
	}
	if origin != "" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
		w.Header().Set("Access-Control-Allow-Methods", "GET,HEAD,PUT,POST,PATCH,DELETE,OPTIONS")
		if reqHdrs := r.Header.Get("Access-Control-Request-Headers"); reqHdrs != "" {
			w.Header().Set("Access-Control-Allow-Headers", reqHdrs)
		} else {
			w.Header().Set("Access-Control-Allow-Headers", "Authorization,Content-Type")
		}
	}
}

func (p *ClashCompatProxy) serveHTTP(w http.ResponseWriter, r *http.Request) {
	// For WebSocket upgrades (e.g. /connections, /traffic), hand straight to ReverseProxy
	if strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		p.proxy.ServeHTTP(w, r)
		return
	}

	p.setCORS(w, r)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	path := r.URL.Path
	switch {
	case path == "/proxies" && r.Method == http.MethodGet:
		if !p.checkSecret(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		// If startup auto-healthcheck is still in progress right after start/restart,
		// wait briefly (up to 4s) so the very first open of「操作核心」already shows live latency dots!
		if !p.waitStartupHealthcheck(r.Context()) {
			return
		}
		p.proxy.ServeHTTP(w, r)
		return
	case path == "/configs" && r.Method == http.MethodGet:
		if !p.checkSecret(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		p.handleConfigsGet(w, r)
		return
	case path == "/providers/proxies" && r.Method == http.MethodGet:
		if !p.checkSecret(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		if !p.waitStartupHealthcheck(r.Context()) {
			return
		}
		p.handleProvidersProxies(w, r)
		return
	case strings.HasPrefix(path, "/providers/proxies/") && strings.HasSuffix(path, "/healthcheck") && r.Method == http.MethodGet:
		if !p.checkSecret(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		rawName := strings.TrimSuffix(strings.TrimPrefix(path, "/providers/proxies/"), "/healthcheck")
		if dec, err := url.PathUnescape(rawName); err == nil {
			rawName = dec
		}
		p.handleProviderHealthcheck(w, r, rawName)
		return
	case path == "/rules" && r.Method == http.MethodGet:
		if !p.checkSecret(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		p.handleRulesGet(w, r)
		return
	case strings.HasPrefix(path, "/rules/") && r.Method == http.MethodPut:
		if !p.checkSecret(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	p.proxy.ServeHTTP(w, r)
}

func (p *ClashCompatProxy) fetchUpstreamJSONCtx(ctx context.Context, pathWithQuery string) (map[string]any, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.upstreamURL.String()+pathWithQuery, nil)
	if err != nil {
		return nil, 0, err
	}
	if p.secret != "" {
		req.Header.Set("Authorization", "Bearer "+p.secret)
	}
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, resp.StatusCode, err
	}
	return out, resp.StatusCode, nil
}

func (p *ClashCompatProxy) fetchUpstreamJSON(pathWithQuery string) (map[string]any, int, error) {
	return p.fetchUpstreamJSONCtx(p.ctx, pathWithQuery)
}

func (p *ClashCompatProxy) collectClashModes() []string {
	p.app.mu.RLock()
	defer p.app.mu.RUnlock()
	defMode := "Rule"
	if exp, ok := p.app.baseCfg["experimental"].(map[string]any); ok {
		if ca, ok := exp["clash_api"].(map[string]any); ok {
			if dm := asStr(ca["default_mode"]); dm != "" {
				defMode = dm
			}
		}
	}
	seen := map[string]bool{defMode: true}
	modes := []string{defMode}
	addFromRules := func(rules []any) {
		for _, it := range rules {
			m, ok := it.(map[string]any)
			if !ok {
				continue
			}
			switch cm := m["clash_mode"].(type) {
			case string:
				if cm != "" && !seen[cm] {
					seen[cm] = true
					modes = append(modes, cm)
				}
			case []any:
				for _, x := range cm {
					s := asStr(x)
					if s != "" && !seen[s] {
						seen[s] = true
						modes = append(modes, s)
					}
				}
			}
		}
	}
	if dm, ok := p.app.baseCfg["dns"].(map[string]any); ok {
		if rules, ok := dm["rules"].([]any); ok {
			addFromRules(rules)
		}
	}
	if rm, ok := p.app.baseCfg["route"].(map[string]any); ok {
		if rules, ok := rm["rules"].([]any); ok {
			addFromRules(rules)
		}
	}
	return modes
}

func (p *ClashCompatProxy) handleConfigsGet(w http.ResponseWriter, r *http.Request) {
	data, status, err := p.fetchUpstreamJSONCtx(r.Context(), "/configs")
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"message": err.Error()})
		return
	}
	if status != http.StatusOK || data == nil {
		writeJSON(w, status, data)
		return
	}
	// Ensure `modes` is populated for SFM's panel (sing-box may expose `mode-list` or omit `modes`)
	if _, hasModes := data["modes"]; !hasModes {
		if ml, ok := data["mode-list"].([]any); ok && len(ml) > 0 {
			data["modes"] = ml
		} else {
			data["modes"] = p.collectClashModes()
		}
	}
	writeJSON(w, http.StatusOK, data)
}

func (p *ClashCompatProxy) handleProvidersProxies(w http.ResponseWriter, r *http.Request) {
	liveProxies := map[string]any{}
	if up, status, err := p.fetchUpstreamJSONCtx(r.Context(), "/proxies"); err == nil && status == http.StatusOK {
		if pm, ok := up["proxies"].(map[string]any); ok {
			liveProxies = pm
		}
	}

	p.app.mu.RLock()
	rawProvs := p.app.getProvidersSliceReadOnly()
	provMeta := make([]struct {
		name string
		typ  string
	}, 0, len(rawProvs))
	for _, it := range rawProvs {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := m["enabled"].(bool); ok && !en {
			continue
		}
		name := asStr(m["name"])
		if name == "" {
			name = asStr(m["tag"])
		}
		if name != "" {
			provMeta = append(provMeta, struct {
				name string
				typ  string
			}{name: name, typ: asStr(m["type"])})
		}
	}
	p.app.mu.RUnlock()

	providersOut := make(orderedJSONMap, 0, len(provMeta))
	for _, pm := range provMeta {
		tags := p.providerNodes[pm.name]
		proxies := make([]map[string]any, 0, len(tags))
		for _, tag := range tags {
			if live, ok := liveProxies[tag].(map[string]any); ok {
				proxies = append(proxies, live)
			} else {
				proxies = append(proxies, map[string]any{
					"name":    tag,
					"type":    "Unknown",
					"history": []any{},
				})
			}
		}
		vt := "HTTP"
		if pm.typ == "local" {
			vt = "File"
		}
		providersOut = append(providersOut, orderedEntry{
			Key: pm.name,
			Val: map[string]any{
				"name":        pm.name,
				"type":        "Proxy",
				"vehicleType": vt,
				"proxies":     proxies,
			},
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"providers": providersOut})
}

func (p *ClashCompatProxy) runTagsDelayTest(ctx context.Context, tags []string, testURL, timeout string) map[string]int {
	if testURL == "" {
		testURL = "https://www.gstatic.com/generate_204"
	}
	if timeout == "" {
		timeout = "5000"
	}
	results := map[string]int{}
	if len(tags) == 0 {
		return results
	}
	var mu sync.Mutex
	var wg sync.WaitGroup
	// Share a single global semaphore (16) across all providers so concurrent
	// mobile TLS handshakes do not queue up and inflate measured latency.
	sem := p.hcSem
	if sem == nil {
		sem = make(chan struct{}, 16)
	}

	for _, tag := range tags {
		if ctx.Err() != nil {
			break
		}
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			defer func() { <-sem }()
			if ctx.Err() != nil {
				return
			}
			q := fmt.Sprintf("/proxies/%s/delay?timeout=%s&url=%s", url.PathEscape(t), url.QueryEscape(timeout), url.QueryEscape(testURL))
			if res, status, err := p.fetchUpstreamJSONCtx(ctx, q); err == nil && status == http.StatusOK {
				delay := asInt(res["delay"])
				if delay > 0 {
					mu.Lock()
					results[t] = delay
					mu.Unlock()
				}
			}
		}(tag)
	}
	wg.Wait()
	return results
}

func (p *ClashCompatProxy) handleProviderHealthcheck(w http.ResponseWriter, r *http.Request, name string) {
	tags := p.providerNodes[name]
	results := p.runTagsDelayTest(r.Context(), tags, r.URL.Query().Get("url"), r.URL.Query().Get("timeout"))
	writeJSON(w, http.StatusOK, results)
}

type providerHCConfig struct {
	name     string
	url      string
	interval time.Duration
	nextDue  time.Time
}

// StartAutoHealthcheck waits for sing-box's Clash API to become ready after startup/restart,
// immediately runs a bounded-concurrency delay test for all enabled providers (matching
// PuerNya's built-in startup healthcheck), and honors any configured healthcheck_interval.
func (p *ClashCompatProxy) StartAutoHealthcheck() {
	if p == nil {
		return
	}
	p.startupMu.Lock()
	if p.startupDone == nil {
		p.startupDone = make(chan struct{})
	}
	p.startupMu.Unlock()
	go func() {
		defer p.markStartupDone()
		// Wait up to 15s for sing-box internal Clash API to answer
		ready := false
		deadline := time.Now().Add(15 * time.Second)
		for time.Now().Before(deadline) {
			if p.ctx.Err() != nil {
				return
			}
			if _, status, err := p.fetchUpstreamJSONCtx(p.ctx, "/configs"); err == nil && status == http.StatusOK {
				ready = true
				break
			}
			select {
			case <-p.ctx.Done():
				return
			case <-time.After(100 * time.Millisecond):
			}
		}
		if !ready || p.ctx.Err() != nil {
			return
		}

		// Snapshot enabled providers & their healthcheck settings
		p.app.mu.RLock()
		rawProvs := p.app.getProvidersSliceReadOnly()
		configs := make([]providerHCConfig, 0, len(rawProvs))
		for _, it := range rawProvs {
			m, ok := it.(map[string]any)
			if !ok {
				continue
			}
			if en, ok := m["enabled"].(bool); ok && !en {
				continue
			}
			name := asStr(m["name"])
			if name == "" {
				name = asStr(m["tag"])
			}
			if name == "" || len(p.providerNodes[name]) == 0 {
				continue
			}
			hcURL := strings.TrimSpace(asStr(m["healthcheck_url"]))
			if hcURL == "" {
				hcURL = "https://www.gstatic.com/generate_204"
			}
			var iv time.Duration
			if rawIv := strings.TrimSpace(asStr(m["healthcheck_interval"])); rawIv != "" {
				if d, err := time.ParseDuration(rawIv); err == nil && d >= time.Minute {
					iv = d
				}
			}
			configs = append(configs, providerHCConfig{name: name, url: hcURL, interval: iv})
		}
		p.app.mu.RUnlock()

		if len(configs) == 0 {
			return
		}

		// Run all enabled providers concurrently on startup with 3000ms timeout
		var totalTested, totalAlive int
		var resMu sync.Mutex
		var startWG sync.WaitGroup
		hasPeriodic := false
		for i := range configs {
			if configs[i].interval > 0 {
				configs[i].nextDue = time.Now().Add(configs[i].interval)
				hasPeriodic = true
			}
			startWG.Add(1)
			go func(cfg providerHCConfig) {
				defer startWG.Done()
				tags := p.providerNodes[cfg.name]
				res := p.runTagsDelayTest(p.ctx, tags, cfg.url, "3000")
				resMu.Lock()
				totalTested += len(tags)
				totalAlive += len(res)
				resMu.Unlock()
			}(configs[i])
		}
		startWG.Wait()
		p.markStartupDone()

		if p.ctx.Err() == nil && totalTested > 0 {
			p.app.logInfo(fmt.Sprintf("核心启动自动测速完成：%d/%d 个节点可用", totalAlive, totalTested))
		}

		if !hasPeriodic {
			return
		}
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-p.ctx.Done():
				return
			case now := <-ticker.C:
				for i := range configs {
					if configs[i].interval <= 0 || now.Before(configs[i].nextDue) {
						continue
					}
					if p.ctx.Err() != nil {
						return
					}
					_ = p.runTagsDelayTest(p.ctx, p.providerNodes[configs[i].name], configs[i].url, "5000")
					configs[i].nextDue = time.Now().Add(configs[i].interval)
				}
			}
		}
	}()
}

func summarizeRulePayload(m map[string]any) string {
	keys := []string{"clash_mode", "rule_set", "domain", "domain_suffix", "domain_keyword", "domain_regex", "ip_cidr", "ip_is_private", "protocol", "port", "package_name", "query_type", "inbound"}
	parts := make([]string, 0, 3)
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		parts = append(parts, fmt.Sprintf("%s=%v", k, v))
	}
	if len(parts) == 0 {
		if act := asStr(m["action"]); act != "" {
			return "action=" + act
		}
		return "match_all"
	}
	return strings.Join(parts, ", ")
}

func asRuleMaps(v any) []map[string]any {
	switch x := v.(type) {
	case []map[string]any:
		return x
	case []any:
		out := make([]map[string]any, 0, len(x))
		for _, it := range x {
			if m, ok := it.(map[string]any); ok {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func (p *ClashCompatProxy) handleRulesGet(w http.ResponseWriter, r *http.Request) {
	rules := []map[string]any{}
	if dm, ok := p.compiled["dns"].(map[string]any); ok {
		for i, rm := range asRuleMaps(dm["rules"]) {
			proxy := asStr(rm["server"])
			if proxy == "" {
				proxy = asStr(rm["action"])
			}
			id := fmt.Sprintf("dns-%d", i)
			rules = append(rules, map[string]any{
				"id":      id,
				"uuid":    id,
				"type":    "DNS",
				"enabled": true,
				"payload": summarizeRulePayload(rm),
				"proxy":   proxy,
			})
		}
	}
	if rtm, ok := p.compiled["route"].(map[string]any); ok {
		for i, rm := range asRuleMaps(rtm["rules"]) {
			proxy := asStr(rm["outbound"])
			if proxy == "" {
				proxy = asStr(rm["action"])
			}
			id := fmt.Sprintf("route-%d", i)
			rules = append(rules, map[string]any{
				"id":      id,
				"uuid":    id,
				"type":    "Route",
				"enabled": true,
				"payload": summarizeRulePayload(rm),
				"proxy":   proxy,
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": rules})
}
