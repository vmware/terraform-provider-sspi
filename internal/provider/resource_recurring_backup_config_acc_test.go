// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider_test

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const accRecurringBackupRes = "sspi_installer_recurring_backup_config.test"

// testAccRecurringBackupRawHCL renders the singleton recurring config with
// caller-supplied schedule type and schedule block, so rejection tests can
// send combinations the helper in resource_backup_lifecycle_acc_test.go
// (INTERVAL only) cannot.
func testAccRecurringBackupRawHCL(enabled bool, scheduleType, scheduleBlock string) string {
	return fmt.Sprintf(`
resource "sspi_installer_recurring_backup_config" "test" {
  enabled              = %t
  backup_type          = "FULL_BACKUP"
  backup_schedule_type = %q
  %s
}
`, enabled, scheduleType, scheduleBlock)
}

// testAccRecurringBackupWeeklyHCL renders a WEEKLY schedule. It stays
// disabled in every test here: enabling a schedule makes the appliance start
// a backup immediately, which would block a later restore (error 972022).
func testAccRecurringBackupWeeklyHCL(days string, hour, minute int) string {
	return testAccRecurringBackupRawHCL(false, "WEEKLY", fmt.Sprintf(`backup_schedule_weekly = {
    days_of_week  = %s
    hour_of_day   = %d
    minute_of_day = %d
  }`, days, hour, minute))
}

// testAccCheckRecurringBackupRetained documents the resource's state-only
// destroy: after Terraform destroys it, the appliance still holds the config.
func testAccCheckRecurringBackupRetained(_ *terraform.State) error {
	client, err := testAccAPIClient()
	if err != nil {
		return err
	}
	resp, err := client.GetRecurringBackupConfigWithResponse(context.Background())
	if err != nil {
		return fmt.Errorf("reading recurring backup config after destroy: %w", err)
	}
	if resp.StatusCode() != http.StatusOK || resp.JSON200 == nil {
		return fmt.Errorf("expected the recurring backup config to be retained on the appliance after destroy (HTTP 200), got HTTP %d", resp.StatusCode())
	}
	return nil
}

// testAccBackupConfigRetained is the same check for sspi_installer_backup_config.
func testAccBackupConfigRetained(_ *terraform.State) error {
	client, err := testAccAPIClient()
	if err != nil {
		return err
	}
	resp, err := client.GetBackupConfigWithResponse(context.Background())
	if err != nil {
		return fmt.Errorf("reading backup config after destroy: %w", err)
	}
	if resp.JSON200 == nil || resp.JSON200.ServerAddress == "" {
		return fmt.Errorf("expected the backup config to be retained on the appliance after destroy, got HTTP %d", resp.StatusCode())
	}
	return nil
}

// testAccRecurringBackupWeekly covers the WEEKLY schedule that the lifecycle
// test (INTERVAL only) does not: create, in-place update of days, hour and
// minute, a no-drift re-plan and import. Destroy is state-only, so
// CheckDestroy asserts the config is still on the appliance (disabled).
func testAccRecurringBackupWeekly(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckRecurringBackupRetained,
		Steps: []resource.TestStep{
			{
				Config: testAccRecurringBackupWeeklyHCL(`["MONDAY", "THURSDAY"]`, 2, 30),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accRecurringBackupRes, "id", "singleton"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "enabled", "false"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_type", "WEEKLY"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_weekly.days_of_week.#", "2"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_weekly.hour_of_day", "2"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_weekly.minute_of_day", "30"),
				),
			},
			// Update in place: more days, another time of day.
			{
				Config: testAccRecurringBackupWeeklyHCL(`["SUNDAY", "WEDNESDAY", "FRIDAY"]`, 23, 5),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_weekly.days_of_week.#", "3"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_weekly.hour_of_day", "23"),
					resource.TestCheckResourceAttr(accRecurringBackupRes, "backup_schedule_weekly.minute_of_day", "5"),
				),
			},
			{
				Config:   testAccRecurringBackupWeeklyHCL(`["SUNDAY", "WEDNESDAY", "FRIDAY"]`, 23, 5),
				PlanOnly: true,
			},
			{
				ResourceName:      accRecurringBackupRes,
				ImportState:       true,
				ImportStateId:     "singleton",
				ImportStateVerify: true,
			},
		},
	})
}

// testAccRecurringBackupRejected checks that the appliance's validation errors
// reach the user: a WEEKLY schedule without its weekly block (the API answers
// "weekly backup schedule not found for schedule type WEEKLY") and an
// unknown schedule type. Nothing is saved, so the appliance is unchanged.
func testAccRecurringBackupRejected(t *testing.T) {
	saveErr := regexp.MustCompile(`Error saving Recurring Backup Configuration`)
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccRecurringBackupRawHCL(false, "WEEKLY", ""),
				ExpectError: saveErr,
			},
			{
				Config:      testAccRecurringBackupRawHCL(false, "NOT_A_SCHEDULE", ""),
				ExpectError: saveErr,
			},
		},
	})
}
