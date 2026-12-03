// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func connectProxy(target string, tunnels *int32) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		up, err := net.Dial("tcp", target)
		if err != nil || r.Method != http.MethodConnect {
			http.Error(w, "bad", http.StatusBadGateway)
			return
		}
		atomic.AddInt32(tunnels, 1)
		w.WriteHeader(http.StatusOK)
		conn, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			_ = up.Close()
			return
		}
		go func() {
			defer func() { _ = conn.Close() }()
			defer func() { _ = up.Close() }()
			_, _ = io.Copy(up, conn)
		}()
		defer func() { _ = conn.Close() }()
		defer func() { _ = up.Close() }()
		_, _ = io.Copy(conn, up)
	})
}

// HTTPS endpoints must tunnel through HTTPS_PROXY via CONNECT (http:// or
// https:// proxy) while the appliance certificate is still verified end to end.
func TestNewTransport_HTTPSThroughProxy(t *testing.T) {
	target := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {}))
	defer target.Close()
	_, port, _ := net.SplitHostPort(target.Listener.Addr().String())
	endpoint := "https://example.com:" + port // example.com is in the httptest cert, and not loopback

	for name, mk := range map[string]func(http.Handler) *httptest.Server{
		"http proxy":  httptest.NewServer,
		"https proxy": httptest.NewTLSServer,
	} {
		t.Run(name, func(t *testing.T) {
			var tunnels int32
			px := mk(connectProxy(target.Listener.Addr().String(), &tunnels))
			defer px.Close()
			for _, k := range []string{"https_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
				t.Setenv(k, "")
			}
			t.Setenv("HTTPS_PROXY", px.URL)

			pool := x509.NewCertPool()
			pool.AddCert(target.Certificate())
			if c := px.Certificate(); c != nil { // https proxy: trust the proxy hop too
				pool.AddCert(c)
			}
			tr := newTransport(endpoint, &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12})
			// Drop the keep-alive connection first: httptest.Server.Close waits
			// for it, and it is held open through the CONNECT tunnel.
			defer tr.CloseIdleConnections()
			resp, err := (&http.Client{Transport: tr}).Get(endpoint)
			if err != nil {
				t.Fatalf("request through %s failed: %v", name, err)
			}
			_ = resp.Body.Close()
			if got := atomic.LoadInt32(&tunnels); got != 1 {
				t.Fatalf("expected 1 CONNECT tunnel, got %d", got)
			}
		})
	}
}

func TestNewTransport_ProxyEnv(t *testing.T) {
	for _, tt := range []struct {
		name, https, all string
		wantDial         bool
	}{
		{"all_proxy only uses dialer", "", "socks5h://127.0.0.1:9999", true},
		{"https_proxy only uses transport proxy", "socks5h://127.0.0.1:9999", "", false},
		{"both set does not stack", "socks5h://127.0.0.1:9999", "socks5h://127.0.0.1:9999", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("HTTPS_PROXY", tt.https)
			t.Setenv("https_proxy", "")
			t.Setenv("ALL_PROXY", tt.all)
			t.Setenv("all_proxy", "")
			tr := newTransport("https://sspi.example.internal", nil)
			if got := tr.DialContext != nil; got != tt.wantDial {
				t.Errorf("DialContext set = %v, want %v", got, tt.wantDial)
			}
		})
	}
}

func TestNewTransport_LoopbackNeverProxied(t *testing.T) {
	t.Setenv("HTTPS_PROXY", "http://127.0.0.1:1")
	t.Setenv("ALL_PROXY", "socks5h://127.0.0.1:1")
	tr := newTransport("https://127.0.0.1:8443", nil)
	if tr.Proxy != nil || tr.DialContext != nil {
		t.Error("loopback endpoint must bypass both proxy and dialer")
	}
}
