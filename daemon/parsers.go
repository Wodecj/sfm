package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

func decodeBase64Flexible(s string) (string, bool) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	if s == "" {
		return "", false
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if b, err := enc.DecodeString(s); err == nil {
			return string(b), true
		}
	}
	return "", false
}

func parseSubUserInfo(hdr string) map[string]any {
	out := map[string]any{}
	for _, part := range strings.Split(hdr, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		k := strings.ToLower(strings.TrimSpace(kv[0]))
		v, err := strconv.ParseInt(strings.TrimSpace(kv[1]), 10, 64)
		if err == nil {
			out[k] = v
		}
	}
	return out
}

// ParseSubscriptionContent parses Sing-Box JSON, Clash/Meta YAML, or Base64/plain Native URIs.
func ParseSubscriptionContent(raw string) ([]map[string]any, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("订阅内容为空")
	}

	// 1. Try Sing-Box JSON
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		var js any
		if json.Unmarshal([]byte(trimmed), &js) == nil {
			var list []any
			switch x := js.(type) {
			case []any:
				list = x
			case map[string]any:
				list, _ = x["outbounds"].([]any)
			}
			var out []map[string]any
			for _, it := range list {
				if m, ok := it.(map[string]any); ok {
					t, _ := m["type"].(string)
					if t != "" && t != "selector" && t != "urltest" && t != "direct" && t != "block" && t != "dns" {
						out = append(out, m)
					}
				}
			}
			if len(out) > 0 {
				return out, nil
			}
		}
	}

	// 2. Try Clash / Clash Meta YAML (`proxies:`)
	if strings.Contains(trimmed, "proxies:") {
		var doc map[string]any
		if yaml.Unmarshal([]byte(trimmed), &doc) == nil && doc != nil {
			if norm, ok := normalizeYAML(doc).(map[string]any); ok {
				if proxies, ok := norm["proxies"].([]any); ok && len(proxies) > 0 {
					out := make([]map[string]any, 0, len(proxies))
					for _, p := range proxies {
						if pm, ok := p.(map[string]any); ok {
							if ob := parseClashProxy(pm); ob != nil {
								out = append(out, ob)
							}
						}
					}
					if len(out) > 0 {
						return out, nil
					}
				}
			}
		}
	}

	// 3. Try Native URI list (plain or Base64)
	linesText := trimmed
	if !strings.Contains(linesText, "://") {
		if dec, ok := decodeBase64Flexible(linesText); ok && strings.Contains(dec, "://") {
			linesText = dec
		}
	}
	var out []map[string]any
	for _, line := range strings.Split(linesText, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || !strings.Contains(l, "://") {
			continue
		}
		if ob := parseNativeURI(l); ob != nil {
			out = append(out, ob)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("未解析到可用节点")
	}
	return out, nil
}

func asInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(x))
		return n
	default:
		return 0
	}
}

func asBool(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "true" || s == "1"
	case int:
		return x != 0
	case float64:
		return x != 0
	default:
		return false
	}
}

func asStr(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func parseNativeURI(raw string) map[string]any {
	idx := strings.Index(raw, "://")
	if idx <= 0 {
		return nil
	}
	scheme := strings.ToLower(raw[:idx])
	switch scheme {
	case "ss":
		return parseSSURI(raw)
	case "vmess":
		return parseVmessURI(raw)
	case "vless":
		return parseVlessURI(raw)
	case "trojan":
		return parseTrojanURI(raw)
	case "hysteria2", "hy2":
		return parseHy2URI(raw)
	case "tuic":
		return parseTuicURI(raw)
	case "anytls":
		return parseAnytlsURI(raw)
	default:
		return nil
	}
}

func parseSSURI(raw string) map[string]any {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	tag, _ := url.QueryUnescape(u.Fragment)
	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	var method, pwd string

	if host == "" {
		// Legacy ss://base64(method:pwd@host:port)#tag
		body := strings.TrimPrefix(raw, "ss://")
		if fIdx := strings.Index(body, "#"); fIdx != -1 {
			tag, _ = url.QueryUnescape(body[fIdx+1:])
			body = body[:fIdx]
		}
		if dec, ok := decodeBase64Flexible(body); ok {
			if u2, err := url.Parse("ss://" + dec); err == nil {
				host = u2.Hostname()
				port, _ = strconv.Atoi(u2.Port())
				method = u2.User.Username()
				pwd, _ = u2.User.Password()
			}
		}
	} else {
		if p, has := u.User.Password(); has {
			method = u.User.Username()
			pwd = p
		} else if dec, ok := decodeBase64Flexible(u.User.Username()); ok {
			parts := strings.SplitN(dec, ":", 2)
			if len(parts) == 2 {
				method, pwd = parts[0], parts[1]
			}
		}
	}
	if host == "" || port <= 0 || method == "" {
		return nil
	}
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	return map[string]any{
		"tag": tag, "type": "shadowsocks", "server": host, "server_port": port,
		"method": method, "password": pwd,
	}
}

func parseVmessURI(raw string) map[string]any {
	body := strings.TrimPrefix(raw, "vmess://")
	dec, ok := decodeBase64Flexible(body)
	if !ok {
		return nil
	}
	var m map[string]any
	if json.Unmarshal([]byte(dec), &m) != nil {
		return nil
	}
	host := asStr(m["add"])
	port := asInt(m["port"])
	uuid := asStr(m["id"])
	if host == "" || port <= 0 || uuid == "" {
		return nil
	}
	tag := asStr(m["ps"])
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	sec := asStr(m["scy"])
	if sec == "" {
		sec = "auto"
	}
	out := map[string]any{
		"tag": tag, "type": "vmess", "server": host, "server_port": port,
		"uuid": uuid, "security": sec, "alter_id": asInt(m["aid"]),
	}
	if asStr(m["tls"]) == "tls" {
		sni := asStr(m["sni"])
		if sni == "" {
			sni = asStr(m["host"])
		}
		if sni == "" {
			sni = host
		}
		out["tls"] = map[string]any{"enabled": true, "server_name": sni}
	}
	netType := strings.ToLower(asStr(m["net"]))
	if netType == "ws" {
		tr := map[string]any{"type": "ws", "path": asStr(m["path"])}
		if h := asStr(m["host"]); h != "" {
			tr["headers"] = map[string]any{"Host": h}
		}
		out["transport"] = tr
	} else if netType == "grpc" {
		out["transport"] = map[string]any{"type": "grpc", "service_name": asStr(m["path"])}
	}
	return out
}

func parseVlessURI(raw string) map[string]any {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	uuid := u.User.Username()
	if host == "" || uuid == "" {
		return nil
	}
	tag, _ := url.QueryUnescape(u.Fragment)
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	q := u.Query()
	out := map[string]any{
		"tag": tag, "type": "vless", "server": host, "server_port": port, "uuid": uuid,
	}
	if flow := q.Get("flow"); flow != "" {
		out["flow"] = flow
	}
	sec := strings.ToLower(q.Get("security"))
	if sec == "tls" || sec == "reality" {
		sni := q.Get("sni")
		if sni == "" {
			sni = host
		}
		tlsCfg := map[string]any{"enabled": true, "server_name": sni}
		if q.Get("allowInsecure") == "1" || q.Get("insecure") == "1" {
			tlsCfg["insecure"] = true
		}
		if fp := q.Get("fp"); fp != "" {
			tlsCfg["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		}
		if alpn := q.Get("alpn"); alpn != "" {
			tlsCfg["alpn"] = strings.Split(alpn, ",")
		}
		if sec == "reality" {
			real := map[string]any{"enabled": true, "public_key": q.Get("pbk")}
			if sid := q.Get("sid"); sid != "" {
				real["short_id"] = sid
			}
			tlsCfg["reality"] = real
			if tlsCfg["utls"] == nil {
				tlsCfg["utls"] = map[string]any{"enabled": true, "fingerprint": "chrome"}
			}
		}
		out["tls"] = tlsCfg
	}
	switch strings.ToLower(q.Get("type")) {
	case "ws":
		tr := map[string]any{"type": "ws", "path": q.Get("path")}
		if h := q.Get("host"); h != "" {
			tr["headers"] = map[string]any{"Host": h}
		}
		out["transport"] = tr
	case "grpc":
		out["transport"] = map[string]any{"type": "grpc", "service_name": q.Get("serviceName")}
	case "http", "h2":
		tr := map[string]any{"type": "http", "path": q.Get("path")}
		if h := q.Get("host"); h != "" {
			tr["host"] = strings.Split(h, ",")
		}
		out["transport"] = tr
	}
	return out
}

func parseTrojanURI(raw string) map[string]any {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	pwd, _ := url.QueryUnescape(u.User.Username())
	if host == "" || pwd == "" {
		return nil
	}
	tag, _ := url.QueryUnescape(u.Fragment)
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	q := u.Query()
	sni := q.Get("sni")
	if sni == "" {
		sni = q.Get("peer")
	}
	if sni == "" {
		sni = host
	}
	tlsCfg := map[string]any{"enabled": true, "server_name": sni}
	if q.Get("allowInsecure") == "1" || q.Get("insecure") == "1" {
		tlsCfg["insecure"] = true
	}
	out := map[string]any{
		"tag": tag, "type": "trojan", "server": host, "server_port": port, "password": pwd, "tls": tlsCfg,
	}
	if strings.ToLower(q.Get("type")) == "ws" {
		tr := map[string]any{"type": "ws", "path": q.Get("path")}
		if h := q.Get("host"); h != "" {
			tr["headers"] = map[string]any{"Host": h}
		}
		out["transport"] = tr
	} else if strings.ToLower(q.Get("type")) == "grpc" {
		out["transport"] = map[string]any{"type": "grpc", "service_name": q.Get("serviceName")}
	}
	return out
}

func parseHy2URI(raw string) map[string]any {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	pwd, _ := url.QueryUnescape(u.User.Username())
	if host == "" || pwd == "" {
		return nil
	}
	tag, _ := url.QueryUnescape(u.Fragment)
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	q := u.Query()
	sni := q.Get("sni")
	if sni == "" {
		sni = host
	}
	tlsCfg := map[string]any{"enabled": true, "server_name": sni}
	if q.Get("insecure") == "1" {
		tlsCfg["insecure"] = true
	}
	out := map[string]any{
		"tag": tag, "type": "hysteria2", "server": host, "server_port": port, "password": pwd, "tls": tlsCfg,
	}
	if obfs := q.Get("obfs"); obfs != "" && obfs != "none" {
		out["obfs"] = map[string]any{"type": obfs, "password": q.Get("obfs-password")}
	}
	return out
}

func parseTuicURI(raw string) map[string]any {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	uuid := u.User.Username()
	pwd, _ := u.User.Password()
	if host == "" || uuid == "" {
		return nil
	}
	tag, _ := url.QueryUnescape(u.Fragment)
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	q := u.Query()
	sni := q.Get("sni")
	if sni == "" {
		sni = host
	}
	tlsCfg := map[string]any{"enabled": true, "server_name": sni}
	if alpn := q.Get("alpn"); alpn != "" {
		tlsCfg["alpn"] = strings.Split(alpn, ",")
	}
	if q.Get("allow_insecure") == "1" || q.Get("insecure") == "1" {
		tlsCfg["insecure"] = true
	}
	out := map[string]any{
		"tag": tag, "type": "tuic", "server": host, "server_port": port,
		"uuid": uuid, "password": pwd, "tls": tlsCfg,
	}
	if cc := q.Get("congestion_control"); cc != "" {
		out["congestion_control"] = cc
	}
	return out
}

func parseAnytlsURI(raw string) map[string]any {
	u, err := url.Parse(raw)
	if err != nil {
		return nil
	}
	host := u.Hostname()
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	pwd, _ := url.QueryUnescape(u.User.Username())
	if host == "" {
		return nil
	}
	tag, _ := url.QueryUnescape(u.Fragment)
	if tag == "" {
		tag = fmt.Sprintf("%s:%d", host, port)
	}
	q := u.Query()
	sni := q.Get("sni")
	if sni == "" {
		sni = q.Get("peer")
	}
	if sni == "" {
		sni = host
	}
	tlsCfg := map[string]any{"enabled": true, "server_name": sni}
	if q.Get("insecure") == "1" || q.Get("allowInsecure") == "1" {
		tlsCfg["insecure"] = true
	}
	if alpn := q.Get("alpn"); alpn != "" {
		tlsCfg["alpn"] = strings.Split(alpn, ",")
	}
	return map[string]any{
		"tag": tag, "type": "anytls", "server": host, "server_port": port, "password": pwd, "tls": tlsCfg,
	}
}

func parseClashProxy(p map[string]any) map[string]any {
	typ := strings.ToLower(asStr(p["type"]))
	name := asStr(p["name"])
	server := asStr(p["server"])
	port := asInt(p["port"])
	if name == "" || server == "" || port <= 0 {
		return nil
	}

	buildTLS := func(force bool) map[string]any {
		enabled := force || asBool(p["tls"])
		ro, hasReal := p["reality-opts"].(map[string]any)
		if hasReal {
			enabled = true
		}
		if !enabled {
			return nil
		}
		sni := asStr(p["sni"])
		if sni == "" {
			sni = asStr(p["servername"])
		}
		if sni == "" {
			sni = server
		}
		t := map[string]any{"enabled": true, "server_name": sni}
		if asBool(p["skip-cert-verify"]) {
			t["insecure"] = true
		}
		if alpn, ok := p["alpn"].([]any); ok && len(alpn) > 0 {
			t["alpn"] = alpn
		}
		if fp := asStr(p["client-fingerprint"]); fp != "" {
			t["utls"] = map[string]any{"enabled": true, "fingerprint": fp}
		}
		if hasReal {
			real := map[string]any{"enabled": true, "public_key": asStr(ro["public-key"])}
			if sid := asStr(ro["short-id"]); sid != "" {
				real["short_id"] = sid
			}
			t["reality"] = real
			if t["utls"] == nil {
				t["utls"] = map[string]any{"enabled": true, "fingerprint": "chrome"}
			}
		}
		return t
	}

	buildTransport := func() map[string]any {
		netType := strings.ToLower(asStr(p["network"]))
		switch netType {
		case "ws":
			tr := map[string]any{"type": "ws"}
			if opts, ok := p["ws-opts"].(map[string]any); ok {
				if pa := asStr(opts["path"]); pa != "" {
					tr["path"] = pa
				}
				if h, ok := opts["headers"].(map[string]any); ok {
					tr["headers"] = h
				}
			}
			return tr
		case "grpc":
			tr := map[string]any{"type": "grpc"}
			if opts, ok := p["grpc-opts"].(map[string]any); ok {
				if sn := asStr(opts["grpc-service-name"]); sn != "" {
					tr["service_name"] = sn
				}
			}
			return tr
		case "h2", "http":
			tr := map[string]any{"type": "http"}
			if opts, ok := p["h2-opts"].(map[string]any); ok {
				if pa := asStr(opts["path"]); pa != "" {
					tr["path"] = pa
				}
				if h, ok := opts["host"].([]any); ok {
					tr["host"] = h
				}
			}
			return tr
		default:
			return nil
		}
	}

	switch typ {
	case "ss":
		return map[string]any{
			"tag": name, "type": "shadowsocks", "server": server, "server_port": port,
			"method": asStr(p["cipher"]), "password": asStr(p["password"]),
		}
	case "vmess":
		sec := asStr(p["cipher"])
		if sec == "" {
			sec = "auto"
		}
		out := map[string]any{
			"tag": name, "type": "vmess", "server": server, "server_port": port,
			"uuid": asStr(p["uuid"]), "security": sec, "alter_id": asInt(p["alterId"]),
		}
		if t := buildTLS(false); t != nil {
			out["tls"] = t
		}
		if tr := buildTransport(); tr != nil {
			out["transport"] = tr
		}
		return out
	case "vless":
		out := map[string]any{
			"tag": name, "type": "vless", "server": server, "server_port": port,
			"uuid": asStr(p["uuid"]),
		}
		if flow := asStr(p["flow"]); flow != "" {
			out["flow"] = flow
		}
		if t := buildTLS(false); t != nil {
			out["tls"] = t
		}
		if tr := buildTransport(); tr != nil {
			out["transport"] = tr
		}
		return out
	case "trojan":
		out := map[string]any{
			"tag": name, "type": "trojan", "server": server, "server_port": port,
			"password": asStr(p["password"]), "tls": buildTLS(true),
		}
		if tr := buildTransport(); tr != nil {
			out["transport"] = tr
		}
		return out
	case "hysteria2":
		out := map[string]any{
			"tag": name, "type": "hysteria2", "server": server, "server_port": port,
			"password": asStr(p["password"]), "tls": buildTLS(true),
		}
		if obfs := asStr(p["obfs"]); obfs != "" {
			out["obfs"] = map[string]any{"type": obfs, "password": asStr(p["obfs-password"])}
		}
		return out
	case "tuic":
		out := map[string]any{
			"tag": name, "type": "tuic", "server": server, "server_port": port,
			"uuid": asStr(p["uuid"]), "password": asStr(p["password"]), "tls": buildTLS(true),
		}
		if cc := asStr(p["congestion-controller"]); cc != "" {
			out["congestion_control"] = cc
		}
		return out
	case "anytls":
		out := map[string]any{
			"tag": name, "type": "anytls", "server": server, "server_port": port,
			"password": asStr(p["password"]), "tls": buildTLS(true),
		}
		if v := asInt(p["idle-session-check-interval"]); v > 0 {
			out["idle_session_check_interval"] = fmt.Sprintf("%ds", v)
		}
		if v := asInt(p["idle-session-timeout"]); v > 0 {
			out["idle_session_timeout"] = fmt.Sprintf("%ds", v)
		}
		if v := asInt(p["min-idle-session"]); v > 0 {
			out["min_idle_session"] = v
		}
		return out
	case "wireguard":
		var addrs []string
		if ip4 := asStr(p["ip"]); ip4 != "" {
			if !strings.Contains(ip4, "/") {
				ip4 += "/32"
			}
			addrs = append(addrs, ip4)
		}
		if ip6 := asStr(p["ipv6"]); ip6 != "" {
			if !strings.Contains(ip6, "/") {
				ip6 += "/128"
			}
			addrs = append(addrs, ip6)
		}
		out := map[string]any{
			"tag": name, "type": "wireguard", "server": server, "server_port": port,
			"local_address": addrs, "private_key": asStr(p["private-key"]), "peer_public_key": asStr(p["public-key"]),
		}
		if psk := asStr(p["pre-shared-key"]); psk != "" {
			out["pre_shared_key"] = psk
		}
		if res, ok := p["reserved"].([]any); ok {
			out["reserved"] = res
		}
		return out
	case "http":
		out := map[string]any{"tag": name, "type": "http", "server": server, "server_port": port}
		if u := asStr(p["username"]); u != "" {
			out["username"] = u
		}
		if pw := asStr(p["password"]); pw != "" {
			out["password"] = pw
		}
		if h, ok := p["headers"].(map[string]any); ok {
			out["headers"] = h
		}
		if t := buildTLS(false); t != nil {
			out["tls"] = t
		}
		return out
	case "socks5":
		out := map[string]any{"tag": name, "type": "socks", "server": server, "server_port": port}
		if u := asStr(p["username"]); u != "" {
			out["username"] = u
		}
		if pw := asStr(p["password"]); pw != "" {
			out["password"] = pw
		}
		return out
	default:
		return nil
	}
}

func (a *App) UpdateProvider(prov map[string]any) error {
	a.mu.RLock()
	name := asStr(prov["name"])
	typ := asStr(prov["type"])
	link := asStr(prov["subLink"])
	ua := asStr(prov["userAgent"])
	timeoutSec := asInt(prov["timeout"])
	a.mu.RUnlock()

	if name == "" {
		return fmt.Errorf("缺少出站提供者名称")
	}

	var rawContent string
	var subUserInfoHdr, pageURLHdr string
	if typ == "local" {
		p := filepath.Join(a.pathFileProviders(), name+".yaml")
		b, err := os.ReadFile(p)
		if err != nil {
			return fmt.Errorf("读取本地文件失败：%w", err)
		}
		rawContent = string(b)
	} else {
		if link == "" {
			return fmt.Errorf("缺少订阅链接")
		}
		if ua == "" {
			ua = "clash.meta"
		}
		if timeoutSec <= 0 {
			timeoutSec = 30
		}
		fetchOnce := func(proxyURL *url.URL) (string, string, string, error) {
			client := &http.Client{
				Timeout:   time.Duration(timeoutSec) * time.Second,
				Transport: newOutboundTransport(proxyURL),
			}
			req, err := http.NewRequest("GET", link, nil)
			if err != nil {
				return "", "", "", err
			}
			req.Header.Set("User-Agent", ua)
			resp, err := client.Do(req)
			if err != nil {
				return "", "", "", err
			}
			defer resp.Body.Close()
			if resp.StatusCode < 200 || resp.StatusCode >= 300 {
				return "", "", "", fmt.Errorf("订阅返回状态码 %d", resp.StatusCode)
			}
			b, err := io.ReadAll(io.LimitReader(resp.Body, 16*1024*1024))
			if err != nil {
				return "", "", "", err
			}
			return string(b), resp.Header.Get("subscription-userinfo"), resp.Header.Get("profile-web-page-url"), nil
		}

		var err error
		rawContent, subUserInfoHdr, pageURLHdr, err = fetchOnce(nil)
		if err != nil {
			// If direct fetch fails while core is running, retry via local mixed/http inbound
			if proxyURL := a.findLocalMixedProxyURL(); proxyURL != nil {
				if rc, ui, pg, pErr := fetchOnce(proxyURL); pErr == nil {
					rawContent, subUserInfoHdr, pageURLHdr, err = rc, ui, pg, nil
				} else {
					err = fmt.Errorf("%w（经本机代理重试亦失败：%v）", err, pErr)
				}
			}
		}
		if err != nil {
			return fmt.Errorf("拉取订阅失败：%w", err)
		}
	}

	nodes, err := ParseSubscriptionContent(rawContent)
	if err != nil {
		return err
	}

	// Re-verify the provider still exists (and link unchanged for remote) before writing cache or metadata
	a.mu.Lock()
	var live map[string]any
	if rawList, ok := a.baseCfg["outbound_providers"].([]any); ok {
		for _, it := range rawList {
			if m, ok := it.(map[string]any); ok && asStr(m["name"]) == name && asStr(m["type"]) == typ {
				if typ != "remote" || asStr(m["subLink"]) == link {
					live = m
					break
				}
			}
		}
	}
	if live == nil {
		a.mu.Unlock()
		return fmt.Errorf("订阅 %s 已删除或修改，跳过过期更新结果", name)
	}
	if typ != "local" {
		live["timeStamp"] = time.Now().UnixMilli()
		subInfo, _ := live["subInfo"].(map[string]any)
		if subInfo == nil {
			subInfo = map[string]any{}
			live["subInfo"] = subInfo
		}
		if subUserInfoHdr != "" {
			subInfo["info"] = parseSubUserInfo(subUserInfoHdr)
		}
		if pageURLHdr != "" {
			subInfo["pageUrl"] = pageURLHdr
		}
	}
	a.mu.Unlock()

	payload, err := json.MarshalIndent(map[string]any{"outbounds": nodes}, "", "  ")
	if err != nil {
		return err
	}
	target := filepath.Join(a.pathProxyProviders(), name+".json")
	if err := writeFileAtomic(target, payload, 0o644); err != nil {
		return err
	}
	a.logInfo(fmt.Sprintf("订阅 %s 更新完成，共 %d 个节点", name, len(nodes)))
	a.scheduleReloadIfRunning()
	return nil
}

func (a *App) UpdateAllProviders() {
	a.mu.RLock()
	rawList, _ := a.baseCfg["outbound_providers"].([]any)
	items := make([]map[string]any, 0, len(rawList))
	for _, it := range rawList {
		if m, ok := it.(map[string]any); ok {
			items = append(items, m)
		}
	}
	a.mu.RUnlock()

	for _, p := range items {
		if err := a.UpdateProvider(p); err != nil {
			a.logErr(fmt.Sprintf("更新订阅 %s 失败：%v", asStr(p["name"]), err))
		}
	}
	a.mu.Lock()
	if err := a.SaveBaseConfigLocked(); err != nil {
		a.logErr("保存订阅元数据失败：" + err.Error())
	}
	a.mu.Unlock()
}

func (a *App) StartAutoSubLoop() {
	a.mu.Lock()
	if a.subCancel != nil {
		close(a.subCancel)
	}
	ch := make(chan struct{})
	a.subCancel = ch
	a.mu.Unlock()

	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case <-ticker.C:
				now := time.Now().UnixMilli()
				a.mu.RLock()
				if !a.cfg.AutoDownSub {
					a.mu.RUnlock()
					continue
				}
				rawList, _ := a.baseCfg["outbound_providers"].([]any)
				var due []map[string]any
				for _, it := range rawList {
					if m, ok := it.(map[string]any); ok && asStr(m["type"]) == "remote" {
						interval := int64(asInt(m["interval"]))
						var ts int64
						if tf, ok := m["timeStamp"].(float64); ok {
							ts = int64(tf)
						} else if ti, ok := m["timeStamp"].(int64); ok {
							ts = ti
						}
						if interval > 3599 && now > ts+interval*1000 {
							due = append(due, m)
						}
					}
				}
				a.mu.RUnlock()

				if len(due) > 0 {
					for _, p := range due {
						_ = a.UpdateProvider(p)
					}
					a.mu.Lock()
					if err := a.SaveBaseConfigLocked(); err != nil {
						a.logErr("保存订阅元数据失败：" + err.Error())
					}
					a.mu.Unlock()
				}
			}
		}
	}()
}

func (a *App) StopAutoSubLoop() {
	a.mu.Lock()
	if a.subCancel != nil {
		close(a.subCancel)
		a.subCancel = nil
	}
	a.mu.Unlock()
}
