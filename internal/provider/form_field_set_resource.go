package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	form_field_set "github.com/Files-com/files-sdk-go/v3/formfieldset"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/dynamicplanmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                 = &formFieldSetResource{}
	_ resource.ResourceWithConfigure    = &formFieldSetResource{}
	_ resource.ResourceWithImportState  = &formFieldSetResource{}
	_ resource.ResourceWithUpgradeState = &formFieldSetResource{}
)

func NewFormFieldSetResource() resource.Resource {
	return &formFieldSetResource{}
}

type formFieldSetResource struct {
	client *form_field_set.Client
}

type formFieldSetResourceModel struct {
	Title                          types.String  `tfsdk:"title"`
	RequireCompleteMetadataCapture types.Bool    `tfsdk:"require_complete_metadata_capture"`
	FormFields                     types.Dynamic `tfsdk:"form_fields"`
	SkipName                       types.Bool    `tfsdk:"skip_name"`
	SkipEmail                      types.Bool    `tfsdk:"skip_email"`
	SkipCompany                    types.Bool    `tfsdk:"skip_company"`
	UserId                         types.Int64   `tfsdk:"user_id"`
	WorkspaceId                    types.Int64   `tfsdk:"workspace_id"`
	Id                             types.Int64   `tfsdk:"id"`
	FormLayout                     types.List    `tfsdk:"form_layout"`
	InUse                          types.Bool    `tfsdk:"in_use"`
}

func (r *formFieldSetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = &form_field_set.Client{Config: sdk_config}
}

func (r *formFieldSetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_form_field_set"
}

func (r *formFieldSetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.resourceSchema()
}

func (r *formFieldSetResource) resourceSchema() schema.Schema {
	return schema.Schema{
		Description: "A Form Field Set is a custom form that can be used for Share Link and Inbox registrations, Partner Channel uploads, and Shared Workflows.\n\nEach Form Field Set contains one or more Form Fields. A form and all of its form fields are submitted in a single create request. The order of form fields in the array is the order they will be displayed.\n\nOnce created, a form field set can then be associated with one or more bundle(s) and/or inbox(s). Once associated, you will be required to submit well-formatted form-data when creating a bundle-registration or inbox registration.\n\nCustom answers saved on a registration are saved as Custom Metadata on each file uploaded through that registration, with field labels as keys. This applies to existing registrations as well as new ones. Unanswered optional fields and values exceeding 1024 characters are omitted; the first 32 remaining answers in saved form-answer order are captured. Dates use YYYY-MM-DD. Existing answers with unavailable field definitions or unparseable dates are omitted. Built-in name, email, and company fields are excluded. Form answers take precedence over explicit upload metadata. Explicit upload metadata cannot set any label the form has used, including labels of edited or removed fields, so a label without a captured answer stays absent.\n\nMulti-select answers are single CSV records without headers. The complete CSV value, including separators and quoting, counts toward the 1024-character limit. An oversized answer is omitted in full rather than capturing only some selections.\n\nEnable require_complete_metadata_capture to reject answers exceeding these value or count limits instead of omitting them. Uploaded files use the labels and answers accepted at registration even if the form is edited later.\n\nEditing a field definition creates a replacement field with a new ID and preserves the original definition for existing registration answers. Unchanged fields and fields moved within the layout retain their IDs. Use the returned form_layout when submitting new answers or editing the form again.\n\nAuthenticated form field set responses include historical definitions in form_fields so existing answers can still be interpreted. Only IDs in form_layout are current fields. Forms embedded in Share Link and Inbox responses contain current definitions only.",
		Attributes: map[string]schema.Attribute{
			"title": schema.StringAttribute{
				Description: "Title to be displayed",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"require_complete_metadata_capture": schema.BoolAttribute{
				Description: "Reject answers over 1024 characters or more than 32 answered custom fields to ensure complete file metadata capture",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"form_fields": schema.DynamicAttribute{
				Description: "Form fields in display order. Managed state contains the current fields listed in form_layout. The data source also returns historical definitions.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Dynamic{
					lib.DeprecatedJSONEncoding("files_form_field_set.form_fields", "form_fields = [\n  {\n    label              = \"Department\"\n    field_type         = \"dropdown\"\n    required           = true\n    options_for_select = [\"Finance\", \"Sales\"]\n  }\n]", "March 1, 2027", map[string]string{"": "list", "[]": "object", "[].id": "integer", "[].required": "boolean", "[].options_for_select": "list"}, nil),
					lib.RejectJSONNull("Files.com cannot store a null form_fields value. Set form_fields to the list of fields, or to [] to remove every field, instead of jsonencode(null)."),
				},
				PlanModifiers: []planmodifier.Dynamic{
					dynamicplanmodifier.UseStateForUnknown(),
					lib.FixedRecordIDs("id", []string{"required", "form_field_set_id"}),
				},
			},
			"skip_name": schema.BoolAttribute{
				Description: "Any associated InboxRegistrations or BundleRegistrations can be saved without providing name",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"skip_email": schema.BoolAttribute{
				Description: "Any associated InboxRegistrations or BundleRegistrations can be saved without providing email",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"skip_company": schema.BoolAttribute{
				Description: "Any associated InboxRegistrations or BundleRegistrations can be saved without providing company",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"user_id": schema.Int64Attribute{
				Description: "User ID.  Provide a value of `0` to operate the current session's user.",
				Optional:    true,
				WriteOnly:   true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace ID",
				Optional:    true,
				WriteOnly:   true,
			},
			"id": schema.Int64Attribute{
				Description: "Form field set id",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"form_layout": schema.ListAttribute{
				Description: "Layout of the form",
				Computed:    true,
				ElementType: types.Int64Type,
			},
			"in_use": schema.BoolAttribute{
				Description: "Form Field Set is in use by an active Inbox, Share Link, Partner Channel upload destination, or Shared Trigger.",
				Computed:    true,
			},
		},
		Version: 1,
	}
}

func (r *formFieldSetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan formFieldSetResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config formFieldSetResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsFormFieldSetCreate := files_sdk.FormFieldSetCreateParams{}
	paramsFormFieldSetCreate.UserId = config.UserId.ValueInt64()
	paramsFormFieldSetCreate.Title = plan.Title.ValueString()
	if !plan.RequireCompleteMetadataCapture.IsNull() && !plan.RequireCompleteMetadataCapture.IsUnknown() {
		paramsFormFieldSetCreate.RequireCompleteMetadataCapture = plan.RequireCompleteMetadataCapture.ValueBoolPointer()
	}
	paramsFormFieldSetCreate.WorkspaceId = config.WorkspaceId.ValueInt64()
	if !plan.SkipEmail.IsNull() && !plan.SkipEmail.IsUnknown() {
		paramsFormFieldSetCreate.SkipEmail = plan.SkipEmail.ValueBoolPointer()
	}
	if !plan.SkipName.IsNull() && !plan.SkipName.IsUnknown() {
		paramsFormFieldSetCreate.SkipName = plan.SkipName.ValueBoolPointer()
	}
	if !plan.SkipCompany.IsNull() && !plan.SkipCompany.IsUnknown() {
		paramsFormFieldSetCreate.SkipCompany = plan.SkipCompany.ValueBoolPointer()
	}
	createFormFields, diags := lib.JSONValueToAPI(ctx, path.Root("form_fields"), config.FormFields)
	resp.Diagnostics.Append(diags...)
	paramsFormFieldSetCreate.FormFields, diags = lib.JSONToStringMapSlice(path.Root("form_fields"), createFormFields)
	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	var responseBody []byte
	formFieldSet, err := r.client.Create(paramsFormFieldSetCreate, files_sdk.WithContext(ctx), lib.CaptureResponseBody(&responseBody))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Files FormFieldSet",
			"Could not create form_field_set, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, formFieldSet, &plan, responseBody)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *formFieldSetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state formFieldSetResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsFormFieldSetFind := files_sdk.FormFieldSetFindParams{}
	paramsFormFieldSetFind.Id = state.Id.ValueInt64()

	var responseBody []byte
	formFieldSet, err := r.client.Find(paramsFormFieldSetFind, files_sdk.WithContext(ctx), lib.CaptureResponseBody(&responseBody))
	if err != nil {
		if files_sdk.IsNotExist(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading Files FormFieldSet",
			"Could not read form_field_set id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, formFieldSet, &state, responseBody)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *formFieldSetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan formFieldSetResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config formFieldSetResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state formFieldSetResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsFormFieldSetUpdate := map[string]interface{}{}
	if !plan.Id.IsNull() && !plan.Id.IsUnknown() {
		paramsFormFieldSetUpdate["id"] = plan.Id.ValueInt64()
	}
	if !config.Title.IsNull() && !config.Title.IsUnknown() {
		paramsFormFieldSetUpdate["title"] = config.Title.ValueString()
	}
	if !config.RequireCompleteMetadataCapture.IsNull() && !config.RequireCompleteMetadataCapture.IsUnknown() {
		paramsFormFieldSetUpdate["require_complete_metadata_capture"] = config.RequireCompleteMetadataCapture.ValueBool()
	}
	if !config.WorkspaceId.IsNull() && !config.WorkspaceId.IsUnknown() {
		paramsFormFieldSetUpdate["workspace_id"] = config.WorkspaceId.ValueInt64()
	}
	if !config.SkipEmail.IsNull() && !config.SkipEmail.IsUnknown() {
		paramsFormFieldSetUpdate["skip_email"] = config.SkipEmail.ValueBool()
	}
	if !config.SkipName.IsNull() && !config.SkipName.IsUnknown() {
		paramsFormFieldSetUpdate["skip_name"] = config.SkipName.ValueBool()
	}
	if !config.SkipCompany.IsNull() && !config.SkipCompany.IsUnknown() {
		paramsFormFieldSetUpdate["skip_company"] = config.SkipCompany.ValueBool()
	}
	if !config.FormFields.IsNull() && !config.FormFields.IsUnknown() {
		updateFormFields, diags := lib.JSONValueToAPI(ctx, path.Root("form_fields"), config.FormFields)
		resp.Diagnostics.Append(diags...)
		paramsFormFieldSetUpdate["form_fields"] = updateFormFields
	}

	if resp.Diagnostics.HasError() {
		return
	}

	var responseBody []byte
	formFieldSet, err := r.client.UpdateWithMap(paramsFormFieldSetUpdate, files_sdk.WithContext(ctx), lib.CaptureResponseBody(&responseBody))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Files FormFieldSet",
			"Could not update form_field_set, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, formFieldSet, &plan, responseBody)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *formFieldSetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state formFieldSetResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsFormFieldSetDelete := files_sdk.FormFieldSetDeleteParams{}
	paramsFormFieldSetDelete.Id = state.Id.ValueInt64()

	err := r.client.Delete(paramsFormFieldSetDelete, files_sdk.WithContext(ctx))
	if err != nil && !files_sdk.IsNotExist(err) {
		resp.Diagnostics.AddError(
			"Error Deleting Files FormFieldSet",
			"Could not delete form_field_set id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
	}
}

func (r *formFieldSetResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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

func (r *formFieldSetResource) populateResourceModel(ctx context.Context, formFieldSet files_sdk.FormFieldSet, state *formFieldSetResourceModel, responseBody []byte) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(formFieldSet.Id)
	state.Title = types.StringValue(formFieldSet.Title)
	state.RequireCompleteMetadataCapture = types.BoolPointerValue(formFieldSet.RequireCompleteMetadataCapture)
	state.FormLayout, propDiags = types.ListValueFrom(ctx, types.Int64Type, formFieldSet.FormLayout)
	diags.Append(propDiags...)
	formFieldsResponse, formFieldsResponseDiags := lib.ResponseProperty(path.Root("form_fields"), responseBody, "form_fields")
	diags.Append(formFieldsResponseDiags...)
	state.FormFields, propDiags = lib.APIToDynamicJSON(ctx, path.Root("form_fields"), lib.CurrentFormFields(formFieldSet, formFieldsResponse), state.FormFields, []string{}, []string{}, "form_fields")
	diags.Append(propDiags...)
	state.SkipName = types.BoolPointerValue(formFieldSet.SkipName)
	state.SkipEmail = types.BoolPointerValue(formFieldSet.SkipEmail)
	state.SkipCompany = types.BoolPointerValue(formFieldSet.SkipCompany)
	state.InUse = types.BoolPointerValue(formFieldSet.InUse)

	return
}
