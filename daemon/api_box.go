package main

import (
	"fmt"
	"net/http"
	"strings"
)

func (a *App) handleSaveError(w http.ResponseWriter, label string, err error) {
	a.logErr(label + "：" + err.Error())
	writeText(w, http.StatusInternalServerError, label+"："+err.Error()+" 喵")
}

func (a *App) handleBoxLog(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		lm, _ := a.baseCfg["log"].(map[string]any)
		cp := deepCloneMap(lm)
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)
	case http.MethodPut:
		var body map[string]any
		if err := readJSONBody(r, 1<<20, &body); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		if asStr(body["notice"]) == "" {
			delete(body, "notice")
		}
		a.mu.Lock()
		a.baseCfg["log"] = body
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxNtp(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		nm, _ := a.baseCfg["ntp"].(map[string]any)
		cp := deepCloneMap(nm)
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)
	case http.MethodPut:
		var body map[string]any
		if err := readJSONBody(r, 1<<20, &body); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		if asStr(body["notice"]) == "" {
			delete(body, "notice")
		}
		a.mu.Lock()
		if len(body) == 1 && body["enabled"] == false {
			delete(a.baseCfg, "ntp")
		} else {
			a.baseCfg["ntp"] = body
		}
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) ensureDNSMapLocked() map[string]any {
	dm, _ := a.baseCfg["dns"].(map[string]any)
	if dm == nil {
		dm = map[string]any{"servers": []any{}, "rules": []any{}}
		a.baseCfg["dns"] = dm
	}
	return dm
}

func (a *App) handleBoxDNS(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		dm, _ := a.baseCfg["dns"].(map[string]any)
		cp := deepCloneMap(dm)
		delete(cp, "servers")
		delete(cp, "rules")
		delete(cp, "fakeip")
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)
	case http.MethodPatch:
		var body map[string]any
		if err := readJSONBody(r, 1<<20, &body); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		for k, v := range body {
			if k == "servers" || k == "rules" || k == "fakeip" || k == "hosts" {
				continue
			}
			if k == "strategy" && asStr(v) == "as_is" {
				delete(dm, k)
				continue
			}
			if s, ok := v.(string); ok && s == "" {
				delete(dm, k)
				continue
			}
			if b, ok := v.(bool); ok && !b {
				delete(dm, k)
				continue
			}
			dm[k] = v
		}
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxDNSFakeIP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		dm, _ := a.baseCfg["dns"].(map[string]any)
		fm, _ := dm["fakeip"].(map[string]any)
		cp := deepCloneMap(fm)
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)
	case http.MethodPut:
		var body map[string]any
		if err := readJSONBody(r, 1<<20, &body); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		for _, k := range []string{"inet4_range", "inet6_range", "notice"} {
			if s, ok := body[k].(string); ok && s == "" {
				delete(body, k)
			}
		}
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		if body["enabled"] == false {
			delete(dm, "fakeip")
		} else {
			dm["fakeip"] = body
		}
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxDNSHosts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		dm, _ := a.baseCfg["dns"].(map[string]any)
		hm, _ := dm["hosts"].(map[string]any)
		cp := deepCloneMap(hm)
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)
	case http.MethodPut:
		var body map[string]any
		if err := readJSONBody(r, 2<<20, &body); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		dm["hosts"] = body
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxDNSServers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		dm, _ := a.baseCfg["dns"].(map[string]any)
		srvs, _ := dm["servers"].([]any)
		out := make([]map[string]any, 0, len(srvs))
		for _, it := range srvs {
			if m, ok := it.(map[string]any); ok {
				out = append(out, pickNonNil(m, "enabled", "tag", "address"))
			}
		}
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, out)

	case http.MethodPatch:
		var body struct {
			Order []string `json:"order"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || len(body.Order) == 0 {
			writeText(w, http.StatusInternalServerError, "order 缺少内容 喵")
			return
		}
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		srvs, _ := dm["servers"].([]any)
		byTag := map[string]map[string]any{}
		for _, it := range srvs {
			if m, ok := it.(map[string]any); ok {
				byTag[asStr(m["tag"])] = m
			}
		}
		if len(body.Order) != len(byTag) {
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "order 内容不全 喵")
			return
		}
		reordered := make([]any, 0, len(body.Order))
		seen := map[string]bool{}
		for _, tag := range body.Order {
			m, ok := byTag[tag]
			if !ok || seen[tag] {
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, "order 内容不合法 喵")
				return
			}
			seen[tag] = true
			reordered = append(reordered, m)
		}
		dm["servers"] = reordered
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case http.MethodPut:
		var body struct {
			Type   string         `json:"type"`
			ID     any            `json:"id"`
			Server map[string]any `json:"server"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || body.Server == nil || asStr(body.Server["tag"]) == "" {
			writeText(w, http.StatusInternalServerError, "server 缺少 tag 喵")
			return
		}
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		srvs, _ := dm["servers"].([]any)
		newTag := asStr(body.Server["tag"])
		switch body.Type {
		case "add":
			for _, it := range srvs {
				if m, ok := it.(map[string]any); ok && asStr(m["tag"]) == newTag {
					a.mu.Unlock()
					writeText(w, http.StatusInternalServerError, "DNS 服务器名称重复 喵")
					return
				}
			}
			srvs = append(srvs, body.Server)
		case "edit":
			idx, ok := parseIndexParam(fmt.Sprint(body.ID), len(srvs))
			if !ok {
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, "ID 不合法 喵")
				return
			}
			oldMap, _ := srvs[idx].(map[string]any)
			oldTag := asStr(oldMap["tag"])
			if oldTag != newTag {
				for i, it := range srvs {
					if i != idx {
						if m, ok := it.(map[string]any); ok && asStr(m["tag"]) == newTag {
							a.mu.Unlock()
							writeText(w, http.StatusInternalServerError, "DNS 服务器名称重复 喵")
							return
						}
					}
				}
			}
			srvs[idx] = body.Server
			if oldTag != newTag {
				if rules, ok := dm["rules"].([]any); ok {
					for _, rit := range rules {
						if rm, ok := rit.(map[string]any); ok && asStr(rm["server"]) == oldTag {
							rm["server"] = newTag
						}
					}
				}
				if asStr(dm["final"]) == oldTag {
					dm["final"] = newTag
				}
			}
		default:
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "type 不合法 喵")
			return
		}
		dm["servers"] = srvs
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxDNSServerByID(w http.ResponseWriter, r *http.Request, idStr string) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		dm, _ := a.baseCfg["dns"].(map[string]any)
		srvs, _ := dm["servers"].([]any)
		idx, ok := parseIndexParam(idStr, len(srvs))
		if !ok {
			a.mu.RUnlock()
			writeText(w, http.StatusInternalServerError, "ID 不合法")
			return
		}
		srvMap, _ := srvs[idx].(map[string]any)
		cp := deepCloneMap(srvMap)
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)

	case http.MethodDelete:
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		srvs, _ := dm["servers"].([]any)
		idx, ok := parseIndexParam(idStr, len(srvs))
		if !ok {
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "ID 不合法")
			return
		}
		delMap, _ := srvs[idx].(map[string]any)
		delTag := asStr(delMap["tag"])
		srvs = append(srvs[:idx], srvs[idx+1:]...)
		dm["servers"] = srvs

		fallbackTag := ""
		for _, it := range srvs {
			if m, ok := it.(map[string]any); ok && m["enabled"] != false && asStr(m["address"]) != "fakeip" {
				fallbackTag = asStr(m["tag"])
				break
			}
		}
		if fallbackTag != "" {
			if rules, ok := dm["rules"].([]any); ok {
				for _, rit := range rules {
					rm, ok := rit.(map[string]any)
					if !ok {
						continue
					}
					if asStr(rm["server"]) == delTag {
						rm["server"] = fallbackTag
					}
					if fbs, ok := rm["fallback_rules"].([]any); ok {
						for _, fbit := range fbs {
							if fbm, ok := fbit.(map[string]any); ok && asStr(fbm["server"]) == delTag {
								fbm["server"] = fallbackTag
							}
						}
					}
				}
			}
			if asStr(dm["final"]) == delTag {
				dm["final"] = fallbackTag
			}
		}
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "删除 DNS 服务器后保存配置失败", err)
			return
		}
		writeText(w, http.StatusOK, "删除成功 喵")

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxDNSRules(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		dm, _ := a.baseCfg["dns"].(map[string]any)
		rules, _ := dm["rules"].([]any)
		if rules == nil {
			rules = []any{}
		}
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, rules)
	case http.MethodPatch:
		var body struct {
			Order []string `json:"order"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || len(body.Order) == 0 {
			writeText(w, http.StatusInternalServerError, "order 缺少内容 喵")
			return
		}
		a.mu.Lock()
		dm := a.ensureDNSMapLocked()
		rules, _ := dm["rules"].([]any)
		byUUID := map[string]map[string]any{}
		for _, it := range rules {
			if m, ok := it.(map[string]any); ok {
				byUUID[asStr(m["uuid"])] = m
			}
		}
		reordered := make([]any, 0, len(body.Order))
		for _, id := range body.Order {
			if m, ok := byUUID[id]; ok {
				reordered = append(reordered, m)
			}
		}
		var saveErr error
		if len(reordered) == len(rules) {
			dm["rules"] = reordered
			saveErr = a.SaveBaseConfigLocked()
		}
		a.mu.Unlock()
		if saveErr != nil {
			a.handleSaveError(w, "保存 DNS 规则顺序失败", saveErr)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxInbounds(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		inbs, _ := a.baseCfg["inbounds"].([]any)
		if inbs == nil {
			inbs = []any{}
		}
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, inbs)
	case http.MethodPatch:
		var body struct {
			Order []string `json:"order"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || len(body.Order) == 0 {
			writeText(w, http.StatusInternalServerError, "order 缺少内容 喵")
			return
		}
		a.mu.Lock()
		inbs, _ := a.baseCfg["inbounds"].([]any)
		byTag := map[string]map[string]any{}
		for _, it := range inbs {
			if m, ok := it.(map[string]any); ok {
				byTag[asStr(m["tag"])] = m
			}
		}
		var saveErr error
		if len(body.Order) == len(byTag) {
			reordered := make([]any, 0, len(body.Order))
			for _, tag := range body.Order {
				if m, ok := byTag[tag]; ok {
					reordered = append(reordered, m)
				}
			}
			if len(reordered) == len(inbs) {
				a.baseCfg["inbounds"] = reordered
				saveErr = a.SaveBaseConfigLocked()
			}
		}
		a.mu.Unlock()
		if saveErr != nil {
			a.handleSaveError(w, "保存入站顺序失败", saveErr)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func renameOutboundRefsLocked(baseCfg map[string]any, groups []any, oldTag, newTag string) {
	// Update references in other selector/urltest groups
	for _, it := range groups {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if obs, ok := m["outbounds"].([]any); ok {
			for i, x := range obs {
				if asStr(x) == oldTag {
					obs[i] = newTag
				}
			}
		}
		if asStr(m["default"]) == oldTag {
			m["default"] = newTag
		}
	}
	// Update route.final, route.rules (recursive), and rule_set download_detour
	var walkRules func([]any)
	walkRules = func(rules []any) {
		for _, rit := range rules {
			rm, ok := rit.(map[string]any)
			if !ok {
				continue
			}
			if asStr(rm["outbound"]) == oldTag {
				rm["outbound"] = newTag
			}
			if sub, ok := rm["rules"].([]any); ok {
				walkRules(sub)
			}
		}
	}
	if rm, ok := baseCfg["route"].(map[string]any); ok {
		if asStr(rm["final"]) == oldTag {
			rm["final"] = newTag
		}
		if rules, ok := rm["rules"].([]any); ok {
			walkRules(rules)
		}
		if rsList, ok := rm["rule_set"].([]any); ok {
			for _, it := range rsList {
				if rs, ok := it.(map[string]any); ok && asStr(rs["download_detour"]) == oldTag {
					rs["download_detour"] = newTag
				}
			}
		}
	}
	// Update dns.servers[].detour
	if dm, ok := baseCfg["dns"].(map[string]any); ok {
		if srvs, ok := dm["servers"].([]any); ok {
			for _, it := range srvs {
				if s, ok := it.(map[string]any); ok && asStr(s["detour"]) == oldTag {
					s["detour"] = newTag
				}
			}
		}
	}
}

func splitOutbounds(all []any) (fixed []any, groups []any) {
	for _, it := range all {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		t := asStr(m["type"])
		if t == "selector" || t == "urltest" {
			groups = append(groups, m)
		} else {
			fixed = append(fixed, m)
		}
	}
	return fixed, groups
}

func (a *App) handleBoxOutbounds(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		all, _ := a.baseCfg["outbounds"].([]any)
		_, groups := splitOutbounds(all)
		out := make([]map[string]any, 0, len(groups))
		for _, it := range groups {
			m := it.(map[string]any)
			out = append(out, pickNonNil(m, "enabled", "tag", "type", "loop"))
		}
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, out)

	case http.MethodPatch:
		var body struct {
			Order []string `json:"order"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || len(body.Order) == 0 {
			writeText(w, http.StatusInternalServerError, "order 缺少内容 喵")
			return
		}
		a.mu.Lock()
		all, _ := a.baseCfg["outbounds"].([]any)
		fixed, groups := splitOutbounds(all)
		byTag := map[string]map[string]any{}
		for _, it := range groups {
			m := it.(map[string]any)
			byTag[asStr(m["tag"])] = m
		}
		if len(body.Order) != len(byTag) {
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "order 内容不全 喵")
			return
		}
		reordered := make([]any, 0, len(body.Order))
		seen := map[string]bool{}
		for _, tag := range body.Order {
			m, ok := byTag[tag]
			if !ok || seen[tag] {
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, "order 内容不合法 喵")
				return
			}
			seen[tag] = true
			reordered = append(reordered, m)
		}
		a.baseCfg["outbounds"] = append(fixed, reordered...)
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	case http.MethodPut:
		var body struct {
			Type     string         `json:"type"`
			ID       any            `json:"id"`
			Outbound map[string]any `json:"outbound"`
		}
		if err := readJSONBody(r, 2<<20, &body); err != nil || body.Outbound == nil {
			writeText(w, http.StatusInternalServerError, "缺少 outbound 喵")
			return
		}
		tag := asStr(body.Outbound["tag"])
		ot := asStr(body.Outbound["type"])
		if tag == "" || strings.ContainsAny(tag, "#/?") || (ot != "selector" && ot != "urltest") {
			writeText(w, http.StatusInternalServerError, "outbound 不合法 喵")
			return
		}
		a.mu.Lock()
		all, _ := a.baseCfg["outbounds"].([]any)
		fixed, groups := splitOutbounds(all)
		switch body.Type {
		case "add":
			for _, it := range all {
				if m, ok := it.(map[string]any); ok && asStr(m["tag"]) == tag {
					a.mu.Unlock()
					writeText(w, http.StatusInternalServerError, "出站名称重复 喵")
					return
				}
			}
			groups = append(groups, body.Outbound)
		case "edit":
			idx, ok := parseIndexParam(fmt.Sprint(body.ID), len(groups))
			if !ok {
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, "ID 不合法 喵")
				return
			}
			oldMap, _ := groups[idx].(map[string]any)
			oldTag := asStr(oldMap["tag"])
			if oldTag != tag {
				for _, it := range fixed {
					if m, ok := it.(map[string]any); ok && asStr(m["tag"]) == tag {
						a.mu.Unlock()
						writeText(w, http.StatusInternalServerError, "出站名称重复 喵")
						return
					}
				}
				for i, it := range groups {
					if i != idx {
						if m, ok := it.(map[string]any); ok && asStr(m["tag"]) == tag {
							a.mu.Unlock()
							writeText(w, http.StatusInternalServerError, "出站名称重复 喵")
							return
						}
					}
				}
			}
			groups[idx] = body.Outbound
			if oldTag != tag {
				renameOutboundRefsLocked(a.baseCfg, groups, oldTag, tag)
			}
		default:
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "type 不合法 喵")
			return
		}
		a.baseCfg["outbounds"] = append(fixed, groups...)
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxOutboundByID(w http.ResponseWriter, r *http.Request, idStr string) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		all, _ := a.baseCfg["outbounds"].([]any)
		_, groups := splitOutbounds(all)
		idx, ok := parseIndexParam(idStr, len(groups))
		if !ok {
			a.mu.RUnlock()
			writeText(w, http.StatusInternalServerError, "ID 不合法")
			return
		}
		grpMap, _ := groups[idx].(map[string]any)
		cp := deepCloneMap(grpMap)
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)

	case http.MethodDelete:
		a.mu.Lock()
		all, _ := a.baseCfg["outbounds"].([]any)
		fixed, groups := splitOutbounds(all)
		idx, ok := parseIndexParam(idStr, len(groups))
		if !ok {
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "ID 不合法 喵")
			return
		}
		groups = append(groups[:idx], groups[idx+1:]...)
		a.baseCfg["outbounds"] = append(fixed, groups...)
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "删除出站后保存配置失败", err)
			return
		}
		writeText(w, http.StatusOK, "删除成功 喵")

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxRoute(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		rm, _ := a.baseCfg["route"].(map[string]any)
		cp := deepCloneMap(rm)
		delete(cp, "rules")
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, cp)
	case http.MethodPatch:
		var body map[string]any
		if err := readJSONBody(r, 1<<20, &body); err != nil {
			writeText(w, http.StatusInternalServerError, "请求体类型不合法 喵")
			return
		}
		a.mu.Lock()
		rm, _ := a.baseCfg["route"].(map[string]any)
		if rm == nil {
			rm = map[string]any{}
			a.baseCfg["route"] = rm
		}
		for k, v := range body {
			if k != "rules" {
				rm[k] = v
			}
		}
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存配置失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleBoxRouteRules(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	rm, _ := a.baseCfg["route"].(map[string]any)
	rules, _ := rm["rules"].([]any)
	if rules == nil {
		rules = []any{}
	}
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, rules)
}

func (a *App) handleBoxExp(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	exp, _ := a.baseCfg["experimental"].(map[string]any)
	_, hasClash := exp["clash_api"]
	_, hasV2 := exp["v2ray_api"]
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"clashApi": hasClash,
		"v2rayApi": hasV2,
	})
}

func (a *App) handleBoxExpClash(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	exp, _ := a.baseCfg["experimental"].(map[string]any)
	ca, _ := exp["clash_api"].(map[string]any)
	a.mu.RUnlock()
	if len(ca) > 0 {
		cp := deepCloneMap(ca)
		cp["enabled"] = true
		writeJSON(w, http.StatusOK, cp)
	} else {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
	}
}

func (a *App) handleBoxExpV2ray(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	exp, _ := a.baseCfg["experimental"].(map[string]any)
	va, _ := exp["v2ray_api"].(map[string]any)
	a.mu.RUnlock()
	if len(va) > 0 {
		cp := deepCloneMap(va)
		cp["enabled"] = true
		writeJSON(w, http.StatusOK, cp)
	} else {
		writeJSON(w, http.StatusOK, map[string]any{"enabled": false})
	}
}

func (a *App) handleBoxClashModes(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defMode := "Rule"
	if exp, ok := a.baseCfg["experimental"].(map[string]any); ok {
		if ca, ok := exp["clash_api"].(map[string]any); ok {
			if dm := asStr(ca["default_mode"]); dm != "" {
				defMode = dm
			}
		}
	}
	seen := map[string]bool{defMode: true}
	modes := []string{defMode}
	addModes := func(rules []any) {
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
	if dm, ok := a.baseCfg["dns"].(map[string]any); ok {
		if rules, ok := dm["rules"].([]any); ok {
			addModes(rules)
		}
	}
	if rm, ok := a.baseCfg["route"].(map[string]any); ok {
		if rules, ok := rm["rules"].([]any); ok {
			addModes(rules)
		}
	}
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, modes)
}

func (a *App) handleBoxConfigRefresh(w http.ResponseWriter, r *http.Request) {
	if err := a.LoadBaseConfig(); err != nil {
		writeText(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
