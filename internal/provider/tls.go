// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"golang.org/x/net/http/httpproxy"
	"golang.org/x/net/proxy"
)

// validateEndpoint rejects a plaintext http:// endpoint, which would send the
// credentials unencrypted.
func validateEndpoint(endpoint string) error {
	if strings.HasPrefix(strings.ToLower(endpoint), "http://") {
		return fmt.Errorf("invalid SSPI endpoint %q: http:// is not allowed because credentials would be sent unencrypted; use https://", endpoint)
	}
	return nil
}

// newTransport builds the HTTP transport. Proxy settings are read from the
// environment on every call (http.ProxyFromEnvironment caches them for the
// whole process):
//   - HTTPS_PROXY / HTTP_PROXY / NO_PROXY tunnel https:// endpoints via CONNECT;
//     the proxy URL may be http://, https://, socks5:// or socks5h://.
//   - ALL_PROXY (e.g. socks5h://) is honoured only when HTTPS_PROXY is unset.
//     With both set, the proxy itself would be dialled through the ALL_PROXY
//     dialer, i.e. proxy-over-proxy, and the connect fails.
//   - Loopback endpoints are never proxied.
func newTransport(endpoint string, tlsCfg *tls.Config) *http.Transport {
	t := &http.Transport{TLSClientConfig: tlsCfg}
	if isLoopbackEndpoint(endpoint) {
		return t
	}
	cfg := httpproxy.FromEnvironment()
	proxyFor := cfg.ProxyFunc()
	t.Proxy = func(r *http.Request) (*url.URL, error) { return proxyFor(r.URL) }
	if cfg.HTTPSProxy == "" {
		if cd, ok := proxy.FromEnvironment().(proxy.ContextDialer); ok {
			t.DialContext = cd.DialContext
		}
	}
	return t
}

// isLoopbackEndpoint reports whether endpoint points at the local machine,
// where the proxy must be bypassed.
func isLoopbackEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil {
		return false
	}
	switch u.Hostname() {
	case "127.0.0.1", "localhost", "::1":
		return true
	}
	return false
}

// buildTLSConfig builds the client TLS config from the insecure flag and the
// optional ca_certificate / ca_certificate_file / SSPI_CA_CERT_FILE settings.
func buildTLSConfig(data SspiProviderModel, insecure bool) (*tls.Config, error) {
	cfg := &tls.Config{InsecureSkipVerify: insecure, MinVersion: tls.VersionTLS12} //nolint:gosec

	hasPEM := !data.CACertificate.IsNull() && !data.CACertificate.IsUnknown() && data.CACertificate.ValueString() != ""
	hasFileAttr := !data.CACertificateFile.IsNull() && !data.CACertificateFile.IsUnknown()
	if hasPEM && hasFileAttr {
		return nil, fmt.Errorf("\"ca_certificate\" and \"ca_certificate_file\" are mutually exclusive")
	}

	var caPEM []byte
	switch {
	case hasPEM:
		caPEM = []byte(data.CACertificate.ValueString())
	default:
		file := os.Getenv("SSPI_CA_CERT_FILE")
		if hasFileAttr {
			file = data.CACertificateFile.ValueString()
		}
		if file != "" {
			b, err := os.ReadFile(file) //nolint:gosec // operator-supplied path
			if err != nil {
				return nil, fmt.Errorf("reading CA certificate file: %w", err)
			}
			caPEM = b
		}
	}
	if len(caPEM) == 0 {
		return cfg, nil
	}
	if insecure {
		return nil, fmt.Errorf("\"insecure\" cannot be combined with \"ca_certificate\"/\"ca_certificate_file\"; remove one of them")
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caPEM) {
		return nil, fmt.Errorf("CA certificate contains no valid PEM-encoded certificate")
	}
	cfg.RootCAs = pool
	return cfg, nil
}
