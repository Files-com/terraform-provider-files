package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	partner_channel_template "github.com/Files-com/files-sdk-go/v3/partnerchanneltemplate"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &partnerChannelTemplateDataSource{}
	_ datasource.DataSourceWithConfigure = &partnerChannelTemplateDataSource{}
)

func NewPartnerChannelTemplateDataSource() datasource.DataSource {
	return &partnerChannelTemplateDataSource{}
}

type partnerChannelTemplateDataSource struct {
	client *partner_channel_template.Client
}

type partnerChannelTemplateDataSourceModel struct {
	Id                             types.Int64   `tfsdk:"id"`
	WorkspaceId                    types.Int64   `tfsdk:"workspace_id"`
	Direction                      types.String  `tfsdk:"direction"`
	UseChannelRoot                 types.Bool    `tfsdk:"use_channel_root"`
	Name                           types.String  `tfsdk:"name"`
	Path                           types.String  `tfsdk:"path"`
	ToPartnerFolderName            types.String  `tfsdk:"to_partner_folder_name"`
	FromPartnerFolderName          types.String  `tfsdk:"from_partner_folder_name"`
	FromPartnerRoutePathPattern    types.String  `tfsdk:"from_partner_route_path_pattern"`
	ToPartnerRoutePathPattern      types.String  `tfsdk:"to_partner_route_path_pattern"`
	ToPartnerManagedFolderPaths    types.List    `tfsdk:"to_partner_managed_folder_paths"`
	FromPartnerManagedFolderPaths  types.List    `tfsdk:"from_partner_managed_folder_paths"`
	FromPartnerUploadForms         types.Dynamic `tfsdk:"from_partner_upload_forms"`
	EffectiveToPartnerFolderName   types.String  `tfsdk:"effective_to_partner_folder_name"`
	EffectiveFromPartnerFolderName types.String  `tfsdk:"effective_from_partner_folder_name"`
}

func (r *partnerChannelTemplateDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &partner_channel_template.Client{Config: sdk_config}
}

func (r *partnerChannelTemplateDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_partner_channel_template"
}

func (r *partnerChannelTemplateDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A PartnerChannelTemplate defines reusable Partner Channel configuration that can be applied to Partners.\n\nRoute path patterns can be fixed paths shared by all assigned Partners, or include {{partner_name}} to expand to a single folder name. Slashes in Partner names become pipes (|).\nLeading and trailing whitespace, percent signs, and null bytes are percent-encoded. Names consisting of . or ..\nbecome %2E or %2E%2E. For example, a Partner named \"Acme \" uses the folder \"Acme%20\", while \"Acme%20\" uses\n\"Acme%2520\". These percent sequences are literal folder-name characters, not URL encoding to decode.\nThe expanded route must point to an existing folder in the same Workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "The unique ID of the Partner Channel Template.",
				Required:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "ID of the Workspace associated with this Partner Channel Template.",
				Computed:    true,
			},
			"direction": schema.StringAttribute{
				Description: "Channel directions. `two_way` enables both directions, `to_partner` enables outgoing downloads, and `from_partner` enables incoming uploads.",
				Computed:    true,
			},
			"use_channel_root": schema.BoolAttribute{
				Description: "Use the Channel folder directly for a one-way exchange. Defaults to false. Cannot be changed after creation. Folder name overrides must be blank when enabled, and the Template must remain one-way.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the Partner Channel Template.",
				Computed:    true,
			},
			"path": schema.StringAttribute{
				Description: "Channel path relative to the Partner root folder. This must be slash-delimited, but it must neither start nor end with a slash. Maximum of 5000 characters.",
				Computed:    true,
			},
			"to_partner_folder_name": schema.StringAttribute{
				Description: "Optional Channel-level to-Partner folder name override.",
				Computed:    true,
			},
			"from_partner_folder_name": schema.StringAttribute{
				Description: "Optional Channel-level from-Partner folder name override.",
				Computed:    true,
			},
			"from_partner_route_path_pattern": schema.StringAttribute{
				Description: "Optional route path pattern for files uploaded by the Partner. Supports {{partner_name}}.",
				Computed:    true,
			},
			"to_partner_route_path_pattern": schema.StringAttribute{
				Description: "Optional route path pattern for files delivered to the Partner. Supports {{partner_name}}.",
				Computed:    true,
			},
			"to_partner_managed_folder_paths": schema.ListAttribute{
				Description: "Managed folder paths inside the to-Partner folder.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"from_partner_managed_folder_paths": schema.ListAttribute{
				Description: "Managed folder paths inside the from-Partner folder.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"from_partner_upload_forms": schema.DynamicAttribute{
				Description: "Form Field Sets attached to From Partner upload destinations. Managed Partner Channels receive copies of these assignments.",
				Computed:    true,
			},
			"effective_to_partner_folder_name": schema.StringAttribute{
				Description: "Resolved to-Partner subfolder name. Null when the direction is disabled or uses the Channel folder directly.",
				Computed:    true,
			},
			"effective_from_partner_folder_name": schema.StringAttribute{
				Description: "Resolved from-Partner subfolder name. Null when the direction is disabled or uses the Channel folder directly.",
				Computed:    true,
			},
		},
	}
}

func (r *partnerChannelTemplateDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data partnerChannelTemplateDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsPartnerChannelTemplateFind := files_sdk.PartnerChannelTemplateFindParams{}
	paramsPartnerChannelTemplateFind.Id = data.Id.ValueInt64()

	var responseBody []byte
	partnerChannelTemplate, err := r.client.Find(paramsPartnerChannelTemplateFind, files_sdk.WithContext(ctx), lib.CaptureResponseBody(&responseBody))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files PartnerChannelTemplate",
			"Could not read partner_channel_template id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, partnerChannelTemplate, &data, responseBody)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *partnerChannelTemplateDataSource) populateDataSourceModel(ctx context.Context, partnerChannelTemplate files_sdk.PartnerChannelTemplate, state *partnerChannelTemplateDataSourceModel, responseBody []byte) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(partnerChannelTemplate.Id)
	state.WorkspaceId = types.Int64Value(partnerChannelTemplate.WorkspaceId)
	state.Direction = types.StringValue(partnerChannelTemplate.Direction)
	state.UseChannelRoot = types.BoolPointerValue(partnerChannelTemplate.UseChannelRoot)
	state.Name = types.StringValue(partnerChannelTemplate.Name)
	state.Path = types.StringValue(partnerChannelTemplate.Path)
	state.ToPartnerFolderName = types.StringValue(partnerChannelTemplate.ToPartnerFolderName)
	state.FromPartnerFolderName = types.StringValue(partnerChannelTemplate.FromPartnerFolderName)
	state.FromPartnerRoutePathPattern = types.StringValue(partnerChannelTemplate.FromPartnerRoutePathPattern)
	state.ToPartnerRoutePathPattern = types.StringValue(partnerChannelTemplate.ToPartnerRoutePathPattern)
	state.ToPartnerManagedFolderPaths, propDiags = types.ListValueFrom(ctx, types.StringType, partnerChannelTemplate.ToPartnerManagedFolderPaths)
	diags.Append(propDiags...)
	state.FromPartnerManagedFolderPaths, propDiags = types.ListValueFrom(ctx, types.StringType, partnerChannelTemplate.FromPartnerManagedFolderPaths)
	diags.Append(propDiags...)
	fromPartnerUploadFormsResponse, fromPartnerUploadFormsResponseDiags := lib.ResponseProperty(path.Root("from_partner_upload_forms"), responseBody, "from_partner_upload_forms")
	diags.Append(fromPartnerUploadFormsResponseDiags...)
	state.FromPartnerUploadForms, propDiags = lib.ToDynamic(ctx, path.Root("from_partner_upload_forms"), fromPartnerUploadFormsResponse, state.FromPartnerUploadForms.UnderlyingValue())
	diags.Append(propDiags...)
	state.EffectiveToPartnerFolderName = types.StringValue(partnerChannelTemplate.EffectiveToPartnerFolderName)
	state.EffectiveFromPartnerFolderName = types.StringValue(partnerChannelTemplate.EffectiveFromPartnerFolderName)

	return
}
