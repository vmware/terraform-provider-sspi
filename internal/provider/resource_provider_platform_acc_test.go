// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// testAccVsphereProviderAndPlatform is the vCenter provider -> SSP platform
// chain, in the order the appliance requires:
//
//	setup     delete every existing platform, THEN every existing vCenter
//	          provider (a provider cannot be deregistered while a platform
//	          still uses it, and the appliance allows one provider per vCenter)
//	create    register the vCenter provider, THEN deploy the platform on it
//	          (platform provider_id references the provider's id)
//	read      data sources look up the provider, the platform and the bundle it
//	          was deployed from
//	teardown  Terraform destroys in reverse dependency order: the platform
//	          first, then the provider. The provider delete is refused while the
//	          platform exists, so a wrong order fails the test.
//
// It runs real operations against a real SSPI appliance and a real vCenter:
// the platform deploy and delete each take up to platformPollTimeout (180
// minutes), the appliance must have the free IPs, FQDNs and ESXi capacity for
// the platform, and an existing platform and provider on the appliance are
// DELETED first. It runs unless SSP_TEST_ALLOW_DESTROY_EXISTING is set to a non-true value, so use
// a disposable lab. Every variable below is required, else the test skips.
//
// The provider's update step rotates to a second vCenter service account
// (SSP_TEST_VSPHERE_USER_ALT / _PASSWORD_ALT) while the platform is deployed on
// it, which checks that updating a provider in use leaves the platform alone.
func testAccVsphereProviderAndPlatform(t *testing.T) {
	const (
		provRes = "sspi_vsphere_provider.test"
		platRes = "sspi_platform.test"
	)

	vsphere := map[string]string{
		"SSP_TEST_VSPHERE_SERVER":       os.Getenv("SSP_TEST_VSPHERE_SERVER"),
		"SSP_TEST_VSPHERE_USER":         os.Getenv("SSP_TEST_VSPHERE_USER"),
		"SSP_TEST_VSPHERE_PASSWORD":     os.Getenv("SSP_TEST_VSPHERE_PASSWORD"),
		"SSP_TEST_VSPHERE_CERTIFICATE":  os.Getenv("SSP_TEST_VSPHERE_CERTIFICATE"),
		"SSP_TEST_VSPHERE_USER_ALT":     os.Getenv("SSP_TEST_VSPHERE_USER_ALT"),
		"SSP_TEST_VSPHERE_PASSWORD_ALT": os.Getenv("SSP_TEST_VSPHERE_PASSWORD_ALT"),
	}
	server, user, password := vsphere["SSP_TEST_VSPHERE_SERVER"], vsphere["SSP_TEST_VSPHERE_USER"], vsphere["SSP_TEST_VSPHERE_PASSWORD"]
	certificate := vsphere["SSP_TEST_VSPHERE_CERTIFICATE"]
	altUser, altPassword := vsphere["SSP_TEST_VSPHERE_USER_ALT"], vsphere["SSP_TEST_VSPHERE_PASSWORD_ALT"]

	// No default for these: they are secrets, or reusing a fixed value could
	// collide with another platform in the lab.
	plat := platformAccConfig{
		ProviderID:         provRes + ".id",
		DisplayName:        os.Getenv("SSP_TEST_PLATFORM_DISPLAY_NAME"),
		FormFactor:         envOrDefault("SSP_TEST_PLATFORM_FORM_FACTOR", "MEDIUM"),
		WorkerCount:        envOrDefault("SSP_TEST_PLATFORM_WORKER_COUNT", "2"),
		ControllerCount:    envOrDefault("SSP_TEST_PLATFORM_CONTROLLER_COUNT", "3"),
		DatacenterID:       envOrDefault("SSP_TEST_PLATFORM_DATACENTER_ID", "datacenter-3"),
		ClusterID:          envOrDefault("SSP_TEST_PLATFORM_CLUSTER_ID", "domain-c9"),
		ContentDatastoreID: envOrDefault("SSP_TEST_PLATFORM_CONTENT_DATASTORE_ID", "datastore-45"),
		StoragePolicyID:    envOrDefault("SSP_TEST_PLATFORM_STORAGE_POLICY_ID", "aa6d5a82-1c88-45da-85d3-3d74b91a5bad"),
		Domain:             envOrDefault("SSP_TEST_PLATFORM_DOMAIN", "nsbucqesystem.test"),
		DNSServer:          envOrDefault("SSP_TEST_PLATFORM_DNS_SERVER", "172.16.111.1"),
		NTPServer:          envOrDefault("SSP_TEST_PLATFORM_NTP_SERVER", "ntp.broadcom.net"),
		NetworkID:          envOrDefault("SSP_TEST_PLATFORM_NETWORK_ID", "dvs-47"),
		PortgroupID:        envOrDefault("SSP_TEST_PLATFORM_PORTGROUP_ID", "dvportgroup-49"),
		DefaultGateway:     envOrDefault("SSP_TEST_PLATFORM_DEFAULT_GATEWAY", "172.16.111.1"),
		Subnet:             envOrDefault("SSP_TEST_PLATFORM_SUBNET", "172.16.111.1/24"),
		NodeIPPool:         os.Getenv("SSP_TEST_PLATFORM_NODE_IP_POOL"),
		ServiceIPPool:      os.Getenv("SSP_TEST_PLATFORM_SERVICE_IP_POOL"),
		IngressFqdn:        os.Getenv("SSP_TEST_PLATFORM_INGRESS_FQDN"),
		KafkaFqdn:          os.Getenv("SSP_TEST_PLATFORM_KAFKA_FQDN"),
		SspBundleID:        envOrDefault("SSP_TEST_PLATFORM_BUNDLE_ID", "6b4c85e8-930c-416f-a6da-0e25a96cf131"),
		AdminPassword:      os.Getenv("SSP_TEST_PLATFORM_ADMIN_PASSWORD"),
		AuditPassword:      os.Getenv("SSP_TEST_PLATFORM_AUDIT_PASSWORD"),
	}

	// Provider and platform in one configuration; the platform's reference to
	// the provider's id is what orders create and destroy.
	both := func(user, password string, preserveAddons bool) string {
		return testAccVsphereProviderResourceConfig(server, user, password, certificate) +
			testAccPlatformResourceConfig(plat, preserveAddons) +
			fmt.Sprintf(`
data "sspi_vsphere_provider" "by_id" {
  id = sspi_vsphere_provider.test.id
}

data "sspi_platform" "by_id" {
  id = sspi_platform.test.id
}

data "sspi_bundle" "by_id" {
  id = %q
}
`, plat.SspBundleID)
	}

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			for name, v := range vsphere {
				if v == "" {
					t.Skipf("%s must be set to run testAccVsphereProviderAndPlatform (real vCenter and SSPI appliance)", name)
				}
			}
			for name, v := range map[string]string{
				"SSP_TEST_PLATFORM_DISPLAY_NAME":    plat.DisplayName,
				"SSP_TEST_PLATFORM_NODE_IP_POOL":    plat.NodeIPPool,
				"SSP_TEST_PLATFORM_SERVICE_IP_POOL": plat.ServiceIPPool,
				"SSP_TEST_PLATFORM_INGRESS_FQDN":    plat.IngressFqdn,
				"SSP_TEST_PLATFORM_KAFKA_FQDN":      plat.KafkaFqdn,
				"SSP_TEST_PLATFORM_ADMIN_PASSWORD":  plat.AdminPassword,
				"SSP_TEST_PLATFORM_AUDIT_PASSWORD":  plat.AuditPassword,
			} {
				if v == "" {
					t.Skipf("%s must be set to run testAccVsphereProviderAndPlatform (deploys a real platform, can take hours)", name)
				}
			}
			testAccRequireAllowDestroyExisting(t)
			// Reverse dependency order: platforms first, then providers.
			testAccDeleteExistingPlatforms(t)
			testAccDeleteExistingVsphereProviders(t)
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Runs after the whole destroy: both must be gone from the appliance.
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(testAccCheckPlatformDestroy, testAccCheckVsphereProviderDestroy),
		Steps: []resource.TestStep{
			// Create: register the vCenter provider, then deploy the platform.
			{
				Config: both(user, password, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(provRes, "id"),
					resource.TestCheckResourceAttr(provRes, "server", server),
					resource.TestCheckResourceAttr(provRes, "user", user),
					resource.TestCheckResourceAttrSet(provRes, "instance_id"),
					resource.TestCheckResourceAttrSet(platRes, "id"),
					resource.TestCheckResourceAttrPair(platRes, "provider_id", provRes, "id"),
					resource.TestCheckResourceAttr(platRes, "display_name", plat.DisplayName),
					resource.TestCheckResourceAttr(platRes, "form_factor", plat.FormFactor),
					resource.TestCheckResourceAttr(platRes, "worker_count", plat.WorkerCount),
					resource.TestCheckResourceAttr(platRes, "controller_count", plat.ControllerCount),
					resource.TestCheckResourceAttr(platRes, "ingress_fqdn", plat.IngressFqdn),
					resource.TestCheckResourceAttrSet(platRes, "status"),
					// The data sources read what was just created.
					resource.TestCheckResourceAttrPair("data.sspi_vsphere_provider.by_id", "id", provRes, "id"),
					resource.TestCheckResourceAttr("data.sspi_vsphere_provider.by_id", "server", server),
					// Not compared with the configured user: deploying a platform makes
					// the appliance swap the registered credentials for its own service
					// account (ssp-op-*@vsphere.local), and the data source reads the live value.
					resource.TestCheckResourceAttrSet("data.sspi_vsphere_provider.by_id", "user"),
					resource.TestCheckResourceAttrSet("data.sspi_vsphere_provider.by_id", "state"),
					resource.TestCheckResourceAttrPair("data.sspi_platform.by_id", "id", platRes, "id"),
					resource.TestCheckResourceAttrSet("data.sspi_platform.by_id", "cluster_name"),
					resource.TestCheckResourceAttrSet("data.sspi_platform.by_id", "datastore"),
					resource.TestCheckResourceAttrSet("data.sspi_platform.by_id", "domain"),
					resource.TestCheckResourceAttrSet("data.sspi_platform.by_id", "status"),
					resource.TestCheckResourceAttr("data.sspi_bundle.by_id", "id", plat.SspBundleID),
					resource.TestCheckResourceAttrSet("data.sspi_bundle.by_id", "status"),
					resource.TestCheckResourceAttrSet("data.sspi_bundle.by_id", "version"),
				),
			},
			// Import both by id.
			{
				ResourceName:      provRes,
				ImportState:       true,
				ImportStateVerify: true,
				// The platform deploy replaces the registered account with its own
				// service account and clears the stored certificate, so neither
				// matches the config any more.
				ImportStateVerifyIgnore: []string{"password", "user", "certificate"},
			},
			{
				ResourceName:            platRes,
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"admin_password", "audit_password", "force_delete"},
			},
			// Update the provider's credentials while the platform uses it.
			{
				Config: both(altUser, altPassword, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(provRes, "user", altUser),
					resource.TestCheckResourceAttrPair(platRes, "provider_id", provRes, "id"),
				),
			},
			// Update the platform in place: flip preserve_addons (the
			// UPDATE_PRECHECK / UPDATE workflow).
			{
				Config: both(altUser, altPassword, true),
				Check:  resource.TestCheckResourceAttr(platRes, "preserve_addons", "true"),
			},
			// Re-applying must be a no-op.
			{
				Config:   both(altUser, altPassword, true),
				PlanOnly: true,
			},
		},
		// Destroy runs after the last step: the platform is torn down first
		// (graceful, force_delete left false), then the provider.
	})
}
