package main

import (
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// migrateLegacyRuleSetURL rewrites dead/incompatible 2024 upstream rule_set URLs
// (UptonEdward 404, Yuu518 SRS v4, outdated CHIZI-0618) into verified MetaCubeX SRS v2 URLs.
func migrateLegacyRuleSetURL(raw string) string {
	u := strings.TrimSpace(raw)
	if u == "" {
		return u
	}
	const metaBase = "https://raw.githubusercontent.com/MetaCubeX/meta-rules-dat/sing/geo/"
	exact := map[string]string{
		"https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_site/category-ads-all.srs":            metaBase + "geosite/category-ads-all.srs",
		"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn.srs":                metaBase + "geosite/geolocation-!cn.srs",
		"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-geolocation-!cn@cn.srs":             metaBase + "geosite/category-companies@cn.srs",
		"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn.srs":                             metaBase + "geosite/cn.srs",
		"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-cn@!cn.srs":                         metaBase + "geosite/category-companies@!cn.srs",
		"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-apple.srs":                          metaBase + "geosite/apple.srs",
		"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-tiktok@!cn.srs":   metaBase + "geosite/tiktok@!cn.srs",
		"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-bytedance.srs":    metaBase + "geosite/bytedance.srs",
		"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-huya.srs":         metaBase + "geosite/huya.srs",
		"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-douyu.srs":        metaBase + "geosite/douyu.srs",
	}
	if mapped, ok := exact[u]; ok {
		return mapped
	}
	for _, pfx := range []string{
		"https://raw.githubusercontent.com/UptonEdward/sing-geosite/rule-set/geosite-",
		"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geosite-",
		"https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_site/",
	} {
		if strings.HasPrefix(u, pfx) && strings.HasSuffix(u, ".srs") {
			name := strings.TrimPrefix(u, pfx)
			return metaBase + "geosite/" + name
		}
	}
	for _, pfx := range []string{
		"https://raw.githubusercontent.com/UptonEdward/sing-geoip/rule-set/geoip-",
		"https://raw.githubusercontent.com/CHIZI-0618/v2ray-rules-dat/release/singbox_rule_set/geoip-",
		"https://raw.githubusercontent.com/Yuu518/sing-box-rules/rule_set/rule_set_ip/",
	} {
		if strings.HasPrefix(u, pfx) && strings.HasSuffix(u, ".srs") {
			name := strings.TrimPrefix(u, pfx)
			return metaBase + "geoip/" + name
		}
	}
	return u
}

// CompileOptions controls environment-aware compilation options for sing-box 1.14+.
type CompileOptions struct {
	IPv6 bool
}

// CompileToSingBox114 compiles SFM's panel/baseConfig.yaml model into
// clean, deprecation-free official SagerNet/sing-box 1.14+ JSON.
func CompileToSingBox114(rawConfig map[string]any, baseDir string, platform string) map[string]any {
	compiled, _ := CompileToSingBox114WithMeta(rawConfig, baseDir, platform)
	return compiled
}

// CompileToSingBox114WithMeta compiles baseConfig.yaml into official sing-box 1.14+ JSON
// and also returns the expanded node tag list per provider name (used by ClashCompatProxy).
func CompileToSingBox114WithMeta(rawConfig map[string]any, baseDir string, platform string) (map[string]any, map[string][]string) {
	return CompileToSingBox114WithOptions(rawConfig, baseDir, platform, CompileOptions{IPv6: true})
}

// CompileToSingBox114WithOptions compiles baseConfig.yaml into official sing-box 1.14+ JSON
// honoring explicit runtime options such as IPv6 availability.
func CompileToSingBox114WithOptions(rawConfig map[string]any, baseDir string, platform string, opts CompileOptions) (map[string]any, map[string][]string) {
	cfg := deepCloneMap(rawConfig)

	isIPLiteral := func(s string) bool {
		h := strings.Trim(strings.TrimSpace(s), "[]")
		return net.ParseIP(h) != nil
	}
	toStrSlice := func(v any) []string {
		if v == nil {
			return nil
		}
		switch x := v.(type) {
		case string:
			if x == "" {
				return nil
			}
			return []string{x}
		case []string:
			return x
		case []any:
			out := make([]string, 0, len(x))
			for _, it := range x {
				if s, ok := it.(string); ok && s != "" {
					out = append(out, s)
				} else if it != nil {
					out = append(out, fmt.Sprint(it))
				}
			}
			return out
		default:
			return nil
		}
	}
	expandClashModes := func(rule map[string]any) []map[string]any {
		cm, ok := rule["clash_mode"]
		if !ok {
			return []map[string]any{rule}
		}
		arr, isArr := cm.([]any)
		if !isArr {
			return []map[string]any{rule}
		}
		if len(arr) == 0 {
			cp := deepCloneMap(rule)
			delete(cp, "clash_mode")
			return []map[string]any{cp}
		}
		out := make([]map[string]any, 0, len(arr))
		for _, m := range arr {
			cp := deepCloneMap(rule)
			cp["clash_mode"] = m
			out = append(out, cp)
		}
		return out
	}

	// 1. Capture FakeIP & Hosts metadata before transforming DNS
	dnsMap, _ := cfg["dns"].(map[string]any)
	fakeipCfg, _ := dnsMap["fakeip"].(map[string]any)
	fakeipEnabled := false
	inet4Range := "28.0.0.0/8"
	inet6Range := "fc00::/18"
	var fakeipExclude map[string]any
	if fakeipCfg != nil {
		if en, ok := fakeipCfg["enabled"].(bool); ok && en {
			fakeipEnabled = true
		}
		if s, has := fakeipCfg["inet4_range"].(string); has {
			inet4Range = strings.TrimSpace(s)
		} else if _, present := fakeipCfg["inet4_range"]; !present && fakeipEnabled {
			inet4Range = ""
		}
		if s, has := fakeipCfg["inet6_range"].(string); has {
			inet6Range = strings.TrimSpace(s)
		} else if _, present := fakeipCfg["inet6_range"]; !present && fakeipEnabled {
			inet6Range = ""
		}
		// Safety net: if IPv6 is disabled/unavailable on this network, drop FakeIP IPv6 range
		// so Android apps do not attempt unreachable IPv6 connections for domestic direct sites.
		if !opts.IPv6 {
			inet6Range = ""
		}
		// Safety net: if both ranges were omitted/cleared, keep IPv4 FakeIP default so sing-box stays valid
		if fakeipEnabled && inet4Range == "" && inet6Range == "" {
			inet4Range = "28.0.0.0/8"
		}
		fakeipExclude, _ = fakeipCfg["exclude_rule"].(map[string]any)
	}

	normalizedHosts := map[string][]string{}
	if rawHosts, ok := dnsMap["hosts"].(map[string]any); ok {
		for k, v := range rawHosts {
			arr := toStrSlice(v)
			if len(arr) > 0 {
				normalizedHosts[k] = arr
			}
		}
	}

	// 2. Outbounds & Provider Expansion
	rawOutbounds, _ := cfg["outbounds"].([]any)
	dnsOutTags := map[string]bool{}
	blockOutTags := map[string]bool{}
	directTag := ""

	baseOutbounds := make([]map[string]any, 0, len(rawOutbounds))
	for _, it := range rawOutbounds {
		ob, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := ob["enabled"].(bool); ok && !en {
			continue
		}
		typ, _ := ob["type"].(string)
		tag, _ := ob["tag"].(string)
		if typ == "dns" {
			if tag != "" {
				dnsOutTags[tag] = true
			}
			continue
		}
		if typ == "block" {
			if tag != "" {
				blockOutTags[tag] = true
			}
			continue
		}
		if typ == "direct" && directTag == "" && tag != "" {
			directTag = tag
		}
		cleanOb := deepCloneMap(ob)
		delete(cleanOb, "enabled")
		delete(cleanOb, "loop")
		delete(cleanOb, "notice")
		baseOutbounds = append(baseOutbounds, cleanOb)
	}
	if directTag == "" {
		directTag = "direct"
		baseOutbounds = append([]map[string]any{{"tag": directTag, "type": "direct"}}, baseOutbounds...)
	}

	usedTags := map[string]bool{}
	for _, ob := range baseOutbounds {
		if tag, _ := ob["tag"].(string); tag != "" {
			usedTags[tag] = true
		}
	}

	type nodeMeta struct {
		Tag  string
		Type string
		Port int
	}
	providerNodesMap := map[string][]nodeMeta{}
	expandedNodes := []map[string]any{}
	wireguardEndpoints := []map[string]any{}

	commentLineRe := regexp.MustCompile(`(?m)^\s*//.*$`)
	rawProviders, _ := cfg["outbound_providers"].([]any)
	for _, it := range rawProviders {
		prov, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := prov["enabled"].(bool); ok && !en {
			continue
		}
		provTag, _ := prov["tag"].(string)
		if provTag == "" {
			provTag, _ = prov["name"].(string)
		}
		if provTag == "" {
			continue
		}
		relPath, _ := prov["path"].(string)
		if relPath == "" {
			relPath = filepath.Join("ProxyProviders", provTag+".json")
		}
		absPath := relPath
		if !filepath.IsAbs(absPath) {
			absPath = filepath.Join(baseDir, relPath)
		}

		var nodes []any
		if raw, err := os.ReadFile(absPath); err == nil {
			txt := strings.TrimSpace(commentLineRe.ReplaceAllString(string(raw), ""))
			if txt != "" {
				var parsed any
				if json.Unmarshal([]byte(txt), &parsed) == nil {
					switch x := parsed.(type) {
					case []any:
						nodes = x
					case map[string]any:
						nodes, _ = x["outbounds"].([]any)
					}
				}
			}
		}

		override, _ := prov["outbound_override"].(map[string]any)
		extra, _ := prov["extra"].(map[string]any)
		provAccepted := []nodeMeta{}

		for _, nIt := range nodes {
			rawNode, ok := nIt.(map[string]any)
			if !ok {
				continue
			}
			typ, _ := rawNode["type"].(string)
			tag, _ := rawNode["tag"].(string)
			if typ == "" || tag == "" || typ == "dns" || typ == "block" {
				continue
			}
			node := deepCloneMap(rawNode)
			delete(node, "enabled")
			delete(node, "notice")
			delete(node, "store_last_ip")

			if override != nil {
				if tfo, ok := override["tcp_fast_open"]; ok {
					node["tcp_fast_open"] = tfo
				}
				if d, ok := override["detour"].(string); ok && d != "" {
					node["detour"] = d
				}
			} else if extra != nil {
				if tfo, _ := extra["tfo"].(string); tfo == "force-on" {
					node["tcp_fast_open"] = true
				} else if tfo == "force-off" {
					node["tcp_fast_open"] = false
				}
				if d, _ := extra["detour"].(string); d != "" {
					node["detour"] = d
				}
			}
			if ds, ok := node["domain_strategy"].(string); ok && ds == "" {
				delete(node, "domain_strategy")
			}

			if usedTags[tag] {
				idx := 2
				for usedTags[fmt.Sprintf("%s#%d", tag, idx)] {
					idx++
				}
				tag = fmt.Sprintf("%s#%d", tag, idx)
				node["tag"] = tag
			}
			usedTags[tag] = true

			port := 0
			if pf, ok := node["server_port"].(float64); ok {
				port = int(pf)
			}

			if typ == "wireguard" {
				addr := toStrSlice(node["local_address"])
				if len(addr) == 0 {
					addr = toStrSlice(node["address"])
				}
				peers, hasPeers := node["peers"].([]any)
				if !hasPeers || len(peers) == 0 {
					peer := map[string]any{
						"address":     node["server"],
						"port":        port,
						"public_key":  node["peer_public_key"],
						"allowed_ips": []string{"0.0.0.0/0", "::/0"},
					}
					if psk, ok := node["pre_shared_key"].(string); ok && psk != "" {
						peer["pre_shared_key"] = psk
					}
					if res, ok := node["reserved"].([]any); ok && len(res) > 0 {
						peer["reserved"] = res
					}
					peers = []any{peer}
				}
				ep := map[string]any{
					"type":        "wireguard",
					"tag":         tag,
					"address":     addr,
					"private_key": node["private_key"],
					"peers":       peers,
				}
				if mtu, ok := node["mtu"]; ok {
					ep["mtu"] = mtu
				}
				wireguardEndpoints = append(wireguardEndpoints, ep)
			} else {
				expandedNodes = append(expandedNodes, node)
			}
			provAccepted = append(provAccepted, nodeMeta{Tag: tag, Type: typ, Port: port})
		}
		providerNodesMap[provTag] = provAccepted
	}

	matchPort := func(port int, filters []string) bool {
		if len(filters) == 0 {
			return true
		}
		for _, f := range filters {
			s := strings.TrimSpace(f)
			if s == "" {
				continue
			}
			if strings.Contains(s, "-") || strings.Contains(s, ":") {
				sep := "-"
				if strings.Contains(s, ":") {
					sep = ":"
				}
				parts := strings.SplitN(s, sep, 2)
				lo, _ := strconv.Atoi(parts[0])
				hi := 65535
				if parts[1] != "" {
					if v, err := strconv.Atoi(parts[1]); err == nil {
						hi = v
					}
				}
				if port >= lo && port <= hi {
					return true
				}
			} else if v, err := strconv.Atoi(s); err == nil && port == v {
				return true
			}
		}
		return false
	}

	// Resolve selector / urltest outbounds
	for _, ob := range baseOutbounds {
		typ, _ := ob["type"].(string)
		if typ != "selector" && typ != "urltest" {
			continue
		}
		var list []string
		seen := map[string]bool{}
		for _, t := range toStrSlice(ob["outbounds"]) {
			if !dnsOutTags[t] && !blockOutTags[t] && usedTags[t] && !seen[t] {
				list = append(list, t)
				seen[t] = true
			}
		}

		var candidates []nodeMeta
		useAll := false
		if b, ok := ob["use_all_providers"].(bool); ok && b {
			useAll = true
		}
		if ps, ok := ob["providers"].(string); ok && ps == "all" {
			useAll = true
		}
		if useAll {
			for _, arr := range providerNodesMap {
				candidates = append(candidates, arr...)
			}
		} else {
			for _, pTag := range toStrSlice(ob["providers"]) {
				candidates = append(candidates, providerNodesMap[pTag]...)
			}
		}

		if len(candidates) > 0 {
			var incRes []*regexp.Regexp
			for _, pat := range toStrSlice(ob["includes"]) {
				if re, err := regexp.Compile(pat); err == nil {
					incRes = append(incRes, re)
				}
			}
			var excRe *regexp.Regexp
			if exStr, ok := ob["excludes"].(string); ok && strings.TrimSpace(exStr) != "" {
				excRe, _ = regexp.Compile(exStr)
			}
			typeSet := map[string]bool{}
			for _, t := range toStrSlice(ob["types"]) {
				typeSet[t] = true
			}
			portFilters := toStrSlice(ob["ports"])

			for _, n := range candidates {
				if len(typeSet) > 0 && !typeSet[n.Type] {
					continue
				}
				if !matchPort(n.Port, portFilters) {
					continue
				}
				if excRe != nil && excRe.MatchString(n.Tag) {
					continue
				}
				if len(incRes) > 0 {
					ok := false
					for _, re := range incRes {
						if re.MatchString(n.Tag) {
							ok = true
							break
						}
					}
					if !ok {
						continue
					}
				}
				if !seen[n.Tag] {
					list = append(list, n.Tag)
					seen[n.Tag] = true
				}
			}
		}

		for _, k := range []string{"providers", "use_all_providers", "includes", "excludes", "types", "ports"} {
			delete(ob, k)
		}
		if len(list) == 0 {
			list = []string{directTag}
		}
		ob["outbounds"] = list
		if def, ok := ob["default"].(string); ok && !seen[def] {
			delete(ob, "default")
		}
	}

	allOutbounds := make([]any, 0, len(baseOutbounds)+len(expandedNodes))
	validOutboundTags := map[string]bool{}
	for _, ob := range baseOutbounds {
		allOutbounds = append(allOutbounds, ob)
		if t, _ := ob["tag"].(string); t != "" {
			validOutboundTags[t] = true
		}
	}
	for _, ob := range expandedNodes {
		allOutbounds = append(allOutbounds, ob)
		if t, _ := ob["tag"].(string); t != "" {
			validOutboundTags[t] = true
		}
	}
	cfg["outbounds"] = allOutbounds
	delete(cfg, "outbound_providers")

	if len(wireguardEndpoints) > 0 {
		eps, _ := cfg["endpoints"].([]any)
		for _, ep := range wireguardEndpoints {
			eps = append(eps, ep)
			if t, _ := ep["tag"].(string); t != "" {
				validOutboundTags[t] = true
			}
		}
		cfg["endpoints"] = eps
	}

	// 3. Migrate DNS to official sing-box 1.14 typed servers & rules
	dnsServers := []map[string]any{}
	rcodeServerTags := map[string]bool{}
	fakeipServerTags := map[string]bool{}
	const hostsServerTag = "sfm-hosts"
	hasHosts := len(normalizedHosts) > 0
	if hasHosts {
		dnsServers = append(dnsServers, map[string]any{
			"tag":        hostsServerTag,
			"type":       "hosts",
			"predefined": normalizedHosts,
		})
	}

	rawDNSServers, _ := dnsMap["servers"].([]any)
	for _, it := range rawDNSServers {
		s, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := s["enabled"].(bool); ok && !en {
			continue
		}
		tag, _ := s["tag"].(string)
		if tag == "" {
			continue
		}
		if typ, ok := s["type"].(string); ok && typ != "" && s["address"] == nil {
			cs := deepCloneMap(s)
			delete(cs, "enabled")
			delete(cs, "notice")
			if det, _ := cs["detour"].(string); det == directTag {
				delete(cs, "detour")
			}
			dnsServers = append(dnsServers, cs)
			continue
		}

		addrs := toStrSlice(s["address"])
		if len(addrs) == 0 {
			continue
		}
		addr := strings.TrimSpace(addrs[0])
		if addr == "fakeip" {
			fakeipServerTags[tag] = true
			if fakeipEnabled {
				fs := map[string]any{
					"tag":  tag,
					"type": "fakeip",
				}
				if inet4Range != "" {
					fs["inet4_range"] = inet4Range
				}
				if inet6Range != "" {
					fs["inet6_range"] = inet6Range
				}
				dnsServers = append(dnsServers, fs)
			}
			continue
		}
		if strings.HasPrefix(addr, "rcode://") {
			rcodeServerTags[tag] = true
			continue
		}
		if addr == "local" {
			dnsServers = append(dnsServers, map[string]any{"tag": tag, "type": "local"})
			continue
		}

		sType := "udp"
		serverHost := addr
		serverPort := 0
		sPath := ""
		if strings.Contains(addr, "://") {
			u, err := url.Parse(addr)
			if err != nil {
				continue
			}
			proto := strings.ToLower(u.Scheme)
			if proto == "dhcp" {
				dnsServers = append(dnsServers, map[string]any{"tag": tag, "type": "dhcp"})
				continue
			}
			switch proto {
			case "https", "tls", "tcp", "udp", "quic", "h3":
				sType = proto
			}
			serverHost = u.Hostname()
			if p := u.Port(); p != "" {
				serverPort, _ = strconv.Atoi(p)
			}
			if (sType == "https" || sType == "h3") && u.Path != "" && u.Path != "/" && u.Path != "/dns-query" {
				sPath = u.Path
			}
		} else if strings.Count(addr, ":") == 1 && !strings.HasPrefix(addr, "[") {
			parts := strings.SplitN(addr, ":", 2)
			serverHost = parts[0]
			serverPort, _ = strconv.Atoi(parts[1])
		} else {
			serverHost = strings.Trim(addr, "[]")
		}

		if (sType == "udp" || sType == "tcp") && !isIPLiteral(serverHost) {
			if ips, ok := normalizedHosts[serverHost]; ok {
				for _, ip := range ips {
					if isIPLiteral(ip) {
						serverHost = ip
						break
					}
				}
			}
		}

		outS := map[string]any{"tag": tag, "type": sType, "server": serverHost}
		if serverPort > 0 {
			outS["server_port"] = serverPort
		}
		if sPath != "" {
			outS["path"] = sPath
		}
		if det, _ := s["detour"].(string); det != "" && det != directTag && validOutboundTags[det] {
			outS["detour"] = det
		}
		dnsServers = append(dnsServers, outS)
	}

	directDNSTag := ""
	for _, s := range dnsServers {
		if s["type"] == "udp" && s["detour"] == nil {
			if h, _ := s["server"].(string); isIPLiteral(h) {
				directDNSTag, _ = s["tag"].(string)
				break
			}
		}
	}
	if directDNSTag == "" {
		directDNSTag = "sfm-direct-dns"
		dnsServers = append([]map[string]any{{"tag": directDNSTag, "type": "udp", "server": "223.5.5.5"}}, dnsServers...)
	}

	validDNSTags := map[string]bool{}
	for _, s := range dnsServers {
		tag, _ := s["tag"].(string)
		validDNSTags[tag] = true
		typ, _ := s["type"].(string)
		if typ == "hosts" || typ == "fakeip" || typ == "local" || typ == "dhcp" {
			continue
		}
		if srv, _ := s["server"].(string); srv != "" && !isIPLiteral(srv) && s["domain_resolver"] == nil {
			if hasHosts && len(normalizedHosts[srv]) > 0 {
				s["domain_resolver"] = hostsServerTag
			} else {
				s["domain_resolver"] = directDNSTag
			}
		}
	}

	dnsRules := []map[string]any{}
	if !opts.IPv6 {
		// Return empty NOERROR for AAAA so apps immediately use IPv4 on IPv4-only networks
		dnsRules = append(dnsRules, map[string]any{
			"query_type": []string{"AAAA"},
			"action":     "predefined",
			"rcode":      "NOERROR",
		})
	}
	if fakeipEnabled && fakeipExclude != nil {
		ex := map[string]any{"server": directDNSTag}
		for _, k := range []string{"domain", "domain_suffix", "domain_keyword", "domain_regex", "rule_set"} {
			if v, ok := fakeipExclude[k]; ok {
				ex[k] = v
			}
		}
		if len(ex) > 1 {
			dnsRules = append(dnsRules, ex)
		}
	}

	rawDNSRules, _ := dnsMap["rules"].([]any)
	for _, it := range rawDNSRules {
		r, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := r["enabled"].(bool); ok && !en {
			continue
		}
		if _, hasOut := r["outbound"]; hasOut {
			continue
		}
		clean := deepCloneMap(r)
		for _, k := range []string{"enabled", "notice", "uuid", "fallback_rules", "allow_fallthrough", "accept_result"} {
			delete(clean, k)
		}
		srv, _ := clean["server"].(string)
		if rcodeServerTags[srv] {
			delete(clean, "server")
			delete(clean, "rewrite_ttl")
			delete(clean, "disable_cache")
			clean["action"] = "predefined"
			clean["rcode"] = "NOERROR"
			dnsRules = append(dnsRules, expandClashModes(clean)...)
			continue
		}
		if fakeipServerTags[srv] {
			if !fakeipEnabled || !validDNSTags[srv] {
				continue
			}
			if clean["query_type"] == nil {
				clean["query_type"] = []string{"A", "AAAA"}
			}
			dnsRules = append(dnsRules, expandClashModes(clean)...)
			continue
		}
		if clean["action"] != nil || validDNSTags[srv] {
			dnsRules = append(dnsRules, expandClashModes(clean)...)
		}
	}

	dnsFinal, _ := dnsMap["final"].(string)
	if !validDNSTags[dnsFinal] || fakeipServerTags[dnsFinal] || dnsFinal == hostsServerTag {
		dnsFinal = ""
		for _, s := range dnsServers {
			if s["tag"] == "proxy-nm" {
				dnsFinal = "proxy-nm"
				break
			}
		}
		if dnsFinal == "" {
			for _, s := range dnsServers {
				if s["tag"] != hostsServerTag && s["type"] != "fakeip" {
					dnsFinal, _ = s["tag"].(string)
					break
				}
			}
		}
		if dnsFinal == "" {
			dnsFinal = directDNSTag
		}
	}

	newDNS := map[string]any{
		"servers": dnsServers,
		"rules":   dnsRules,
		"final":   dnsFinal,
	}
	if rm, ok := dnsMap["reverse_mapping"]; ok {
		newDNS["reverse_mapping"] = rm
	}
	cfg["dns"] = newDNS

	// 4. Inbounds (strip deprecated sniff / sniff_override_*)
	if rawInb, ok := cfg["inbounds"].([]any); ok {
		inbounds := make([]any, 0, len(rawInb))
		pkgCfg, _ := cfg["packages_list"].(map[string]any)
		for _, it := range rawInb {
			inb, ok := it.(map[string]any)
			if !ok {
				continue
			}
			if en, ok := inb["enabled"].(bool); ok && !en {
				continue
			}
			typ, _ := inb["type"].(string)
			if platform == "win" && (typ == "redirect" || typ == "tproxy") {
				continue
			}
			if platform == "mac" && typ == "tproxy" {
				continue
			}
			clean := deepCloneMap(inb)
			for _, k := range []string{"enabled", "notice", "sniff", "sniff_override_destination", "sniff_override_rules", "domain_strategy"} {
				delete(clean, k)
			}
			// Strip IPv6 TUN address when IPv6 is disabled or physical network has no IPv6 route
			if typ == "tun" && !opts.IPv6 {
				if addrs := toStrSlice(clean["address"]); len(addrs) > 0 {
					v4Addrs := make([]string, 0, len(addrs))
					for _, a := range addrs {
						if !strings.Contains(a, ":") {
							v4Addrs = append(v4Addrs, a)
						}
					}
					if len(v4Addrs) > 0 {
						clean["address"] = v4Addrs
					}
				}
			}
			// Inject Android package whitelist/blacklist onto tun inbound
			if typ == "tun" && platform == "android" && pkgCfg != nil {
				mode, _ := pkgCfg["mode"].(string)
				if mode == "white" {
					if wl := toStrSlice(pkgCfg["white"]); len(wl) > 0 {
						clean["include_package"] = wl
					}
				} else {
					if bl := toStrSlice(pkgCfg["black"]); len(bl) > 0 {
						clean["exclude_package"] = bl
					}
				}
			}
			inbounds = append(inbounds, clean)
		}
		cfg["inbounds"] = inbounds
	}

	// 5. Route (Rule Actions, remote rule_set path strip, default_domain_resolver)
	if routeMap, ok := cfg["route"].(map[string]any); ok {
		for _, k := range []string{"notice", "concurrent_dial", "geoip", "geosite", "ip_rules"} {
			delete(routeMap, k)
		}
		if platform == "win" || platform == "mac" {
			delete(routeMap, "default_mark")
		}
		resolveStrategy := "prefer_ipv4"
		if !opts.IPv6 {
			resolveStrategy = "ipv4_only"
		}
		routeMap["default_domain_resolver"] = map[string]any{
			"server":   directDNSTag,
			"strategy": resolveStrategy,
		}

		if rawRS, ok := routeMap["rule_set"].([]any); ok {
			rsOut := make([]any, 0, len(rawRS))
			for _, it := range rawRS {
				rs, ok := it.(map[string]any)
				if !ok {
					continue
				}
				if en, ok := rs["enabled"].(bool); ok && !en {
					continue
				}
				clean := deepCloneMap(rs)
				delete(clean, "enabled")
				delete(clean, "notice")
				if clean["type"] == "remote" {
					delete(clean, "path")
					if u, ok := clean["url"].(string); ok {
						clean["url"] = migrateLegacyRuleSetURL(u)
					}
					if det, ok := clean["download_detour"].(string); ok {
						delete(clean, "download_detour")
						if det != "" && det != directTag && validOutboundTags[det] {
							if _, hasHC := clean["http_client"]; !hasHC {
								clean["http_client"] = map[string]any{"detour": det}
							}
						}
					}
				}
				rsOut = append(rsOut, clean)
			}
			routeMap["rule_set"] = rsOut
		}

		var cleanNested func(map[string]any) map[string]any
		cleanNested = func(r map[string]any) map[string]any {
			c := deepCloneMap(r)
			delete(c, "enabled")
			delete(c, "notice")
			delete(c, "uuid")
			if platform != "android" {
				delete(c, "package_name")
			}
			if sub, ok := c["rules"].([]any); ok {
				newSub := make([]any, 0, len(sub))
				for _, x := range sub {
					if xm, ok := x.(map[string]any); ok {
						if en, ok := xm["enabled"].(bool); ok && !en {
							continue
						}
						newSub = append(newSub, cleanNested(xm))
					}
				}
				c["rules"] = newSub
			}
			return c
		}

		routeRules := []map[string]any{{"action": "sniff"}}
		rawRR, _ := routeMap["rules"].([]any)
		for _, it := range rawRR {
			r, ok := it.(map[string]any)
			if !ok {
				continue
			}
			if en, ok := r["enabled"].(bool); ok && !en {
				continue
			}
			clean := cleanNested(r)
			if outTag, _ := clean["outbound"].(string); outTag != "" {
				if dnsOutTags[outTag] {
					delete(clean, "outbound")
					clean["action"] = "hijack-dns"
				} else if blockOutTags[outTag] {
					delete(clean, "outbound")
					clean["action"] = "reject"
				} else if !validOutboundTags[outTag] {
					clean["outbound"] = directTag
				}
			}
			if fip, ok := clean["fake_ip"].(bool); ok && fip {
				delete(clean, "fake_ip")
				cidrs := []string{}
				if inet4Range != "" {
					cidrs = append(cidrs, inet4Range)
				}
				if inet6Range != "" {
					cidrs = append(cidrs, inet6Range)
				}
				if len(cidrs) > 0 {
					clean["ip_cidr"] = cidrs
				} else {
					continue
				}
			}
			routeRules = append(routeRules, expandClashModes(clean)...)
		}
		routeMap["rules"] = routeRules

		if fin, _ := routeMap["final"].(string); fin == "" || !validOutboundTags[fin] {
			routeMap["final"] = directTag
		}
	}

	// 6. Log, NTP, Experimental cleanup
	if logMap, ok := cfg["log"].(map[string]any); ok {
		delete(logMap, "notice")
	}
	if ntpMap, ok := cfg["ntp"].(map[string]any); ok {
		delete(ntpMap, "notice")
	}
	if expMap, ok := cfg["experimental"].(map[string]any); ok {
		delete(expMap, "notice")
		if ca, ok := expMap["clash_api"].(map[string]any); ok {
			delete(ca, "notice")
		}
		if va, ok := expMap["v2ray_api"].(map[string]any); ok {
			delete(va, "notice")
		}
		if cf, ok := expMap["cache_file"].(map[string]any); ok && fakeipEnabled {
			cf["store_fakeip"] = true
		}
	}

	delete(cfg, "packages_list")
	delete(cfg, "rule_providers")

	provTagLists := make(map[string][]string, len(providerNodesMap))
	for provName, nodes := range providerNodesMap {
		tags := make([]string, 0, len(nodes))
		for _, n := range nodes {
			tags = append(tags, n.Tag)
		}
		provTagLists[provName] = tags
	}
	return cfg, provTagLists
}
