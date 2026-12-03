// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// testCheckStateHasNoSecrets fails if any of the given secret values appear
// anywhere in the stored state (any resource, any attribute).
func testCheckStateHasNoSecrets(secrets ...string) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, m := range s.Modules {
			for addr, rs := range m.Resources {
				for k, v := range rs.Primary.Attributes {
					for _, secret := range secrets {
						if v == secret {
							return fmt.Errorf("secret found in state: %s attribute %q", addr, k)
						}
					}
				}
			}
		}
		return nil
	}
}

// userPasswordMockAPI simulates the subset of the SSPI appliance IAM API
// (POST /sspi/iam/reset-password, POST /sspi/iam/change-password) needed to
// drive ssp_user_password through Create without a live SSPI appliance.
type userPasswordMockAPI struct {
	mu sync.Mutex
}

func newUserPasswordMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	m := &userPasswordMockAPI{}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /sspi/iam/reset-password", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("POST /sspi/iam/change-password", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func testUnitUserPasswordAdminResetConfig(host string) string {
	return testUnitSSPIProviderConfig(host) + `
resource "sspi_user_password" "test" {
  username         = "admin"
  new_password     = "N3wP@ssw0rd!"
  password_version = 1
}
`
}

func testUnitUserPasswordSelfChangeConfig(host string) string {
	return testUnitSSPIProviderConfig(host) + `
resource "sspi_user_password" "test" {
  current_password = "Old-P@ssw0rd!"
  new_password      = "N3wP@ssw0rd!"
}
`
}

// TestUnitUserPasswordResource_AdminReset exercises ssp_user_password's
// administrator password reset path (username set) against a mocked SSPI
// appliance API.
func TestUnitUserPasswordResource_AdminReset(t *testing.T) {
	srv := newUserPasswordMockServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testUnitUserPasswordAdminResetConfig(srv.URL),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sspi_user_password.test", "id", "pwd-reset-admin"),
					resource.TestCheckResourceAttr("sspi_user_password.test", "username", "admin"),
					resource.TestCheckNoResourceAttr("sspi_user_password.test", "new_password"),
					testCheckStateHasNoSecrets("N3wP@ssw0rd!"),
				),
			},
		},
	})
}

// TestUnitUserPasswordResource_SelfChange exercises ssp_user_password's
// self-service password change path (username unset) against a mocked SSPI
// appliance API.
func TestUnitUserPasswordResource_SelfChange(t *testing.T) {
	srv := newUserPasswordMockServer(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testUnitUserPasswordSelfChangeConfig(srv.URL),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("sspi_user_password.test", "id", "pwd-change"),
					resource.TestCheckNoResourceAttr("sspi_user_password.test", "new_password"),
					resource.TestCheckNoResourceAttr("sspi_user_password.test", "current_password"),
					testCheckStateHasNoSecrets("N3wP@ssw0rd!", "Old-P@ssw0rd!"),
				),
			},
		},
	})
}
