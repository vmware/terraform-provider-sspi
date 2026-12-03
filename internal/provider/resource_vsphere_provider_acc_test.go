// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func testAccVsphereProviderResourceConfig(server, user, password, certificate string) string {
	return fmt.Sprintf(`
resource "sspi_vsphere_provider" "test" {
  server      = %q
  user        = %q
  password    = %q
  certificate = %q
}
`, server, user, password, certificate)
}

// testAccCheckVsphereProviderDestroy confirms every sspi_vsphere_provider
// left in state was actually deregistered from the SSPI appliance (GET
// returns 404), not just dropped from Terraform state.
func testAccCheckVsphereProviderDestroy(s *terraform.State) error {
	client, err := testAccAPIClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sspi_vsphere_provider" {
			continue
		}
		resp, err := client.GetVsphereProviderWithResponse(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error checking sspi_vsphere_provider %s was destroyed: %w", rs.Primary.ID, err)
		}
		if resp.StatusCode() != http.StatusNotFound {
			return fmt.Errorf("sspi_vsphere_provider %s still exists on the SSPI appliance (HTTP %d)", rs.Primary.ID, resp.StatusCode())
		}
	}
	return nil
}
