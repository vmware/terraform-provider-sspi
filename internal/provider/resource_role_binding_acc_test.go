// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	roleBindingAccAllowEnvVar  = "SSP_TEST_ALLOW_ROLE_BINDING"
	roleBindingAccEntityEnvVar = "SSP_TEST_ROLE_BINDING_ENTITY"
)

// TestAccRoleBindingDataSource_LocalUser is a read-only lookup of the role
// binding of the account the provider itself authenticates as (SSPI_USERNAME,
// a LOCAL_USER), by entity_name and then by id. It changes nothing on the
// appliance.
func testAccRoleBindingDataSourceLocalUser(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: fmt.Sprintf(`
data "sspi_role_binding" "by_name" {
  entity_name = %q
  user_type   = "LOCAL_USER"
}

data "sspi_role_binding" "by_id" {
  id = data.sspi_role_binding.by_name.id
}
`, os.Getenv("SSPI_USERNAME")),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("data.sspi_role_binding.by_name", "id"),
					resource.TestCheckResourceAttr("data.sspi_role_binding.by_name", "user_type", "LOCAL_USER"),
					resource.TestCheckResourceAttrSet("data.sspi_role_binding.by_name", "roles.#"),
					resource.TestCheckResourceAttrPair("data.sspi_role_binding.by_id", "entity_name", "data.sspi_role_binding.by_name", "entity_name"),
					resource.TestCheckResourceAttrPair("data.sspi_role_binding.by_id", "roles.#", "data.sspi_role_binding.by_name", "roles.#"),
				),
			},
			{
				Config: `
data "sspi_role_binding" "missing" {
  entity_name = "sspi-acc-test-no-such-entity"
}
`,
				ExpectError: regexp.MustCompile(`Role Binding Not Found`),
			},
		},
	})
}

func testAccRoleBindingConfig(entity, roles string) string {
	return fmt.Sprintf(`
resource "sspi_role_binding" "test" {
  depends_on  = [sspi_ldap_identity_source.test]
  entity_name = %q
  user_type   = "REMOTE_USER"
  roles       = %s
}

data "sspi_role_binding" "by_id" {
  id = sspi_role_binding.test.id
}

data "sspi_role_binding" "by_name" {
  entity_name = sspi_role_binding.test.entity_name
  user_type   = "REMOTE_USER"
  depends_on  = [sspi_role_binding.test]
}
`, entity, roles)
}

// testAccCheckRoleBindingDestroy confirms every sspi_role_binding left in
// state no longer resolves by its id (GET returns 404).
func testAccCheckRoleBindingDestroy(s *terraform.State) error {
	client, err := testAccIAMClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sspi_role_binding" {
			continue
		}
		resp, err := client.GetRoleBindingWithResponse(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error checking sspi_role_binding %s was destroyed: %w", rs.Primary.ID, err)
		}
		if resp.StatusCode() != http.StatusNotFound {
			return fmt.Errorf("sspi_role_binding %s still exists on the SSPI appliance (HTTP %d)", rs.Primary.ID, resp.StatusCode())
		}
	}
	return nil
}
