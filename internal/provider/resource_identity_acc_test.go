// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// testAccLdapAndRoleBinding is the LDAP identity source -> remote role binding
// chain, in the order the appliance requires:
//
//	create    register the LDAP identity source, THEN bind a user from it
//	teardown  Terraform removes the binding first, then the source (the role
//	          binding depends_on the source). The appliance refuses to delete
//	          an identity source while remote users are still bound to it.
//
// The binding steps run unless SSP_TEST_ALLOW_ROLE_BINDING is set to a non-true value, and
// SSP_TEST_ROLE_BINDING_ENTITY set to an existing user of the LDAP domain
// (user@domain, for example User1@idfw.local): on some appliance builds (seen
// on 5.2.1.0.0.25800116) deleting a remote-user role binding answers 200 but
// keeps the entry under a new id. CheckDestroy checks the original id, so it
// cannot see such a leftover, and the source's own delete would then be
// refused. With the switch off only the LDAP steps run.
//
// The appliance must not already have an LDAP identity source for the same
// domain. The LDAP server must be reachable and resolvable from the appliance
// (SSP_TEST_LDAP_*, see ldapAccConfigFromEnv).
func testAccLdapAndRoleBinding(t *testing.T) {
	cfg := ldapAccConfigFromEnv(t)
	entity := os.Getenv(roleBindingAccEntityEnvVar)
	withBinding := testAccOptIn(roleBindingAccAllowEnvVar) && entity != ""
	ldapRes := "sspi_ldap_identity_source.test"
	bindRes := "sspi_role_binding.test"

	ldapOnly := testAccLdapIdentitySourceConfig(cfg, cfg.adminDN)
	withRoles := func(roles string) string { return ldapOnly + testAccRoleBindingConfig(entity, roles) }

	steps := []resource.TestStep{
		{
			// An Active Directory bind identity must be user@domain.
			Config:      testAccLdapIdentitySourceConfig(cfg, "cn=administrator,cn=Users,dc=invalid,dc=test"),
			ExpectError: regexp.MustCompile(`userPrincipalName`),
		},
		{
			Config: ldapOnly,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet(ldapRes, "id"),
				resource.TestCheckResourceAttr(ldapRes, "domain", cfg.domain),
				resource.TestCheckResourceAttr(ldapRes, "server", cfg.server),
				resource.TestCheckResourceAttr(ldapRes, "port", strconv.Itoa(cfg.port)),
				resource.TestCheckResourceAttr(ldapRes, "base_dn", cfg.baseDN),
				resource.TestCheckResourceAttr(ldapRes, "admin_dn", cfg.adminDN),
				resource.TestCheckResourceAttr(ldapRes, "ldap_type", "ACTIVE_DIRECTORY"),
				resource.TestCheckResourceAttr(ldapRes, "certificates.#", "1"),
				testAccCheckLdapIdentitySourceConnected(ldapRes),
			),
		},
		{
			// Re-applying the same config must plan no changes (no drift).
			Config:   ldapOnly,
			PlanOnly: true,
		},
		{
			ResourceName:      ldapRes,
			ImportState:       true,
			ImportStateVerify: true,
			// The API never returns the password, and verify_ssl has no
			// server-side equivalent.
			ImportStateVerifyIgnore: []string{"password", "verify_ssl"},
		},
	}

	if withBinding {
		steps = append(steps,
			// Bind a user of the source (create).
			resource.TestStep{
				Config: withRoles(`["AUDITOR"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet(bindRes, "id"),
					resource.TestCheckResourceAttr(bindRes, "entity_name", entity),
					resource.TestCheckResourceAttr(bindRes, "user_type", "REMOTE_USER"),
					resource.TestCheckResourceAttr(bindRes, "roles.#", "1"),
					resource.TestCheckTypeSetElemAttr(bindRes, "roles.*", "AUDITOR"),
					resource.TestCheckResourceAttrPair("data.sspi_role_binding.by_id", "id", bindRes, "id"),
					resource.TestCheckResourceAttrPair("data.sspi_role_binding.by_name", "id", bindRes, "id"),
					resource.TestCheckResourceAttr("data.sspi_role_binding.by_name", "roles.#", "1"),
				),
			},
			resource.TestStep{Config: withRoles(`["AUDITOR"]`), PlanOnly: true},
			// An unknown role is rejected at plan time.
			resource.TestStep{Config: withRoles(`["NOT_A_ROLE"]`), ExpectError: regexp.MustCompile(`NOT_A_ROLE`)},
			// Adding a role is an in-place update, not a replacement.
			resource.TestStep{
				Config: withRoles(`["AUDITOR", "SUPPORT_BUNDLE_COLLECTOR"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(bindRes, "roles.#", "2"),
					resource.TestCheckTypeSetElemAttr(bindRes, "roles.*", "AUDITOR"),
					resource.TestCheckTypeSetElemAttr(bindRes, "roles.*", "SUPPORT_BUNDLE_COLLECTOR"),
					resource.TestCheckResourceAttr("data.sspi_role_binding.by_id", "roles.#", "2"),
				),
			},
			resource.TestStep{ResourceName: bindRes, ImportState: true, ImportStateVerify: true},
		)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		// Runs after the whole destroy (binding, then source).
		CheckDestroy: resource.ComposeAggregateTestCheckFunc(testAccCheckRoleBindingDestroy, testAccCheckLdapIdentitySourceDestroy),
		Steps:        steps,
	})
}
