package main

import (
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

	p := &ClashCompatProxy{
		app:           app,
		ln:            ln,
		upstreamURL:   u,
		proxy:         rp,
		httpClient:    &http.Client{Timeout: 8 * time.Second},
		secret:        secret,
		providerNodes: providerNodes,
		compiled:      compiled,
	}
	p.srv = &http.Server{Handler: http.HandlerFunc(p.serveHTTP)}
	go func() {
		_ = p.srv.Serve(ln)
	}()
	return p, nil
}

func (p *ClashCompatProxy) Close() {
	if p == nil {
		return
	}
	if p.srv != nil {
		_ = p.srv.Close()
	}
	if p.ln != nil {
		_ = p.ln.Close()
	}
}

func (p *ClashCompatProxy) checkSecret(r *http.Request) bool {
	if p.secret == "" {
		return true
	}
	auth := r.Header.Get("Authorization")
	if auth == "Bearer "+p.secret || auth == p.secret {
		return true
	}
	if r.URL.Query().Get("token") == p.secret {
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

func (p *ClashCompatProxy) fetchUpstreamJSON(pathWithQuery string) (map[string]any, int, error) {
	req, err := http.NewRequest(http.MethodGet, p.upstreamURL.String()+pathWithQuery, nil)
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
	data, status, err := p.fetchUpstreamJSON("/configs")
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
	if up, status, err := p.fetchUpstreamJSON("/proxies"); err == nil && status == http.StatusOK {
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

func (p *ClashCompatProxy) handleProviderHealthcheck(w http.ResponseWriter, r *http.Request, name string) {
	tags := p.providerNodes[name]
	testURL := r.URL.Query().Get("url")
	if testURL == "" {
		testURL = "https://www.gstatic.com/generate_204"
	}
	timeout := r.URL.Query().Get("timeout")
	if timeout == "" {
		timeout = "5000"
	}

	results := map[string]int{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)

	for _, tag := range tags {
		wg.Add(1)
		go func(t string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			q := fmt.Sprintf("/proxies/%s/delay?timeout=%s&url=%s", url.PathEscape(t), url.QueryEscape(timeout), url.QueryEscape(testURL))
			if res, status, err := p.fetchUpstreamJSON(q); err == nil && status == http.StatusOK {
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
	writeJSON(w, http.StatusOK, results)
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
