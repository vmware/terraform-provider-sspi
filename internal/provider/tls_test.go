// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider

import (
	"crypto/tls"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestValidateEndpoint(t *testing.T) {
	for ep, wantErr := range map[string]bool{
		"https://sspi.example.com": false,
		"http://127.0.0.1:1234":    true,
		"http://localhost":         true,
		"http://sspi.example.com":  true,
		"http://10.1.2.3":          true,
	} {
		if err := validateEndpoint(ep); (err != nil) != wantErr {
			t.Errorf("validateEndpoint(%q) err=%v, wantErr=%v", ep, err, wantErr)
		}
	}
}

func TestBuildTLSConfig_PinnedCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}))
	file := filepath.Join(t.TempDir(), "ca.pem")
	if err := os.WriteFile(file, []byte(caPEM), 0o600); err != nil {
		t.Fatal(err)
	}

	do := func(cfg *tls.Config) error {
		c := &http.Client{Transport: &http.Transport{TLSClientConfig: cfg}}
		r, err := c.Get(srv.URL)
		if err == nil {
			_ = r.Body.Close()
		}
		return err
	}

	cfg, err := buildTLSConfig(SspiProviderModel{}, false)
	if err != nil {
		t.Fatal(err)
	}
	if do(cfg) == nil {
		t.Fatal("expected verification failure without a CA")
	}

	for name, m := range map[string]SspiProviderModel{
		"pem":  {CACertificate: types.StringValue(caPEM)},
		"file": {CACertificateFile: types.StringValue(file)},
	} {
		cfg, err := buildTLSConfig(m, false)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := do(cfg); err != nil {
			t.Errorf("%s: pinned cert should verify: %v", name, err)
		}
	}
}

func TestBuildTLSConfig_Conflicts(t *testing.T) {
	both := SspiProviderModel{CACertificate: types.StringValue("x"), CACertificateFile: types.StringValue("y")}
	if _, err := buildTLSConfig(both, false); err == nil {
		t.Error("expected error for pem+file")
	}
	if _, err := buildTLSConfig(SspiProviderModel{CACertificate: types.StringValue("junk")}, false); err == nil {
		t.Error("expected error for invalid PEM")
	}
	if _, err := buildTLSConfig(SspiProviderModel{CACertificate: types.StringValue("junk")}, true); err == nil {
		t.Error("expected error for insecure+CA")
	}
}
