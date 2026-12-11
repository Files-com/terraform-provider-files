package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	automation_form_filler_preview "github.com/Files-com/files-sdk-go/v3/automationformfillerpreview"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &automationFormFillerPreviewDataSource{}
	_ datasource.DataSourceWithConfigure = &automationFormFillerPreviewDataSource{}
)

func NewAutomationFormFillerPreviewDataSource() datasource.DataSource {
	return &automationFormFillerPreviewDataSource{}
}

type automationFormFillerPreviewDataSource struct {
	client *automation_form_filler_preview.Client
}

type automationFormFillerPreviewDataSourceModel struct {
	Id          types.Int64   `tfsdk:"id"`
	WorkspaceId types.Int64   `tfsdk:"workspace_id"`
	Mode        types.String  `tfsdk:"mode"`
	Status      types.String  `tfsdk:"status"`
	Format      types.String  `tfsdk:"format"`
	Fields      types.Dynamic `tfsdk:"fields"`
	Error       types.Dynamic `tfsdk:"error"`
	PreviewUrl  types.String  `tfsdk:"preview_url"`
	CreatedAt   types.String  `tfsdk:"created_at"`
}

func (r *automationFormFillerPreviewDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &automation_form_filler_preview.Client{Config: sdk_config}
}

func (r *automationFormFillerPreviewDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation_form_filler_preview"
}

func (r *automationFormFillerPreviewDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "Form Filler inspection or preview ID.",
				Required:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace ID. `0` means the default workspace.",
				Computed:    true,
			},
			"mode": schema.StringAttribute{
				Description: "Operation: inspect or preview.",
				Computed:    true,
			},
			"status": schema.StringAttribute{
				Description: "Status: pending, processing, completed, or failed.",
				Computed:    true,
			},
			"format": schema.StringAttribute{
				Description: "Template format: docx, xlsx, or pdf.",
				Computed:    true,
			},
			"fields": schema.DynamicAttribute{
				Description: "Placeholders and block tags with their document locations, or named PDF fields with their types, options, and maximum text lengths.",
				Computed:    true,
			},
			"error": schema.DynamicAttribute{
				Description: "Failure type and message.",
				Computed:    true,
			},
			"preview_url": schema.StringAttribute{
				Description: "Signed PDF preview URL valid for ten minutes.",
				Computed:    true,
			},
			"created_at": schema.StringAttribute{
				Description: "Creation time. Records and generated files expire after 24 hours.",
				Computed:    true,
			},
		},
	}
}

func (r *automationFormFillerPreviewDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data automationFormFillerPreviewDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAutomationFormFillerPreviewFind := files_sdk.AutomationFormFillerPreviewFindParams{}
	paramsAutomationFormFillerPreviewFind.Id = data.Id.ValueInt64()

	automationFormFillerPreview, err := r.client.Find(paramsAutomationFormFillerPreviewFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files AutomationFormFillerPreview",
			"Could not read automation_form_filler_preview id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, automationFormFillerPreview, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *automationFormFillerPreviewDataSource) populateDataSourceModel(ctx context.Context, automationFormFillerPreview files_sdk.AutomationFormFillerPreview, state *automationFormFillerPreviewDataSourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(automationFormFillerPreview.Id)
	state.WorkspaceId = types.Int64Value(automationFormFillerPreview.WorkspaceId)
	state.Mode = types.StringValue(automationFormFillerPreview.Mode)
	state.Status = types.StringValue(automationFormFillerPreview.Status)
	state.Format = types.StringValue(automationFormFillerPreview.Format)
	state.Fields, propDiags = lib.ToDynamic(ctx, path.Root("fields"), automationFormFillerPreview.Fields, state.Fields.UnderlyingValue())
	diags.Append(propDiags...)
	state.Error, propDiags = lib.ToDynamic(ctx, path.Root("error"), automationFormFillerPreview.Error, state.Error.UnderlyingValue())
	diags.Append(propDiags...)
	state.PreviewUrl = types.StringValue(automationFormFillerPreview.PreviewUrl)
	if err := lib.TimeToStringType(ctx, path.Root("created_at"), automationFormFillerPreview.CreatedAt, &state.CreatedAt); err != nil {
		diags.AddError(
			"Error Creating Files AutomationFormFillerPreview",
			"Could not convert state created_at to string: "+err.Error(),
		)
	}

	return
}
