package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type fileStamp struct {
	path    string
	modUnix int64
	size    int64
}

type versionCache struct {
	coreStamp  fileStamp
	coreVal    string
	coreValid  bool
	panelStamp fileStamp
	panelVal   string
	panelValid bool
}

var panelMetaVerRe = regexp.MustCompile(`(?i)<meta[^>]+name=["']sfm-panel-version["'][^>]+content=["']([^"']+)["']`)

func parseSingBoxVersionOutput(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		lower := strings.ToLower(s)
		if strings.HasPrefix(lower, "sing-box version ") {
			return strings.TrimSpace(s[len("sing-box version "):])
		}
		return s
	}
	return ""
}

func readModulePropFile(path string) (string, string, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", "", false
	}
	var ver, code string
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "version":
			ver = strings.TrimSpace(v)
		case "versionCode":
			code = strings.TrimSpace(v)
		}
	}
	if ver == "" {
		return "", "", false
	}
	return ver, code, true
}

func (a *App) detectModuleVersion() (string, string) {
	candidates := []string{
		filepath.Join(filepath.Dir(a.baseDir), "module.prop"),
		"/data/adb/modules_update/SingBox_For_Magisk/module.prop",
		"/data/adb/modules/SingBox_For_Magisk/module.prop",
	}
	for _, p := range candidates {
		if ver, code, ok := readModulePropFile(p); ok {
			return ver, code
		}
	}
	return Version, ""
}

func (a *App) detectPanelVersion() string {
	mahoDir := a.pathMahoDir()
	candidates := []struct {
		path string
		gz   bool
	}{
		{filepath.Join(mahoDir, "index.html.gz"), true},
		{filepath.Join(mahoDir, "index.html"), false},
	}
	for _, c := range candidates {
		st, err := os.Stat(c.path)
		if err != nil || st.IsDir() {
			continue
		}
		stamp := fileStamp{path: c.path, modUnix: st.ModTime().UnixNano(), size: st.Size()}
		a.verMu.Lock()
		if a.verCache.panelValid && a.verCache.panelStamp == stamp {
			v := a.verCache.panelVal
			a.verMu.Unlock()
			return v
		}
		a.verMu.Unlock()

		f, err := os.Open(c.path)
		if err != nil {
			continue
		}
		var r io.Reader = f
		var gr *gzip.Reader
		if c.gz {
			gr, err = gzip.NewReader(f)
			if err != nil {
				_ = f.Close()
				continue
			}
			r = gr
		}
		head, _ := io.ReadAll(io.LimitReader(r, 16*1024))
		if gr != nil {
			_ = gr.Close()
		}
		_ = f.Close()

		val := ""
		if m := panelMetaVerRe.FindSubmatch(head); m != nil {
			val = strings.TrimSpace(string(m[1]))
		}
		a.verMu.Lock()
		a.verCache.panelStamp = stamp
		a.verCache.panelVal = val
		a.verCache.panelValid = true
		a.verMu.Unlock()
		return val
	}
	return ""
}

func (a *App) detectCoreVersion() string {
	sb := a.pathSingBox()
	st, err := os.Stat(sb)
	if err != nil || st.IsDir() {
		return ""
	}
	stamp := fileStamp{path: sb, modUnix: st.ModTime().UnixNano(), size: st.Size()}
	a.verMu.Lock()
	if a.verCache.coreValid && a.verCache.coreStamp == stamp {
		v := a.verCache.coreVal
		a.verMu.Unlock()
		return v
	}
	a.verMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, sb, "version").CombinedOutput()
	val := ""
	if err == nil || len(out) > 0 {
		val = parseSingBoxVersionOutput(string(out))
	}
	a.verMu.Lock()
	a.verCache.coreStamp = stamp
	a.verCache.coreVal = val
	a.verCache.coreValid = true
	a.verMu.Unlock()
	return val
}
