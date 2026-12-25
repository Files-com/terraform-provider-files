package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	automation_run "github.com/Files-com/files-sdk-go/v3/automationrun"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &automationRunDataSource{}
	_ datasource.DataSourceWithConfigure = &automationRunDataSource{}
)

func NewAutomationRunDataSource() datasource.DataSource {
	return &automationRunDataSource{}
}

type automationRunDataSource struct {
	client *automation_run.Client
}

type automationRunDataSourceModel struct {
	Id                   types.Int64   `tfsdk:"id"`
	CompletedAt          types.String  `tfsdk:"completed_at"`
	CreatedAt            types.String  `tfsdk:"created_at"`
	Status               types.String  `tfsdk:"status"`
	AutomationId         types.Int64   `tfsdk:"automation_id"`
	AutomationVersionId  types.Int64   `tfsdk:"automation_version_id"`
	Version              types.Int64   `tfsdk:"version"`
	WorkspaceId          types.Int64   `tfsdk:"workspace_id"`
	InitiatingUserId     types.Int64   `tfsdk:"initiating_user_id"`
	InitiatingInterface  types.String  `tfsdk:"initiating_interface"`
	CancelRequestedAt    types.String  `tfsdk:"cancel_requested_at"`
	RetryAt              types.String  `tfsdk:"retry_at"`
	RetriedAt            types.String  `tfsdk:"retried_at"`
	RetriedInRunId       types.Int64   `tfsdk:"retried_in_run_id"`
	RetryOfRunId         types.Int64   `tfsdk:"retry_of_run_id"`
	RerunOfRunId         types.Int64   `tfsdk:"rerun_of_run_id"`
	RerunFromNodeId      types.String  `tfsdk:"rerun_from_node_id"`
	Runtime              types.Float64 `tfsdk:"runtime"`
	SuccessfulOperations types.Int64   `tfsdk:"successful_operations"`
	FailedOperations     types.Int64   `tfsdk:"failed_operations"`
	Definition           types.Dynamic `tfsdk:"definition"`
	ApplicationActions   types.Dynamic `tfsdk:"application_actions"`
	NodeStates           types.Dynamic `tfsdk:"node_states"`
	ExecutionNodes       types.Dynamic `tfsdk:"execution_nodes"`
	JournalUrl           types.String  `tfsdk:"journal_url"`
	StatusMessagesUrl    types.String  `tfsdk:"status_messages_url"`
}

func (r *automationRunDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	sdk_config, ok := req.ProviderData.(files_sdk.Config)

	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected files_sdk.Config, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)

		return
	}

	r.client = &automation_run.Client{Config: sdk_config}
}

func (r *automationRunDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation_run"
}

func (r *automationRunDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An AutomationRun is a record with information about a single execution of a given Automation.\n\nAutomation Runs can be retried upon `failure` or `partial_failure` by setting the `retry_on_failure_interval_in_minutes` and `retry_on_failure_number_of_attempts` settings on the associated Automation.\n\nWhen retries occur, a new AutomationRun will be created for each retry.  The property `retry_at` on the original run, if set, represents when that run will be retried next.  The properties `retried_at` and `retried_in_run_id` will be set in the original run that failed, at the time of retry.  The property `retry_of_run_id` will be set in the new run.\n\nRe-running an Automation Run from a node takes the place of any retry scheduled for it.  Unless the original run succeeded, the properties `retried_at` and `retried_in_run_id` will be set in the original run.  The property `rerun_of_run_id` will be set in the new run.  A run with `retried_in_run_id` set cannot be re-run.  Re-run the latest run instead.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "ID.",
				Required:    true,
			},
			"completed_at": schema.StringAttribute{
				Description: "Automation run completion/failure date/time.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Automation run start date/time.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "The status of the AutomationRun. One of `queued`, `running`, `success`, `partial_failure`, `failure`, `skipped`, or `canceled`.",
				Computed:    true,
			},
			"automation_id": schema.Int64Attribute{
				Description: "ID of the associated Automation.",
				Computed:    true,
			},
			"automation_version_id": schema.Int64Attribute{
				Description: "ID of the immutable Automation version pinned by this run.",
				Computed:    true,
			},
			"version": schema.Int64Attribute{
				Description: "Pinned Automation v2 definition version.",
				Computed:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace ID.",
				Computed:    true,
			},
			"initiating_user_id": schema.Int64Attribute{
				Description: "User who initiated a Shared Workflow run.",
				Computed:    true,
			},
			"initiating_interface": schema.StringAttribute{
				Description: "Interface from which the Shared Workflow was started.",
				Computed:    true,
			},
			"cancel_requested_at": schema.StringAttribute{
				Description: "Date/time at which cancellation was requested.",
				Computed:    true,
			},
			"retry_at": schema.StringAttribute{
				Description: "If set, this automation will be retried at this date/time due to `failure` or `partial_failure`.",
				Computed:    true,
			},
			"retried_at": schema.StringAttribute{
				Description: "If set, this Automation run was retried due to `failure` or `partial_failure`.",
				Computed:    true,
			},
			"retried_in_run_id": schema.Int64Attribute{
				Description: "ID of the run that is or will be retrying this run.",
				Computed:    true,
			},
			"retry_of_run_id": schema.Int64Attribute{
				Description: "ID of the original run that this run is retrying.",
				Computed:    true,
			},
			"rerun_of_run_id": schema.Int64Attribute{
				Description: "ID of the run whose persisted node outputs this run reused.",
				Computed:    true,
			},
			"rerun_from_node_id": schema.StringAttribute{
				Description: "Node at which this run resumed execution.",
				Computed:    true,
			},
			"runtime": schema.Float64Attribute{
				Description: "Automation run runtime.",
				Computed:    true,
			},
			"successful_operations": schema.Int64Attribute{
				Description: "Count of successful operations.",
				Computed:    true,
			},
			"failed_operations": schema.Int64Attribute{
				Description: "Count of failed operations.",
				Computed:    true,
			},
			"definition": schema.DynamicAttribute{
				Description: "Automation definition snapshot pinned by this run. For performance reasons, this is not provided when listing Automation runs.",
				Computed:    true,
			},
			"application_actions": schema.DynamicAttribute{
				Description: "Normalized application action metadata keyed by pinned action fingerprint.",
				Computed:    true,
			},
			"node_states": schema.DynamicAttribute{
				Description: "Status and execution stage for each node in this run. For performance reasons, this is not provided when listing Automation runs.",
				Computed:    true,
			},
			"execution_nodes": schema.DynamicAttribute{
				Description: "Execution status, timing, and bounded output summaries for each node. For performance reasons, this is not provided when listing Automation runs.",
				Computed:    true,
			},
			"journal_url": schema.StringAttribute{
				Description: "Link to the run journal artifact.",
				Computed:    true,
			},
			"status_messages_url": schema.StringAttribute{
				Description: "Link to status messages log file.",
				Computed:    true,
			},
		},
	}
}

func (r *automationRunDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data automationRunDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAutomationRunFind := files_sdk.AutomationRunFindParams{}
	paramsAutomationRunFind.Id = data.Id.ValueInt64()

	automationRun, err := r.client.Find(paramsAutomationRunFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files AutomationRun",
			"Could not read automation_run id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, automationRun, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *automationRunDataSource) populateDataSourceModel(ctx context.Context, automationRun files_sdk.AutomationRun, state *automationRunDataSourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(automationRun.Id)
	if err := lib.TimeToStringType(ctx, path.Root("completed_at"), automationRun.CompletedAt, &state.CompletedAt); err != nil {
		diags.AddError(
			"Error Creating Files AutomationRun",
			"Could not convert state completed_at to string: "+err.Error(),
		)
	}
	if err := lib.TimeToStringType(ctx, path.Root("created_at"), automationRun.CreatedAt, &state.CreatedAt); err != nil {
		diags.AddError(
			"Error Creating Files AutomationRun",
			"Could not convert state created_at to string: "+err.Error(),
		)
	}
	state.Status = types.StringValue(automationRun.Status)
	state.AutomationId = types.Int64Value(automationRun.AutomationId)
	state.AutomationVersionId = types.Int64Value(automationRun.AutomationVersionId)
	state.Version = types.Int64Value(automationRun.Version)
	state.WorkspaceId = types.Int64Value(automationRun.WorkspaceId)
	state.InitiatingUserId = types.Int64Value(automationRun.InitiatingUserId)
	state.InitiatingInterface = types.StringValue(automationRun.InitiatingInterface)
	if err := lib.TimeToStringType(ctx, path.Root("cancel_requested_at"), automationRun.CancelRequestedAt, &state.CancelRequestedAt); err != nil {
		diags.AddError(
			"Error Creating Files AutomationRun",
			"Could not convert state cancel_requested_at to string: "+err.Error(),
		)
	}
	if err := lib.TimeToStringType(ctx, path.Root("retry_at"), automationRun.RetryAt, &state.RetryAt); err != nil {
		diags.AddError(
			"Error Creating Files AutomationRun",
			"Could not convert state retry_at to string: "+err.Error(),
		)
	}
	if err := lib.TimeToStringType(ctx, path.Root("retried_at"), automationRun.RetriedAt, &state.RetriedAt); err != nil {
		diags.AddError(
			"Error Creating Files AutomationRun",
			"Could not convert state retried_at to string: "+err.Error(),
		)
	}
	state.RetriedInRunId = types.Int64Value(automationRun.RetriedInRunId)
	state.RetryOfRunId = types.Int64Value(automationRun.RetryOfRunId)
	state.RerunOfRunId = types.Int64Value(automationRun.RerunOfRunId)
	state.RerunFromNodeId = types.StringValue(automationRun.RerunFromNodeId)
	state.Runtime = types.Float64Value(automationRun.Runtime)
	state.SuccessfulOperations = types.Int64Value(automationRun.SuccessfulOperations)
	state.FailedOperations = types.Int64Value(automationRun.FailedOperations)
	state.Definition, propDiags = lib.ToDynamic(ctx, path.Root("definition"), automationRun.Definition, state.Definition.UnderlyingValue())
	diags.Append(propDiags...)
	state.ApplicationActions, propDiags = lib.ToDynamic(ctx, path.Root("application_actions"), automationRun.ApplicationActions, state.ApplicationActions.UnderlyingValue())
	diags.Append(propDiags...)
	state.NodeStates, propDiags = lib.ToDynamic(ctx, path.Root("node_states"), automationRun.NodeStates, state.NodeStates.UnderlyingValue())
	diags.Append(propDiags...)
	state.ExecutionNodes, propDiags = lib.ToDynamic(ctx, path.Root("execution_nodes"), automationRun.ExecutionNodes, state.ExecutionNodes.UnderlyingValue())
	diags.Append(propDiags...)
	state.JournalUrl = types.StringValue(automationRun.JournalUrl)
	state.StatusMessagesUrl = types.StringValue(automationRun.StatusMessagesUrl)

	return
}
