package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/subtle"
	"flag"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func (a *App) isAllowedHost(hostHeader string) bool {
	if hostHeader == "" {
		return false
	}
	u, err := url.Parse("http://" + hostHeader)
	if err != nil {
		return false
	}
	h := strings.Trim(u.Hostname(), "[]")
	a.mu.RLock()
	bh := a.cfg.BindHost
	a.mu.RUnlock()
	if bh == "" {
		bh = "127.0.0.1"
	}
	if bh == "0.0.0.0" || bh == "::" {
		return true
	}
	return h == "127.0.0.1" || h == "localhost" || h == "::1" || h == bh
}

func (a *App) allowedCORSOrigin(r *http.Request) string {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return ""
	}
	u, err := url.Parse(origin)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	h := strings.Trim(u.Hostname(), "[]")
	a.mu.RLock()
	bh := a.cfg.BindHost
	a.mu.RUnlock()
	if bh == "" {
		bh = "127.0.0.1"
	}
	if h == "127.0.0.1" || h == "localhost" || h == "::1" || h == bh {
		return origin
	}
	if (bh == "0.0.0.0" || bh == "::") && r.Host != "" {
		if hu, err := url.Parse("http://" + r.Host); err == nil && strings.Trim(hu.Hostname(), "[]") == h {
			return origin
		}
	}
	return ""
}

func (a *App) checkAuth(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	got := r.Header.Get("authorization")
	if got == "" {
		writeText(w, http.StatusUnauthorized, "Authorization Request")
		return false
	}
	a.mu.RLock()
	want := a.cfg.AuthorizationKey
	a.mu.RUnlock()
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		writeText(w, http.StatusUnauthorized, "Invalid Authorization")
		return false
	}
	return true
}

func (a *App) serveStaticSPA(w http.ResponseWriter, r *http.Request) {
	mahoDir := a.pathMahoDir()
	absMaho, err := filepath.Abs(mahoDir)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	cleanPath := path.Clean("/" + r.URL.Path)
	if cleanPath == "/" {
		cleanPath = "/index.html"
	}
	rel := strings.TrimPrefix(cleanPath, "/")
	full := filepath.Join(absMaho, filepath.FromSlash(rel))
	if full != absMaho && !strings.HasPrefix(full, absMaho+string(filepath.Separator)) {
		http.NotFound(w, r)
		return
	}

	serveFile := func(target string) bool {
		ct := mime.TypeByExtension(filepath.Ext(target))
		if ct == "" {
			ct = "application/octet-stream"
		}
		baseName := filepath.Base(target)
		isEntry := baseName == "index.html" || baseName == "Initialization.js"
		// Prefer pre-compressed .gz asset if present
		if gzData, err := os.ReadFile(target + ".gz"); err == nil {
			if isEntry {
				w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			}
			if strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
				w.Header().Set("Content-Type", ct)
				w.Header().Set("Content-Encoding", "gzip")
				w.Header().Set("Vary", "Accept-Encoding")
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write(gzData)
				return true
			}
			// Client doesn't accept gzip: transparently decompress .gz on the fly
			if gr, err := gzip.NewReader(bytes.NewReader(gzData)); err == nil {
				defer gr.Close()
				if raw, err := io.ReadAll(gr); err == nil {
					w.Header().Set("Content-Type", ct)
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(raw)
					return true
				}
			}
		}
		if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
			if isEntry {
				w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
			}
			http.ServeFile(w, r, target)
			return true
		}
		return false
	}

	if serveFile(full) {
		return
	}
	// History API SPA fallback -> index.html(.gz)
	if serveFile(filepath.Join(absMaho, "index.html")) {
		return
	}
	http.NotFound(w, r)
}

func (a *App) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.isAllowedHost(r.Host) {
			if hj, ok := w.(http.Hijacker); ok {
				if conn, _, err := hj.Hijack(); err == nil {
					_ = conn.Close()
					return
				}
			}
			w.WriteHeader(http.StatusForbidden)
			return
		}

		if origin := a.allowedCORSOrigin(r); origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.Header().Set("Access-Control-Allow-Methods", "GET,HEAD,PUT,POST,DELETE,PATCH")
				if reqHdrs := r.Header.Get("Access-Control-Request-Headers"); reqHdrs != "" {
					w.Header().Set("Access-Control-Allow-Headers", reqHdrs)
				}
				w.WriteHeader(http.StatusNoContent)
				return
			}
		} else if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		p := r.URL.Path
		if !strings.HasPrefix(p, "/api") {
			a.serveStaticSPA(w, r)
			return
		}

		if !a.checkAuth(w, r) {
			return
		}

		switch {
		case p == "/api" || p == "/api/":
			writeText(w, http.StatusOK, "神秘啊神秘")
		case p == "/api/log":
			a.handleLogTimestamp(w, r)
		case p == "/api/log/details":
			a.handleLogDetails(w, r)
		case p == "/api/kernel":
			a.handleKernel(w, r)
		case p == "/api/subs/list":
			a.handleSubsList(w, r)
		case strings.HasPrefix(p, "/api/subs/list/"):
			a.handleSubsListByID(w, r, strings.TrimPrefix(p, "/api/subs/list/"))
		case p == "/api/subs" && r.Method == http.MethodPut:
			a.handleSubsPut(w, r)
		case strings.HasPrefix(p, "/api/subs/") && r.Method == http.MethodDelete:
			a.handleSubsDelete(w, r, strings.TrimPrefix(p, "/api/subs/"))
		case p == "/api/subs/infos":
			a.handleSubsInfos(w, r)
		case strings.HasPrefix(p, "/api/ctx/"):
			a.handleCtx(w, r, strings.TrimPrefix(p, "/api/ctx/"))
		case p == "/api/proxies":
			a.handleProxies(w, r)
		case p == "/api/maho":
			a.handleMaho(w, r)
		case p == "/api/maho/labels":
			a.handleMahoLabels(w, r)
		case p == "/api/maho/list":
			a.handleMahoList(w, r)
		case p == "/api/maho/list/mode":
			a.handleMahoListMode(w, r)
		case p == "/api/maho/list/list":
			a.handleMahoListItems(w, r)
		case p == "/api/maho/background":
			a.handleBackground(w, r)
		case p == "/api/box":
			writeText(w, http.StatusOK, "喵")
		case p == "/api/box/log":
			a.handleBoxLog(w, r)
		case p == "/api/box/ntp":
			a.handleBoxNtp(w, r)
		case p == "/api/box/dns":
			a.handleBoxDNS(w, r)
		case p == "/api/box/dns/fakeip":
			a.handleBoxDNSFakeIP(w, r)
		case p == "/api/box/dns/hosts":
			a.handleBoxDNSHosts(w, r)
		case p == "/api/box/dns/servers":
			a.handleBoxDNSServers(w, r)
		case strings.HasPrefix(p, "/api/box/dns/servers/"):
			a.handleBoxDNSServerByID(w, r, strings.TrimPrefix(p, "/api/box/dns/servers/"))
		case p == "/api/box/dns/rules":
			a.handleBoxDNSRules(w, r)
		case p == "/api/box/inbounds":
			a.handleBoxInbounds(w, r)
		case p == "/api/box/outbounds":
			a.handleBoxOutbounds(w, r)
		case strings.HasPrefix(p, "/api/box/outbounds/"):
			a.handleBoxOutboundByID(w, r, strings.TrimPrefix(p, "/api/box/outbounds/"))
		case p == "/api/box/route":
			a.handleBoxRoute(w, r)
		case p == "/api/box/route/rules":
			a.handleBoxRouteRules(w, r)
		case p == "/api/box/exp":
			a.handleBoxExp(w, r)
		case p == "/api/box/exp/clash":
			a.handleBoxExpClash(w, r)
		case p == "/api/box/exp/clash/modes":
			a.handleBoxClashModes(w, r)
		case p == "/api/box/exp/v2ray":
			a.handleBoxExpV2ray(w, r)
		case p == "/api/box/config":
			a.handleBoxConfigRefresh(w, r)
		default:
			http.NotFound(w, r)
		}
	})
}

func main() {
	genLabels := flag.Bool("gen-labels", false, "generate src/appLabels.json once and exit")
	dataDirFlag := flag.String("dir", "", "SFM data directory (default: directory of executable)")
	showVer := flag.Bool("version", false, "print daemon version and exit")
	flag.Parse()

	if *showVer {
		fmt.Printf("sfm-daemon %s\n", Version)
		return
	}

	initAndroidNetwork()

	baseDir := *dataDirFlag
	if baseDir == "" {
		exe, err := os.Executable()
		if err == nil {
			baseDir = filepath.Dir(exe)
		} else {
			baseDir, _ = os.Getwd()
		}
	}

	app := NewApp(baseDir)

	if *genLabels {
		if err := app.RefreshAppLabelsOnce(); err != nil {
			fmt.Fprintf(os.Stderr, "appLabels generation warning: %v\n", err)
		}
		return
	}

	app.backupOldLog()
	if err := app.LoadConfig(); err != nil {
		app.logWarn("读取模块配置失败，使用默认配置：" + err.Error())
	}
	if err := app.LoadBaseConfig(); err != nil {
		app.logErr("读取核心基础配置失败：" + err.Error())
	}

	app.StartAppLabelWatcher()
	if app.cfg.AutoDownSub {
		app.StartAutoSubLoop()
	}

	port := os.Getenv("SFM_PORT")
	if port == "" {
		port = "23333"
	}
	host := app.cfg.BindHost
	if host == "" {
		host = "127.0.0.1"
	}
	addr := net.JoinHostPort(host, port)

	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "WebController 启动失败 (%s): %v\n", addr, err)
		os.Exit(1)
	}
	app.logInfo("Web Api 开始工作 (" + addr + ")")

	// Auto-start singBox if enabled and at least one provider exists
	app.mu.RLock()
	autoStart := app.cfg.StartWithSingBox
	hasSubs := len(app.getProvidersSliceReadOnly()) > 0
	app.mu.RUnlock()
	if autoStart && hasSubs {
		go func() {
			if _, err := os.Stat(app.pathBoxJSON()); os.IsNotExist(err) {
				app.UpdateAllProviders()
			}
			if err := app.kernel.Start(); err != nil {
				app.logErr("自动启动核心失败：" + err.Error())
			}
		}()
	}

	srv := &http.Server{
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sigCh
		app.StopAutoSubLoop()
		if app.kernel.IsRunning() {
			_ = app.kernel.Stop()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "HTTP server exited: %v\n", err)
		os.Exit(1)
	}
}
