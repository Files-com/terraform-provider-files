package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	application_connection "github.com/Files-com/files-sdk-go/v3/applicationconnection"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &applicationConnectionDataSource{}
	_ datasource.DataSourceWithConfigure = &applicationConnectionDataSource{}
)

func NewApplicationConnectionDataSource() datasource.DataSource {
	return &applicationConnectionDataSource{}
}

type applicationConnectionDataSource struct {
	client *application_connection.Client
}

type applicationConnectionDataSourceModel struct {
	Id             types.Int64   `tfsdk:"id"`
	WorkspaceId    types.Int64   `tfsdk:"workspace_id"`
	Name           types.String  `tfsdk:"name"`
	ApplicationKey types.String  `tfsdk:"application_key"`
	Origin         types.String  `tfsdk:"origin"`
	SecretId       types.Int64   `tfsdk:"secret_id"`
	Authentication types.Dynamic `tfsdk:"authentication"`
	CreatedAt      types.String  `tfsdk:"created_at"`
	UpdatedAt      types.String  `tfsdk:"updated_at"`
}

func (r *applicationConnectionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (r *applicationConnectionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_connection"
}

func (r *applicationConnectionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "Connection ID.",
				Required:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace that owns this connection.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Connection display name.",
				Computed:    true,
			},
			"application_key": schema.StringAttribute{
				Description: "Application key from the Automation applications list.",
				Computed:    true,
			},
			"origin": schema.StringAttribute{
				Description: "HTTPS origin for this connection.",
				Computed:    true,
			},
			"secret_id": schema.Int64Attribute{
				Description: "ID of the credential in the Secret Store, if the connection uses a credential.",
				Computed:    true,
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

func (r *applicationConnectionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data applicationConnectionDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsApplicationConnectionFind := files_sdk.ApplicationConnectionFindParams{}
	paramsApplicationConnectionFind.Id = data.Id.ValueInt64()

	applicationConnection, err := r.client.Find(paramsApplicationConnectionFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files ApplicationConnection",
			"Could not read application_connection id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, applicationConnection, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *applicationConnectionDataSource) populateDataSourceModel(ctx context.Context, applicationConnection files_sdk.ApplicationConnection, state *applicationConnectionDataSourceModel) (diags diag.Diagnostics) {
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
