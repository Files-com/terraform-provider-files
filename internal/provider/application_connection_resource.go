package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	application_connection "github.com/Files-com/files-sdk-go/v3/applicationconnection"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = &applicationConnectionResource{}
	_ resource.ResourceWithConfigure   = &applicationConnectionResource{}
	_ resource.ResourceWithImportState = &applicationConnectionResource{}
)

func NewApplicationConnectionResource() resource.Resource {
	return &applicationConnectionResource{}
}

type applicationConnectionResource struct {
	client *application_connection.Client
}

type applicationConnectionResourceModel struct {
	Name           types.String  `tfsdk:"name"`
	ApplicationKey types.String  `tfsdk:"application_key"`
	Origin         types.String  `tfsdk:"origin"`
	WorkspaceId    types.Int64   `tfsdk:"workspace_id"`
	SecretId       types.Int64   `tfsdk:"secret_id"`
	Id             types.Int64   `tfsdk:"id"`
	Authentication types.Dynamic `tfsdk:"authentication"`
	CreatedAt      types.String  `tfsdk:"created_at"`
	UpdatedAt      types.String  `tfsdk:"updated_at"`
}

func (r *applicationConnectionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = &application_connection.Client{Config: sdk_config}
}

func (r *applicationConnectionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_connection"
}

func (r *applicationConnectionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Description: "Connection display name.",
				Required:    true,
			},
			"application_key": schema.StringAttribute{
				Description: "Application key from the Automation applications list.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"origin": schema.StringAttribute{
				Description: "HTTPS origin for this connection.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace that owns this connection.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
					int64planmodifier.RequiresReplace(),
				},
			},
			"secret_id": schema.Int64Attribute{
				Description: "ID of the credential in the Secret Store, if the connection uses a credential.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"id": schema.Int64Attribute{
				Description: "Connection ID.",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"authentication": schema.DynamicAttribute{
				Description: "Current credential type and placement, without the secret value.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Time the connection was created.",
				Computed:    true,
			},
			"updated_at": schema.StringAttribute{
				Description: "Time the connection was updated.",
				Computed:    true,
			},
		},
	}
}

func (r *applicationConnectionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan applicationConnectionResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config applicationConnectionResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsApplicationConnectionCreate := files_sdk.ApplicationConnectionCreateParams{}
	paramsApplicationConnectionCreate.Name = plan.Name.ValueString()
	paramsApplicationConnectionCreate.SecretId = plan.SecretId.ValueInt64()
	paramsApplicationConnectionCreate.ApplicationKey = plan.ApplicationKey.ValueString()
	paramsApplicationConnectionCreate.Origin = plan.Origin.ValueString()
	paramsApplicationConnectionCreate.WorkspaceId = plan.WorkspaceId.ValueInt64()

	if resp.Diagnostics.HasError() {
		return
	}

	applicationConnection, err := r.client.Create(paramsApplicationConnectionCreate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Files ApplicationConnection",
			"Could not create application_connection, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, applicationConnection, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *applicationConnectionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state applicationConnectionResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsApplicationConnectionFind := files_sdk.ApplicationConnectionFindParams{}
	paramsApplicationConnectionFind.Id = state.Id.ValueInt64()

	applicationConnection, err := r.client.Find(paramsApplicationConnectionFind, files_sdk.WithContext(ctx))
	if err != nil {
		if files_sdk.IsNotExist(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading Files ApplicationConnection",
			"Could not read application_connection id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, applicationConnection, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *applicationConnectionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan applicationConnectionResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config applicationConnectionResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsApplicationConnectionUpdate := map[string]interface{}{}
	if !plan.Id.IsNull() && !plan.Id.IsUnknown() {
		paramsApplicationConnectionUpdate["id"] = plan.Id.ValueInt64()
	}
	if !config.Name.IsNull() && !config.Name.IsUnknown() {
		paramsApplicationConnectionUpdate["name"] = config.Name.ValueString()
	}
	if !config.SecretId.IsNull() && !config.SecretId.IsUnknown() {
		paramsApplicationConnectionUpdate["secret_id"] = config.SecretId.ValueInt64()
	}

	if resp.Diagnostics.HasError() {
		return
	}

	applicationConnection, err := r.client.UpdateWithMap(paramsApplicationConnectionUpdate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Files ApplicationConnection",
			"Could not update application_connection, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, applicationConnection, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *applicationConnectionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state applicationConnectionResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsApplicationConnectionDelete := files_sdk.ApplicationConnectionDeleteParams{}
	paramsApplicationConnectionDelete.Id = state.Id.ValueInt64()

	err := r.client.Delete(paramsApplicationConnectionDelete, files_sdk.WithContext(ctx))
	if err != nil && !files_sdk.IsNotExist(err) {
		resp.Diagnostics.AddError(
			"Error Deleting Files ApplicationConnection",
			"Could not delete application_connection id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
	}
}

func (r *applicationConnectionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	idParts := strings.SplitN(req.ID, ",", 1)

	if len(idParts) != 1 || idParts[0] == "" {
		resp.Diagnostics.AddError(
			"Unexpected Import Identifier",
			fmt.Sprintf("Expected import identifier with format: id. Got: %q", req.ID),
		)
		return
	}

	idPart, err := strconv.ParseFloat(idParts[0], 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Parsing ID",
			"Could not parse id: "+err.Error(),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), idPart)...)

}

func (r *applicationConnectionResource) populateResourceModel(ctx context.Context, applicationConnection files_sdk.ApplicationConnection, state *applicationConnectionResourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(applicationConnection.Id)
	state.WorkspaceId = types.Int64Value(applicationConnection.WorkspaceId)
	state.Name = types.StringValue(applicationConnection.Name)
	state.ApplicationKey = types.StringValue(applicationConnection.ApplicationKey)
	state.Origin = types.StringValue(applicationConnection.Origin)
	state.SecretId = types.Int64Value(applicationConnection.SecretId)
	state.Authentication, propDiags = lib.ToDynamic(ctx, path.Root("authentication"), applicationConnection.Authentication, state.Authentication.UnderlyingValue())
	diags.Append(propDiags...)
	if err := lib.TimeToStringType(ctx, path.Root("created_at"), applicationConnection.CreatedAt, &state.CreatedAt); err != nil {
		diags.AddError(
			"Error Creating Files ApplicationConnection",
			"Could not convert state created_at to string: "+err.Error(),
		)
	}
	if err := lib.TimeToStringType(ctx, path.Root("updated_at"), applicationConnection.UpdatedAt, &state.UpdatedAt); err != nil {
		diags.AddError(
			"Error Creating Files ApplicationConnection",
			"Could not convert state updated_at to string: "+err.Error(),
		)
	}

	return
}
