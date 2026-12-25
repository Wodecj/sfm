package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var defaultFallbackDNS = []string{
	"223.5.5.5:53",
	"119.29.29.29:53",
	"114.114.114.114:53",
	"1.1.1.1:53",
	"8.8.8.8:53",
}

var (
	certPoolOnce   sync.Once
	cachedCertPool *x509.CertPool
)

func hasUsableResolvConf() bool {
	fi, err := os.Stat("/etc/resolv.conf")
	return err == nil && fi.Size() > 0
}

// loadSystemCertPool loads standard OS roots plus Android Conscrypt/system CA directories
// so CGO_ENABLED=0 static builds verify HTTPS certificates on Android 7–16.
func loadSystemCertPool() *x509.CertPool {
	certPoolOnce.Do(func() {
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		for _, dir := range []string{
			"/apex/com.android.conscrypt/cacerts",
			"/system/etc/security/cacerts",
		} {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, ent := range entries {
				if ent.IsDir() {
					continue
				}
				if data, err := os.ReadFile(filepath.Join(dir, ent.Name())); err == nil && len(data) > 0 {
					pool.AppendCertsFromPEM(data)
				}
			}
		}
		cachedCertPool = pool
	})
	return cachedCertPool
}

func sortIPv4First(ips []string) []string {
	out := make([]string, len(ips))
	copy(out, ips)
	sort.SliceStable(out, func(i, j int) bool {
		ipA := net.ParseIP(out[i])
		ipB := net.ParseIP(out[j])
		v4A := ipA != nil && ipA.To4() != nil
		v4B := ipB != nil && ipB.To4() != nil
		return v4A && !v4B
	})
	return out
}

func lookupHostWithFallback(ctx context.Context, host string, dnsServers []string) ([]string, error) {
	cleanHost := strings.Trim(strings.TrimSpace(host), "[]")
	if cleanHost == "" {
		return nil, fmt.Errorf("empty host")
	}
	if net.ParseIP(cleanHost) != nil {
		return []string{cleanHost}, nil
	}
	if hasUsableResolvConf() {
		if ips, err := net.DefaultResolver.LookupHost(ctx, cleanHost); err == nil && len(ips) > 0 {
			return sortIPv4First(ips), nil
		}
	}
	if len(dnsServers) == 0 {
		dnsServers = defaultFallbackDNS
	}
	var lastErr error
	for _, srv := range dnsServers {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		qCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		resolver := &net.Resolver{
			PreferGo: true,
			Dial: func(dCtx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 2 * time.Second}
				return d.DialContext(dCtx, "udp", srv)
			},
		}
		ips, err := resolver.LookupHost(qCtx, cleanHost)
		cancel()
		if err == nil && len(ips) > 0 {
			return sortIPv4First(ips), nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("lookup %s: no DNS response", cleanHost)
	}
	return nil, lastErr
}

func newOutboundTransport(proxyURL *url.URL) *http.Transport {
	base, ok := http.DefaultTransport.(*http.Transport)
	var tr *http.Transport
	if ok && base != nil {
		tr = base.Clone()
	} else {
		tr = &http.Transport{}
	}
	if tr.TLSClientConfig == nil {
		tr.TLSClientConfig = &tls.Config{}
	} else {
		tr.TLSClientConfig = tr.TLSClientConfig.Clone()
	}
	tr.TLSClientConfig.RootCAs = loadSystemCertPool()

	if proxyURL != nil {
		tr.Proxy = http.ProxyURL(proxyURL)
		return tr
	}

	dialer := &net.Dialer{
		Timeout:   8 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return dialer.DialContext(ctx, network, addr)
		}
		ips, err := lookupHostWithFallback(ctx, host, defaultFallbackDNS)
		if err != nil {
			return nil, err
		}
		var lastErr error
		for _, ip := range ips {
			target := net.JoinHostPort(ip, port)
			conn, err := dialer.DialContext(ctx, network, target)
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		return nil, lastErr
	}
	return tr
}

func initAndroidNetwork() {
	if !hasUsableResolvConf() {
		net.DefaultResolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
				d := net.Dialer{Timeout: 2 * time.Second}
				return d.DialContext(ctx, "udp", defaultFallbackDNS[0])
			},
		}
	}
	http.DefaultTransport = newOutboundTransport(nil)
}

func (a *App) findLocalMixedProxyURL() *url.URL {
	if a == nil || a.kernel == nil || !a.kernel.IsRunning() {
		return nil
	}
	a.mu.RLock()
	rawInb, _ := a.baseCfg["inbounds"].([]any)
	a.mu.RUnlock()
	for _, it := range rawInb {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		if en, ok := m["enabled"].(bool); ok && !en {
			continue
		}
		typ := asStr(m["type"])
		if typ == "mixed" || typ == "http" {
			port := asInt(m["listen_port"])
			if port > 0 && port <= 65535 {
				u, err := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
				if err == nil {
					return u
				}
			}
		}
	}
	return nil
}
