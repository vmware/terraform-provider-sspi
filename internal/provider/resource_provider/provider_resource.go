// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.

package provider

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"

	"github.com/vmware/terraform-provider-sspi/internal/client/api_client"
)

// providerPollInterval and providerPollTimeout are vars, not consts, so unit
// tests in this package can temporarily shrink them (save/restore) to
// exercise the multi-iteration polling loop and deadline logic in
// waitForProviderStatus in milliseconds instead of the real 15s/90min
// production values.
var (
	providerPollInterval = 15 * time.Second
	providerPollTimeout  = 90 * time.Minute
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &ProviderResource{}
var _ resource.ResourceWithImportState = &ProviderResource{}

func NewProviderResource() resource.Resource {
	return &ProviderResource{}
}

// ProviderResource defines the resource implementation.
type ProviderResource struct {
	client *api_client.ClientWithResponses
}

// ProviderResourceModel describes the resource data model.
type ProviderResourceModel struct {
	ID              types.String `tfsdk:"id"`
	Server          types.String `tfsdk:"server"`
	User            types.String `tfsdk:"user"`
	Password        types.String `tfsdk:"password"`
	PasswordVersion types.Int64  `tfsdk:"password_version"`
	Certificate     types.String `tfsdk:"certificate"`
	State           types.String `tfsdk:"state"`
	InstanceID      types.String `tfsdk:"instance_id"`
	CreatedAt       types.String `tfsdk:"created_at"`
	UpdatedAt       types.String `tfsdk:"updated_at"`
}

func (r *ProviderResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vsphere_provider"
}

func (r *ProviderResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a vSphere Provider connection in the SSPI.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Unique identifier for the vSphere provider.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"server": schema.StringAttribute{
				MarkdownDescription: "The IP address or FQDN of the vCenter Server.",
				Required:            true,
			},
			"user": schema.StringAttribute{
				MarkdownDescription: "The username used to connect to vCenter (e.g. administrator@vsphere.local).",
				Required:            true,
			},
			"password_version": schema.Int64Attribute{
				MarkdownDescription: "Arbitrary value that triggers an update when it changes. Terraform cannot detect a change to " +
					"the write-only `password` (never stored in the plan or state; requires Terraform 1.11 or later), so bump this whenever it is rotated.",
				Optional: true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "The password for the vCenter user.",
				Required:            true,
				WriteOnly:           true,
			},
			"certificate": schema.StringAttribute{
				MarkdownDescription: "The full PEM-encoded TLS certificate of the vCenter Server " +
					"(`-----BEGIN CERTIFICATE-----...-----END CERTIFICATE-----`), not a SHA thumbprint/fingerprint " +
					"— confirmed against `apis/sspi/sspi-api.yaml`'s `Provider.certificate` schema and live API " +
					"behavior, which rejects a bare thumbprint with a govc \"cannot be used as a trusted CA " +
					"certificate\" error.",
				Required: true,
			},
			"state": schema.StringAttribute{
				MarkdownDescription: "JSON-encoded additional metadata about the provider, as reported by the API.",
				Computed:            true,
			},
			"instance_id": schema.StringAttribute{
				MarkdownDescription: "The instance ID of the vSphere provider in the SSPI appliance.",
				Computed:            true,
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "Resource creation time.",
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "Resource last update time.",
				Computed:            true,
			},
		},
	}
}

func (r *ProviderResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clientProvider, ok := req.ProviderData.(interface {
		GetAPI() *api_client.ClientWithResponses
	})

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected provider data with GetAPI(), got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = clientProvider.GetAPI()
	if r.client == nil {
		resp.Diagnostics.AddError(
			"SSPI Appliance Not Configured",
			"This resource requires the SSPI appliance connection to be configured on the provider "+
				"(\"sspi_host\", \"sspi_username\", and \"sspi_password\", or the SSPI_HOST, SSPI_USERNAME, "+
				"and SSPI_PASSWORD environment variables).",
		)
		return
	}
}

func (r *ProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ProviderResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values are null in the plan; read them from the config.
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &data.Password)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var cert *string
	if v := data.Certificate.ValueString(); v != "" {
		cert = &v
	}

	createReq := api_client.VsphereProviderDefinition{
		Server:      data.Server.ValueString(),
		User:        data.User.ValueString(),
		Password:    new(data.Password.ValueString()),
		Certificate: cert,
	}

	tflog.Debug(ctx, "Creating SSPI Provider")

	createResp, err := r.client.CreateVsphereProviderWithResponse(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating SSPI Provider",
			"Could not create SSPI Provider, unexpected error: "+err.Error(),
		)
		return
	}

	if createResp.JSON200 == nil || createResp.JSON200.Id == nil {
		resp.Diagnostics.AddError(
			"Error creating SSPI Provider",
			fmt.Sprintf("Unexpected response from API: %d, body: %s", createResp.StatusCode(), string(createResp.Body)),
		)
		return
	}

	data.ID = types.StringValue(*createResp.JSON200.Id)

	// Fetch full state from SSPI
	found := r.readProvider(ctx, data.ID.ValueString(), &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			"Error creating SSPI Provider",
			"SSPI Provider was created but could not be found immediately afterward.",
		)
		return
	}

	tflog.Trace(ctx, "Created SSPI Provider", map[string]any{"id": data.ID.ValueString()})
	// Never persist write-only secrets.
	data.Password = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ProviderResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found := r.readProvider(ctx, data.ID.ValueString(), &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// readProvider reads the vSphere provider into data, returning false (with no
// error) if the provider no longer exists (HTTP 404), so callers can decide
// whether that means "drop it from state" (Read) or "unexpected" (Create/Update).
func (r *ProviderResource) readProvider(ctx context.Context, id string, data *ProviderResourceModel, diags *diag.Diagnostics) bool {
	tflog.Debug(ctx, "Reading SSPI Provider", map[string]any{"id": id})

	readResp, err := r.client.GetVsphereProviderWithResponse(ctx, id)
	if err != nil {
		diags.AddError(
			"Error reading SSPI Provider",
			"Could not read SSPI Provider: "+err.Error(),
		)
		return false
	}

	if readResp.StatusCode() == http.StatusNotFound {
		return false
	}

	if readResp.JSON200 == nil {
		diags.AddError(
			"Error reading SSPI Provider",
			fmt.Sprintf("Unexpected response from API: %d, body: %s", readResp.StatusCode(), string(readResp.Body)),
		)
		return false
	}

	prov := readResp.JSON200
	if prov.Id != nil {
		data.ID = types.StringValue(*prov.Id)
	}
	data.Server = types.StringValue(prov.Server)
	// user and certificate are Required (not Computed), so a value already present in
	// data (the configured value, during Create/Update) must be preserved unchanged -
	// the API returns SSPI's own auto-generated service account in "user" (not the
	// admin user actually used to register the provider) and never returns
	// "certificate" at all, so overwriting either here would violate the framework's
	// post-apply consistency check ("Provider produced inconsistent result after
	// apply"). When data starts empty (e.g. a plain Read right after `terraform
	// import`), populate them from the API as the best available information.
	if data.User.IsNull() || data.User.ValueString() == "" {
		data.User = types.StringValue(prov.User)
	}
	if data.Certificate.IsNull() && prov.Certificate != nil {
		data.Certificate = types.StringValue(*prov.Certificate)
	}
	if prov.State != nil {
		data.State = types.StringValue(*prov.State)
	} else {
		data.State = types.StringNull()
	}
	if prov.InstanceId != nil {
		data.InstanceID = types.StringValue(*prov.InstanceId)
	} else {
		data.InstanceID = types.StringNull()
	}
	if prov.UnderscoreCreateTime != nil {
		data.CreatedAt = types.StringValue(time.UnixMilli(*prov.UnderscoreCreateTime).UTC().Format(time.RFC3339))
	}
	if prov.UnderscoreLastModifiedTime != nil {
		data.UpdatedAt = types.StringValue(time.UnixMilli(*prov.UnderscoreLastModifiedTime).UTC().Format(time.RFC3339))
	}
	return true
}

func (r *ProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ProviderResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Write-only values are null in the plan; read them from the config.
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("password"), &data.Password)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Fetch the current revision so this PUT isn't rejected by the backend's
	// optimistic-locking check (missing _revision -> 428, stale -> 412).
	currentResp, err := r.client.GetVsphereProviderWithResponse(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading current SSPI Provider", err.Error())
		return
	}
	if currentResp.JSON200 == nil {
		resp.Diagnostics.AddError(
			"Error reading current SSPI Provider",
			fmt.Sprintf("Unexpected response from API: %d, body: %s", currentResp.StatusCode(), string(currentResp.Body)),
		)
		return
	}

	updateReq := api_client.VsphereProviderDefinition{
		Server:             data.Server.ValueString(),
		User:               data.User.ValueString(),
		Password:           new(data.Password.ValueString()),
		Certificate:        new(data.Certificate.ValueString()),
		UnderscoreRevision: currentResp.JSON200.UnderscoreRevision,
	}

	tflog.Debug(ctx, "Updating SSPI Provider", map[string]any{"id": data.ID.ValueString()})

	updateResp, err := r.client.UpdateVsphereProviderWithResponse(ctx, data.ID.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error updating SSPI Provider",
			"Could not update SSPI Provider, unexpected error: "+err.Error(),
		)
		return
	}

	if updateResp.StatusCode() != http.StatusOK && updateResp.StatusCode() != http.StatusAccepted {
		resp.Diagnostics.AddError(
			"Error updating SSPI Provider",
			fmt.Sprintf("Unexpected response from API: %d, body: %s", updateResp.StatusCode(), string(updateResp.Body)),
		)
		return
	}

	// The update is async (202 + status_url); wait for the connection
	// re-validation workflow to reach a terminal state before reporting
	// success, rather than trusting the immediate HTTP response alone.
	if err := r.waitForProviderStatus(ctx, data.ID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error waiting for SSPI Provider update to complete", err.Error())
		return
	}

	found := r.readProvider(ctx, data.ID.ValueString(), &data, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	if !found {
		resp.Diagnostics.AddError(
			"Error updating SSPI Provider",
			"SSPI Provider was updated but could not be found immediately afterward.",
		)
		return
	}

	// Never persist write-only secrets.
	data.Password = types.StringNull()
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// waitForProviderStatus polls GET /sspi/providers/{id}/status until no update
// workflow is actively in flight, returning an error if that workflow ends up
// in a bad terminal state or the connection ends up NOT_CONNECTED.
func (r *ProviderResource) waitForProviderStatus(ctx context.Context, id string) error {
	deadline := time.Now().Add(providerPollTimeout)
	for {
		if time.Now().After(deadline) {
			return fmt.Errorf("timed out after %s waiting for provider %s status to settle", providerPollTimeout, id)
		}

		statusResp, err := r.client.GetProviderStatusWithResponse(ctx, id)
		if err != nil {
			return fmt.Errorf("error polling status for provider %s: %w", id, err)
		}
		if statusResp.JSON200 == nil {
			return fmt.Errorf("unexpected empty status response for provider %s (HTTP %d)", id, statusResp.StatusCode())
		}

		// A workflow only needs waiting on while it's actively running. NOT_STARTED
		// (e.g. the update finished so fast there's no residual workflow to observe)
		// is neither an active state nor one of the recognized terminal states, so the
		// original code fell through this switch without matching anything and never
		// reached the ConnectionStatus check below - it just kept polling for the full
		// providerPollTimeout even though ConnectionStatus already said CONNECTED.
		inFlight := false
		if wf := statusResp.JSON200.WorkflowResults; wf != nil && wf.State != nil {
			switch *wf.State {
			case api_client.WorkflowResultStateQUEUED,
				api_client.WorkflowResultStateRUNNING,
				api_client.WorkflowResultStateSTOPPING,
				api_client.WorkflowResultStateROLLBACKQUEUED,
				api_client.WorkflowResultStateROLLBACKRUNNING,
				api_client.WorkflowResultStateROLLBACKSTOPPING:
				inFlight = true
			case api_client.WorkflowResultStateFAILED,
				api_client.WorkflowResultStateABORTED,
				api_client.WorkflowResultStateSTOPPED,
				api_client.WorkflowResultStateROLLBACKFAILED,
				api_client.WorkflowResultStateROLLBACKSTOPPED:
				return fmt.Errorf("provider %s update workflow ended in state %s", id, *wf.State)
			}
		}

		if !inFlight {
			if cs := statusResp.JSON200.ConnectionStatus; cs != nil && cs.State == api_client.NOTCONNECTED {
				return fmt.Errorf("provider %s is not connected: %s", id, cs.Message)
			}
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(providerPollInterval):
		}
	}
}

func (r *ProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ProviderResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	tflog.Debug(ctx, "Deleting SSPI Provider", map[string]any{"id": data.ID.ValueString()})

	deleteResp, err := r.client.DeleteVsphereProviderWithResponse(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting SSPI Provider",
			"Could not delete SSPI Provider, unexpected error: "+err.Error(),
		)
		return
	}

	if deleteResp.StatusCode() != http.StatusOK && deleteResp.StatusCode() != http.StatusNoContent && deleteResp.StatusCode() != http.StatusNotFound {
		resp.Diagnostics.AddError(
			"Error deleting SSPI Provider",
			fmt.Sprintf("Unexpected response from API: %d, body: %s", deleteResp.StatusCode(), string(deleteResp.Body)),
		)
		return
	}
}

func (r *ProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
