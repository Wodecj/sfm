package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type orderedEntry struct {
	Key string
	Val any
}

// orderedJSONMap marshals a JSON object while strictly preserving slice insertion order
// (Go's encoding/json sorts map[string]any keys alphabetically, which broke panel group order).
type orderedJSONMap []orderedEntry

func (m orderedJSONMap) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteByte('{')
	for i, e := range m {
		if i > 0 {
			buf.WriteByte(',')
		}
		kb, err := json.Marshal(e.Key)
		if err != nil {
			return nil, err
		}
		vb, err := json.Marshal(e.Val)
		if err != nil {
			return nil, err
		}
		buf.Write(kb)
		buf.WriteByte(':')
		buf.Write(vb)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// pickNonNil copies only present, non-nil keys from src so Go's JSON encoder omits
// missing fields instead of emitting `null` (which breaks JS destructuring defaults like `{ enabled = true }`).
func pickNonNil(src map[string]any, keys ...string) map[string]any {
	out := make(map[string]any, len(keys))
	for _, k := range keys {
		if v, ok := src[k]; ok && v != nil {
			out[k] = v
		}
	}
	return out
}

func parseIndexParam(raw string, length int) (int, bool) {
	idx, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || idx < 0 || idx >= length {
		return -1, false
	}
	return idx, true
}

func (a *App) getProvidersSliceReadOnly() []any {
	list, _ := a.baseCfg["outbound_providers"].([]any)
	return list
}

func (a *App) getProvidersSliceLocked() []any {
	list, _ := a.baseCfg["outbound_providers"].([]any)
	if list == nil {
		list = []any{}
		a.baseCfg["outbound_providers"] = list
	}
	return list
}

func (a *App) handleSubsList(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		list := a.getProvidersSliceReadOnly()
		out := make([]map[string]any, 0, len(list))
		for _, it := range list {
			if m, ok := it.(map[string]any); ok {
				out = append(out, pickNonNil(m, "name", "type", "enabled"))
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
		list := a.getProvidersSliceLocked()
		byName := map[string]map[string]any{}
		for _, it := range list {
			if m, ok := it.(map[string]any); ok {
				byName[asStr(m["name"])] = m
			}
		}
		if len(body.Order) != len(byName) {
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "order 内容不全 喵")
			return
		}
		reordered := make([]any, 0, len(body.Order))
		seen := map[string]bool{}
		for _, name := range body.Order {
			m, ok := byName[name]
			if !ok || seen[name] {
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, "order 内容不合法 喵")
				return
			}
			seen[name] = true
			reordered = append(reordered, m)
		}
		a.baseCfg["outbound_providers"] = reordered
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存出站提供者顺序失败", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleSubsListByID(w http.ResponseWriter, r *http.Request, idStr string) {
	a.mu.RLock()
	list := a.getProvidersSliceReadOnly()
	idx, ok := parseIndexParam(idStr, len(list))
	if !ok {
		a.mu.RUnlock()
		writeText(w, http.StatusInternalServerError, "ID 不合法 喵")
		return
	}
	item, _ := list[idx].(map[string]any)
	cp := deepCloneMap(item)
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, cp)
}

func (a *App) handleSubsPut(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Type     string         `json:"type"`
		ID       any            `json:"id"`
		Provider map[string]any `json:"provider"`
	}
	if err := readJSONBody(r, 2<<20, &body); err != nil || body.Type == "" || body.Provider == nil {
		writeText(w, http.StatusInternalServerError, "缺少 type 或 provider 喵")
		return
	}
	name := asStr(body.Provider["name"])
	pType := asStr(body.Provider["type"])
	if name == "" || strings.ContainsAny(name, "#/\\?") || strings.Contains(name, "..") {
		writeText(w, http.StatusInternalServerError, "出站提供者名称不合法 喵")
		return
	}

	var shouldFetch bool
	var fetchProv map[string]any

	a.mu.Lock()
	list := a.getProvidersSliceLocked()
	switch body.Type {
	case "add":
		for _, it := range list {
			if m, ok := it.(map[string]any); ok && asStr(m["name"]) == name {
				a.mu.Unlock()
				writeText(w, http.StatusInternalServerError, "出站提供者名称重复 喵")
				return
			}
		}
		list = append(list, body.Provider)
		a.baseCfg["outbound_providers"] = list
		if pType == "local" {
			_ = os.MkdirAll(a.pathFileProviders(), 0o755)
			fp := filepath.Join(a.pathFileProviders(), name+".yaml")
			if _, err := os.Stat(fp); os.IsNotExist(err) {
				_ = os.WriteFile(fp, nil, 0o644)
			}
		} else if pType == "remote" {
			shouldFetch = true
			fetchProv = body.Provider
		}
		err := a.SaveBaseConfigLocked()
		newIdx := len(list) - 1
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "添加出站提供者后保存配置失败", err)
			return
		}

		if shouldFetch {
			go func(p map[string]any) {
				if err := a.UpdateProvider(p); err != nil {
					a.logErr(err.Error())
				} else {
					a.mu.Lock()
					if err := a.SaveBaseConfigLocked(); err != nil {
						a.logErr("保存订阅元数据失败：" + err.Error())
					}
					a.mu.Unlock()
				}
			}(fetchProv)
		}
		writeJSON(w, http.StatusCreated, newIdx)

	case "edit":
		idx, ok := parseIndexParam(fmt.Sprint(body.ID), len(list))
		if !ok {
			a.mu.Unlock()
			writeText(w, http.StatusInternalServerError, "ID 不合法 喵")
			return
		}
		old, _ := list[idx].(map[string]any)
		oldName := asStr(old["name"])
		if oldName != name {
			for i, it := range list {
				if i != idx {
					if m, ok := it.(map[string]any); ok && asStr(m["name"]) == name {
						a.mu.Unlock()
						writeText(w, http.StatusInternalServerError, "出站提供者名称重复 喵")
						return
					}
				}
			}
		}
		if asStr(old["type"]) == "remote" && pType == "remote" && asStr(old["subLink"]) == asStr(body.Provider["subLink"]) {
			if body.Provider["timeStamp"] == nil && old["timeStamp"] != nil {
				body.Provider["timeStamp"] = old["timeStamp"]
			}
		}
		if asStr(old["subLink"]) != asStr(body.Provider["subLink"]) || asStr(old["userAgent"]) != asStr(body.Provider["userAgent"]) {
			shouldFetch = (pType == "remote")
			fetchProv = body.Provider
		}
		list[idx] = body.Provider
		a.baseCfg["outbound_providers"] = list

		if oldName != name {
			// Update selector/urltest references
			if obs, ok := a.baseCfg["outbounds"].([]any); ok {
				for _, it := range obs {
					if ob, ok := it.(map[string]any); ok {
						if ps, ok := ob["providers"].([]any); ok {
							for j, p := range ps {
								if asStr(p) == oldName {
									ps[j] = name
								}
							}
						}
					}
				}
			}
			if asStr(old["type"]) == "local" {
				_ = os.Rename(filepath.Join(a.pathFileProviders(), oldName+".yaml"), filepath.Join(a.pathFileProviders(), name+".yaml"))
			}
			_ = os.Rename(filepath.Join(a.pathProxyProviders(), oldName+".json"), filepath.Join(a.pathProxyProviders(), name+".json"))
		}
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "编辑出站提供者后保存配置失败", err)
			return
		}

		if shouldFetch {
			go func(p map[string]any) {
				if err := a.UpdateProvider(p); err != nil {
					a.logErr(err.Error())
				} else {
					a.mu.Lock()
					if err := a.SaveBaseConfigLocked(); err != nil {
						a.logErr("保存订阅元数据失败：" + err.Error())
					}
					a.mu.Unlock()
				}
			}(fetchProv)
		}
		w.WriteHeader(http.StatusNoContent)

	default:
		a.mu.Unlock()
		writeText(w, http.StatusInternalServerError, "type 不合法 喵")
	}
}

func (a *App) handleSubsDelete(w http.ResponseWriter, r *http.Request, idStr string) {
	a.mu.Lock()
	list := a.getProvidersSliceLocked()
	idx, ok := parseIndexParam(idStr, len(list))
	if !ok {
		a.mu.Unlock()
		writeText(w, http.StatusInternalServerError, "ID 不合法 喵")
		return
	}
	removed, _ := list[idx].(map[string]any)
	remName := asStr(removed["name"])
	list = append(list[:idx], list[idx+1:]...)
	a.baseCfg["outbound_providers"] = list

	if obs, ok := a.baseCfg["outbounds"].([]any); ok {
		for _, it := range obs {
			if ob, ok := it.(map[string]any); ok {
				if ps, ok := ob["providers"].([]any); ok {
					filtered := make([]any, 0, len(ps))
					for _, p := range ps {
						if asStr(p) != remName {
							filtered = append(filtered, p)
						}
					}
					ob["providers"] = filtered
				}
			}
		}
	}
	err := a.SaveBaseConfigLocked()
	a.mu.Unlock()
	if err != nil {
		a.handleSaveError(w, "删除出站提供者后保存配置失败", err)
		return
	}

	// Clean up orphaned cached provider files
	_ = os.Remove(filepath.Join(a.pathProxyProviders(), remName+".json"))
	if asStr(removed["type"]) == "local" {
		_ = os.Remove(filepath.Join(a.pathFileProviders(), remName+".yaml"))
	}
	a.logInfo("出站提供者删除成功")
	writeText(w, http.StatusOK, "好了 喵")
}

func (a *App) handleSubsInfos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		a.mu.RLock()
		list := a.getProvidersSliceReadOnly()
		providers := make([]map[string]any, 0, len(list))
		for _, it := range list {
			m, ok := it.(map[string]any)
			if !ok {
				continue
			}
			if asStr(m["type"]) == "remote" {
				providers = append(providers, pickNonNil(m, "name", "enabled", "type", "subInfo", "timeStamp"))
			} else {
				providers = append(providers, pickNonNil(m, "name", "enabled", "type"))
			}
		}
		outbounds := []map[string]any{}
		incSet, portSet := map[string]bool{}, map[string]bool{}
		includes, ports := []string{}, []string{}
		if obs, ok := a.baseCfg["outbounds"].([]any); ok {
			for _, it := range obs {
				ob, ok := it.(map[string]any)
				if !ok {
					continue
				}
				outbounds = append(outbounds, pickNonNil(ob, "enabled", "tag", "type", "loop"))
				if arr, ok := ob["includes"].([]any); ok {
					for _, x := range arr {
						s := asStr(x)
						if s != "" && !incSet[s] {
							incSet[s] = true
							includes = append(includes, s)
						}
					}
				}
				if arr, ok := ob["ports"].([]any); ok {
					for _, x := range arr {
						s := asStr(x)
						if s != "" && !portSet[s] {
							portSet[s] = true
							ports = append(ports, s)
						}
					}
				}
			}
		}
		a.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"providers": providers,
			"outbounds": outbounds,
			"includes":  includes,
			"ports":     ports,
		})

	case http.MethodPost:
		var body struct {
			Name string `json:"name"`
		}
		if err := readJSONBody(r, 1<<20, &body); err != nil || body.Name == "" {
			writeText(w, http.StatusInternalServerError, "Name Request 喵")
			return
		}
		if body.Name == "all" {
			a.UpdateAllProviders()
			writeText(w, http.StatusOK, "好了 喵")
			return
		}
		a.mu.RLock()
		list := a.getProvidersSliceReadOnly()
		var target map[string]any
		for _, it := range list {
			if m, ok := it.(map[string]any); ok && asStr(m["name"]) == body.Name {
				target = m
				break
			}
		}
		a.mu.RUnlock()
		if target == nil {
			writeText(w, http.StatusInternalServerError, "name 不合法 喵")
			return
		}
		if err := a.UpdateProvider(target); err != nil {
			a.logErr(fmt.Sprintf("更新订阅 %s 失败：%v", body.Name, err))
			writeText(w, http.StatusInternalServerError, "拉取失败，原因是："+err.Error()+" 喵")
			return
		}
		a.mu.Lock()
		err := a.SaveBaseConfigLocked()
		a.mu.Unlock()
		if err != nil {
			a.handleSaveError(w, "保存订阅元数据失败", err)
			return
		}
		writeText(w, http.StatusOK, "好了 喵")

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleCtx(w http.ResponseWriter, r *http.Request, idStr string) {
	a.mu.RLock()
	list := a.getProvidersSliceReadOnly()
	idx, ok := parseIndexParam(idStr, len(list))
	if !ok {
		a.mu.RUnlock()
		writeText(w, http.StatusInternalServerError, "ID 不合法")
		return
	}
	item, _ := list[idx].(map[string]any)
	name := asStr(item["name"])
	typ := asStr(item["type"])
	a.mu.RUnlock()

	if typ != "local" {
		writeText(w, http.StatusInternalServerError, "出站提供者类型不合法")
		return
	}
	fp := filepath.Join(a.pathFileProviders(), name+".yaml")

	switch r.Method {
	case http.MethodGet:
		b, err := os.ReadFile(fp)
		if err != nil {
			writeText(w, http.StatusInternalServerError, "本地文件读取失败："+err.Error())
			return
		}
		writeText(w, http.StatusOK, string(b))
	case http.MethodPut:
		var body struct {
			Context *string `json:"context"`
		}
		if err := readJSONBody(r, 8<<20, &body); err != nil || body.Context == nil {
			writeText(w, http.StatusInternalServerError, "缺少 context")
			return
		}
		if err := writeFileAtomic(fp, []byte(*body.Context), 0o644); err != nil {
			writeText(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (a *App) handleProxies(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	outbounds := make(orderedJSONMap, 0)
	validTags := map[string]bool{}
	rawObs, _ := a.baseCfg["outbounds"].([]any)
	for _, it := range rawObs {
		ob, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := ob["enabled"].(bool); ok && !en {
			continue
		}
		typ := asStr(ob["type"])
		tag := asStr(ob["tag"])
		if tag == "" || typ == "dns" || typ == "block" {
			continue
		}
		validTags[tag] = true
	}
	for _, it := range rawObs {
		ob, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := ob["enabled"].(bool); ok && !en {
			continue
		}
		tag := asStr(ob["tag"])
		typ := asStr(ob["type"])
		if !validTags[tag] {
			continue
		}
		if typ == "selector" || typ == "urltest" {
			list := []string{}
			if arr, ok := ob["outbounds"].([]any); ok {
				for _, x := range arr {
					s := asStr(x)
					if s != "" && validTags[s] {
						list = append(list, s)
					}
				}
			}
			val := map[string]any{
				"type":      typ,
				"outbounds": list,
			}
			if lp, ok := ob["loop"]; ok && lp != nil {
				val["loop"] = lp
			}
			outbounds = append(outbounds, orderedEntry{Key: tag, Val: val})
		} else {
			val := map[string]any{"type": typ}
			if lp, ok := ob["loop"]; ok && lp != nil {
				val["loop"] = lp
			}
			outbounds = append(outbounds, orderedEntry{Key: tag, Val: val})
		}
	}
	providers := []string{}
	for _, it := range a.getProvidersSliceReadOnly() {
		if m, ok := it.(map[string]any); ok {
			if en, ok := m["enabled"].(bool); ok && !en {
				continue
			}
			name := asStr(m["name"])
			if name == "" {
				name = asStr(m["tag"])
			}
			if name != "" {
				providers = append(providers, name)
			}
		}
	}
	a.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"outbounds": outbounds,
		"providers": providers,
	})
}
