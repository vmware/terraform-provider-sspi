// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"os"
	"testing"
)

// Acceptance workflows. Go runs top-level tests in file-name order, which is no
// way to say "the backup target is configured before a backup is taken", so
// tests that depend on each other's appliance state are grouped into one
// workflow test and ordered here. Both workflows sit in this one file, and
// within a file Go runs tests in source order, so the order below is the run
// order. Run one step with, for example,
// -run 'TestAccBackupRestoreWorkflow/Restore'.

// testAccWorkflowStep is one named step of an ordered acceptance workflow.
type testAccWorkflowStep struct {
	name string
	run  func(t *testing.T)
}

// testAccRunWorkflow runs steps one after another as subtests, in the order
// given. It skips unless TF_ACC is set, the same switch resource.Test uses. A
// step that skips itself (missing environment variable, opt-in not given, no
// backup target) stays skipped and does not stop the steps after it.
func testAccRunWorkflow(t *testing.T, steps []testAccWorkflowStep) {
	t.Helper()

	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance tests skipped unless TF_ACC is set")
	}
	for _, step := range steps {
		t.Run(step.name, step.run)
	}
}

// TestAccIdentityWorkflow covers authentication and users. LdapAndRoleBinding
// is a chain: the LDAP source is registered before a user of it is bound, and
// the binding is removed before the source, which the appliance refuses to
// delete while remote users are bound. The other steps are independent.
func TestAccIdentityWorkflow(t *testing.T) {
	testAccRunWorkflow(t, []testAccWorkflowStep{
		{"LdapAndRoleBinding", testAccLdapAndRoleBinding},
		{"RoleBindingDataSource_LocalUser", testAccRoleBindingDataSourceLocalUser},
		{"UserPassword_AdminReset", testAccUserPasswordResource_AdminReset},
		{"UserPassword_SelfChangeMissingCurrentPassword", testAccUserPasswordResource_SelfChangeMissingCurrentPassword},
	})
}

// TestAccBundleWorkflow covers the depot bundles. It runs before the
// backup workflow: the uploads are the slowest and bulkiest tests, and a backup
// is refused while one runs (error 972088).
func TestAccBundleWorkflow(t *testing.T) {
	testAccRunWorkflow(t, []testAccWorkflowStep{
		{"Remote", testAccBundleRemoteResource},
		{"Remote_ImportFailed", testAccBundleRemoteResource_ImportFailed},
		{"Local", testAccBundleLocalResource},
		{"Remote_Replace", testAccBundleRemoteResource_Replace},
		{"LocalAndRemoteParallel", testAccBundleLocalAndRemoteParallel},
	})
}

// TestAccBackupRestoreWorkflow covers the backup target, backups and restore:
//
//  1. The two validation tests change nothing on the appliance.
//  2. BackupLifecycle configures the backup target and the INTERVAL recurring schedule
//     and takes a backup. The API has no delete for these, so they stay on the
//     appliance, and the recurring schedule is left disabled. The two
//     RecurringBackupConfig steps then cover rejected schedules and WEEKLY.
//  3. Backup takes more backups and needs the target from step 2; it skips
//     itself rather than overwrite a target it did not configure, so the
//     BackupTargetConfigured step makes that dependency explicit.
//  4. Restore reverts the appliance to a backup it takes itself, so it runs
//     last. A restore is refused while a backup runs (error 972022), and a
//     backup is refused while a bundle upload runs (error 972088), which is
//     why the recurring schedule is disabled and the bundle tests finish
//     before this workflow starts.
func TestAccBackupRestoreWorkflow(t *testing.T) {
	testAccRunWorkflow(t, []testAccWorkflowStep{
		{"BackupConfig_TrailingSlashRejected", testAccBackupConfigTrailingSlashRejected},
		{"Backup_InvalidBackupType", testAccBackupResource_InvalidBackupType},
		{"BackupLifecycle", testAccBackupLifecycle},
		{"RecurringBackupConfig_Rejected", testAccRecurringBackupRejected},
		{"RecurringBackupConfig_Weekly", testAccRecurringBackupWeekly},
		{"BackupTargetConfigured", testAccRequireBackupConfigured},
		{"Backup", testAccBackupResource},
		{"Restore", testAccRestoreResource},
	})
}

// TestAccInfrastructureWorkflow covers the vCenter provider and the platform,
// in dependency order. VsphereProviderAndPlatform deletes every existing
// platform, then every existing provider (a provider in use cannot be
// deregistered; needs SSP_TEST_ALLOW_DESTROY_EXISTING=true), registers the
// provider, deploys a platform on it, reads both back through the data sources
// and the bundle through its data source, and Terraform destroys the platform
// before the provider. It leaves the appliance without a platform or a
// provider, so run it only against a disposable lab, and not twice in a row.
// It is the LAST workflow: the backup workflow needs a deployed platform
// (error 972082 otherwise), so everything else runs before this one removes it.
func TestAccInfrastructureWorkflow(t *testing.T) {
	testAccRunWorkflow(t, []testAccWorkflowStep{
		{"VsphereProviderAndPlatform", testAccVsphereProviderAndPlatform},
	})
}
