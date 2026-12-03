// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// platformAccConfig is the input of testAccPlatformResourceConfig.
// ProviderID is an HCL expression, not a bare id: either a quoted literal or a
// reference such as sspi_vsphere_provider.test.id.
type platformAccConfig struct {
	ProviderID         string
	DisplayName        string
	FormFactor         string
	WorkerCount        string
	ControllerCount    string
	DatacenterID       string
	ClusterID          string
	ContentDatastoreID string
	StoragePolicyID    string
	Domain             string
	DNSServer          string
	NTPServer          string
	NetworkID          string
	PortgroupID        string
	DefaultGateway     string
	Subnet             string
	NodeIPPool         string
	ServiceIPPool      string
	IngressFqdn        string
	KafkaFqdn          string
	SspBundleID        string
	AdminPassword      string
	AuditPassword      string
}

func testAccPlatformResourceConfig(cfg platformAccConfig, preserveAddons bool) string {
	return fmt.Sprintf(`
resource "sspi_platform" "test" {
  provider_id  = %s
  display_name = %q
  form_factor  = %q
  ssp_type     = "ATP"

  worker_count     = %s
  controller_count = %s

  datacenter_id        = %q
  cluster_id           = %q
  content_datastore_id = %q
  storage_policy_id    = %q

  domain      = %q
  dns_servers = [%q]
  ntp_server  = %q

  network_id               = %q
  portgroup_id              = %q
  platform_default_gateway = %q
  platform_subnet           = %q
  node_ip_pool              = [%q]
  service_ip_pool           = [%q]

  ingress_fqdn = %q
  kafka_fqdn   = %q

  ssp_bundle_id = %q

  admin_password  = %q
  audit_password  = %q
  preserve_addons = %t
}
`,
		cfg.ProviderID, cfg.DisplayName, cfg.FormFactor,
		cfg.WorkerCount, cfg.ControllerCount,
		cfg.DatacenterID, cfg.ClusterID, cfg.ContentDatastoreID, cfg.StoragePolicyID,
		cfg.Domain, cfg.DNSServer, cfg.NTPServer,
		cfg.NetworkID, cfg.PortgroupID, cfg.DefaultGateway, cfg.Subnet,
		cfg.NodeIPPool, cfg.ServiceIPPool,
		cfg.IngressFqdn, cfg.KafkaFqdn,
		cfg.SspBundleID,
		cfg.AdminPassword, cfg.AuditPassword, preserveAddons,
	)
}

// testAccCheckPlatformDestroy confirms every sspi_platform left in state was
// actually torn down on the SSPI appliance (GET returns 404), not just
// dropped from Terraform state.
func testAccCheckPlatformDestroy(s *terraform.State) error {
	client, err := testAccAPIClient()
	if err != nil {
		return err
	}
	for _, rs := range s.RootModule().Resources {
		if rs.Type != "sspi_platform" {
			continue
		}
		resp, err := client.GetPlatformConfigWithResponse(context.Background(), rs.Primary.ID)
		if err != nil {
			return fmt.Errorf("error checking sspi_platform %s was destroyed: %w", rs.Primary.ID, err)
		}
		if resp.StatusCode() != http.StatusNotFound {
			return fmt.Errorf("sspi_platform %s still exists on the SSPI appliance (HTTP %d)", rs.Primary.ID, resp.StatusCode())
		}
	}
	return nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
