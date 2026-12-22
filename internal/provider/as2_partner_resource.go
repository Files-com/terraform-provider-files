package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	as2_partner "github.com/Files-com/files-sdk-go/v3/as2partner"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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
	_ resource.Resource                 = &as2PartnerResource{}
	_ resource.ResourceWithConfigure    = &as2PartnerResource{}
	_ resource.ResourceWithImportState  = &as2PartnerResource{}
	_ resource.ResourceWithUpgradeState = &as2PartnerResource{}
)

func NewAs2PartnerResource() resource.Resource {
	return &as2PartnerResource{}
}

type as2PartnerResource struct {
	client *as2_partner.Client
}

type as2PartnerResourceModel struct {
	As2StationId               types.Int64   `tfsdk:"as2_station_id"`
	Name                       types.String  `tfsdk:"name"`
	Uri                        types.String  `tfsdk:"uri"`
	ServerCertificate          types.String  `tfsdk:"server_certificate"`
	HttpAuthUsername           types.String  `tfsdk:"http_auth_username"`
	AdditionalHttpHeaders      types.Dynamic `tfsdk:"additional_http_headers"`
	DefaultMimeType            types.String  `tfsdk:"default_mime_type"`
	MdnValidationLevel         types.String  `tfsdk:"mdn_validation_level"`
	SignatureValidationLevel   types.String  `tfsdk:"signature_validation_level"`
	EnableDedicatedIps         types.Bool    `tfsdk:"enable_dedicated_ips"`
	PublicCertificate          types.String  `tfsdk:"public_certificate"`
	HttpAuthPassword           types.String  `tfsdk:"http_auth_password"`
	Pkcs12                     types.String  `tfsdk:"pkcs12"`
	Pkcs12Password             types.String  `tfsdk:"pkcs12_password"`
	Id                         types.Int64   `tfsdk:"id"`
	WorkspaceId                types.Int64   `tfsdk:"workspace_id"`
	HexPublicCertificateSerial types.String  `tfsdk:"hex_public_certificate_serial"`
	PublicCertificateMd5       types.String  `tfsdk:"public_certificate_md5"`
	PublicCertificateSubject   types.String  `tfsdk:"public_certificate_subject"`
	PublicCertificateIssuer    types.String  `tfsdk:"public_certificate_issuer"`
	PublicCertificateSerial    types.String  `tfsdk:"public_certificate_serial"`
	PublicCertificateNotBefore types.String  `tfsdk:"public_certificate_not_before"`
	PublicCertificateNotAfter  types.String  `tfsdk:"public_certificate_not_after"`
}

func (r *as2PartnerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = &as2_partner.Client{Config: sdk_config}
}

func (r *as2PartnerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_as2_partner"
}

func (r *as2PartnerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.resourceSchema()
}

func (r *as2PartnerResource) resourceSchema() schema.Schema {
	return schema.Schema{
		Description: "An AS2Partner is a counterparty of the Files.com site's AS2 connectivity.  Generally you will have one AS2 Partner created for each counterparty with whom you send and/or receive files via AS2.",
		Attributes: map[string]schema.Attribute{
			"as2_station_id": schema.Int64Attribute{
				Description: "ID of the AS2 Station associated with this partner.",
				Required:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "The partner's formal AS2 name.",
				Required:    true,
			},
			"uri": schema.StringAttribute{
				Description: "Public URI where we will send the AS2 messages (via HTTP/HTTPS). Changing this clears the saved HTTP Authentication password unless http_auth_password is provided with the change.",
				Required:    true,
			},
			"server_certificate": schema.StringAttribute{
				Description: "Should we require that the remote HTTP server have a valid SSL Certificate for HTTPS? (This only applies to Outgoing AS2 message from Files.com to a Partner.)",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("require_match", "allow_any"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"http_auth_username": schema.StringAttribute{
				Description: "Username to send to server for HTTP Authentication.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"additional_http_headers": schema.DynamicAttribute{
				Description: "Additional HTTP Headers for outgoing message sent to this partner.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Dynamic{
					lib.DeprecatedJSONEncoding("files_as2_partner.additional_http_headers", "additional_http_headers = {\n  X-Partner = \"acme\"\n}", "March 1, 2027", nil, nil),
				},
				PlanModifiers: []planmodifier.Dynamic{
					dynamicplanmodifier.UseStateForUnknown(),
				},
			},
			"default_mime_type": schema.StringAttribute{
				Description: "Default mime type of the file attached to the encrypted message",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"mdn_validation_level": schema.StringAttribute{
				Description: "How should Files.com evaluate message transfer success based on a partner's MDN response?  This setting does not affect MDN storage; all MDNs received from a partner are always stored. `none`: MDN is stored for informational purposes only, a successful HTTPS transfer is a successful AS2 transfer. `weak`: Inspect the MDN for MIC and Disposition only. `normal`: `weak` plus validate MDN signature matches body, `strict`: `normal` but do not allow signatures from self-signed or incorrectly purposed certificates. `auto`: Automatically set the correct value for this setting based on next mdn received.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("none", "weak", "normal", "strict", "auto"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"signature_validation_level": schema.StringAttribute{
				Description: "Should Files.com require signatures on incoming AS2 messages?  `normal`: require that incoming messages are signed with a valid matching signature. `none`: Unsigned incoming messages are allowed. `auto`: A one-time starting state. The next message received is always accepted and switches this to `normal` if it carries a valid signature, or `none` if it does not.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("normal", "none", "auto"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"enable_dedicated_ips": schema.BoolAttribute{
				Description: "If `true`, we will use your site's dedicated IPs for all outbound connections to this AS2 Partner.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"public_certificate": schema.StringAttribute{
				Description: "Public certificate used for message security.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"http_auth_password": schema.StringAttribute{
				Description: "Password to send to server for HTTP Authentication.",
				Optional:    true,
				WriteOnly:   true,
			},
			"pkcs12": schema.StringAttribute{
				Description: "Base64-encoded PKCS#12 (.pfx or .p12) file containing the partner's public certificate. Provide this instead of public_certificate. Any private key in the file is discarded. A public-only file must contain exactly one certificate.",
				Optional:    true,
				WriteOnly:   true,
			},
			"pkcs12_password": schema.StringAttribute{
				Description: "Password for pkcs12. The file and password are used only for import; the extracted public certificate is stored as PEM.",
				Optional:    true,
				WriteOnly:   true,
			},
			"id": schema.Int64Attribute{
				Description: "ID of the AS2 Partner.",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"workspace_id": schema.Int64Attribute{
				Description: "ID of the Workspace associated with this AS2 Partner.",
				Computed:    true,
			},
			"hex_public_certificate_serial": schema.StringAttribute{
				Description: "Serial of public certificate used for message security in hex format.",
				Computed:    true,
			},
			"public_certificate_md5": schema.StringAttribute{
				Description: "MD5 hash of public certificate used for message security.",
				Computed:    true,
			},
			"public_certificate_subject": schema.StringAttribute{
				Description: "Subject of public certificate used for message security.",
				Computed:    true,
			},
			"public_certificate_issuer": schema.StringAttribute{
				Description: "Issuer of public certificate used for message security.",
				Computed:    true,
			},
			"public_certificate_serial": schema.StringAttribute{
				Description: "Serial of public certificate used for message security.",
				Computed:    true,
			},
			"public_certificate_not_before": schema.StringAttribute{
				Description: "Not before value of public certificate used for message security.",
				Computed:    true,
			},
			"public_certificate_not_after": schema.StringAttribute{
				Description: "Not after value of public certificate used for message security.",
				Computed:    true,
			},
		},
		Version: 1,
	}
}

func (r *as2PartnerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan as2PartnerResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config as2PartnerResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAs2PartnerCreate := files_sdk.As2PartnerCreateParams{}
	if !plan.EnableDedicatedIps.IsNull() && !plan.EnableDedicatedIps.IsUnknown() {
		paramsAs2PartnerCreate.EnableDedicatedIps = plan.EnableDedicatedIps.ValueBoolPointer()
	}
	paramsAs2PartnerCreate.HttpAuthUsername = plan.HttpAuthUsername.ValueString()
	paramsAs2PartnerCreate.HttpAuthPassword = config.HttpAuthPassword.ValueString()
	paramsAs2PartnerCreate.MdnValidationLevel = paramsAs2PartnerCreate.MdnValidationLevel.Enum()[plan.MdnValidationLevel.ValueString()]
	paramsAs2PartnerCreate.SignatureValidationLevel = paramsAs2PartnerCreate.SignatureValidationLevel.Enum()[plan.SignatureValidationLevel.ValueString()]
	paramsAs2PartnerCreate.ServerCertificate = paramsAs2PartnerCreate.ServerCertificate.Enum()[plan.ServerCertificate.ValueString()]
	paramsAs2PartnerCreate.DefaultMimeType = plan.DefaultMimeType.ValueString()
	createAdditionalHttpHeaders, diags := lib.JSONValueToAPI(ctx, path.Root("additional_http_headers"), config.AdditionalHttpHeaders)
	resp.Diagnostics.Append(diags...)
	paramsAs2PartnerCreate.AdditionalHttpHeaders = createAdditionalHttpHeaders
	paramsAs2PartnerCreate.As2StationId = plan.As2StationId.ValueInt64()
	paramsAs2PartnerCreate.Name = plan.Name.ValueString()
	paramsAs2PartnerCreate.Uri = plan.Uri.ValueString()
	paramsAs2PartnerCreate.PublicCertificate = plan.PublicCertificate.ValueString()
	paramsAs2PartnerCreate.Pkcs12 = config.Pkcs12.ValueString()
	paramsAs2PartnerCreate.Pkcs12Password = config.Pkcs12Password.ValueString()

	if resp.Diagnostics.HasError() {
		return
	}

	as2Partner, err := r.client.Create(paramsAs2PartnerCreate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Files As2Partner",
			"Could not create as2_partner, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, as2Partner, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *as2PartnerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state as2PartnerResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAs2PartnerFind := files_sdk.As2PartnerFindParams{}
	paramsAs2PartnerFind.Id = state.Id.ValueInt64()

	as2Partner, err := r.client.Find(paramsAs2PartnerFind, files_sdk.WithContext(ctx))
	if err != nil {
		if files_sdk.IsNotExist(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading Files As2Partner",
			"Could not read as2_partner id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, as2Partner, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *as2PartnerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan as2PartnerResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config as2PartnerResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state as2PartnerResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAs2PartnerUpdate := map[string]interface{}{}
	if !plan.Id.IsNull() && !plan.Id.IsUnknown() {
		paramsAs2PartnerUpdate["id"] = plan.Id.ValueInt64()
	}
	if !config.EnableDedicatedIps.IsNull() && !config.EnableDedicatedIps.IsUnknown() {
		paramsAs2PartnerUpdate["enable_dedicated_ips"] = config.EnableDedicatedIps.ValueBool()
	}
	if !config.HttpAuthUsername.IsNull() && !config.HttpAuthUsername.IsUnknown() {
		paramsAs2PartnerUpdate["http_auth_username"] = config.HttpAuthUsername.ValueString()
	}
	if !config.HttpAuthPassword.IsNull() && !config.HttpAuthPassword.IsUnknown() {
		paramsAs2PartnerUpdate["http_auth_password"] = config.HttpAuthPassword.ValueString()
	}
	if !config.MdnValidationLevel.IsNull() && !config.MdnValidationLevel.IsUnknown() {
		paramsAs2PartnerUpdate["mdn_validation_level"] = config.MdnValidationLevel.ValueString()
	}
	if !config.SignatureValidationLevel.IsNull() && !config.SignatureValidationLevel.IsUnknown() {
		paramsAs2PartnerUpdate["signature_validation_level"] = config.SignatureValidationLevel.ValueString()
	}
	if !config.ServerCertificate.IsNull() && !config.ServerCertificate.IsUnknown() {
		paramsAs2PartnerUpdate["server_certificate"] = config.ServerCertificate.ValueString()
	}
	if !config.DefaultMimeType.IsNull() && !config.DefaultMimeType.IsUnknown() {
		paramsAs2PartnerUpdate["default_mime_type"] = config.DefaultMimeType.ValueString()
	}
	if !config.AdditionalHttpHeaders.IsNull() && !config.AdditionalHttpHeaders.IsUnknown() {
		updateAdditionalHttpHeaders, diags := lib.JSONValueToAPI(ctx, path.Root("additional_http_headers"), config.AdditionalHttpHeaders)
		resp.Diagnostics.Append(diags...)
		paramsAs2PartnerUpdate["additional_http_headers"] = updateAdditionalHttpHeaders
	}
	if !config.Name.IsNull() && !config.Name.IsUnknown() {
		paramsAs2PartnerUpdate["name"] = config.Name.ValueString()
	}
	if !config.Uri.IsNull() && !config.Uri.IsUnknown() {
		paramsAs2PartnerUpdate["uri"] = config.Uri.ValueString()
	}
	if !config.PublicCertificate.IsNull() && !config.PublicCertificate.IsUnknown() {
		paramsAs2PartnerUpdate["public_certificate"] = config.PublicCertificate.ValueString()
	}
	if !config.Pkcs12.IsNull() && !config.Pkcs12.IsUnknown() {
		paramsAs2PartnerUpdate["pkcs12"] = config.Pkcs12.ValueString()
	}
	if !config.Pkcs12Password.IsNull() && !config.Pkcs12Password.IsUnknown() {
		paramsAs2PartnerUpdate["pkcs12_password"] = config.Pkcs12Password.ValueString()
	}

	if resp.Diagnostics.HasError() {
		return
	}

	as2Partner, err := r.client.UpdateWithMap(paramsAs2PartnerUpdate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Files As2Partner",
			"Could not update as2_partner, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, as2Partner, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *as2PartnerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state as2PartnerResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAs2PartnerDelete := files_sdk.As2PartnerDeleteParams{}
	paramsAs2PartnerDelete.Id = state.Id.ValueInt64()

	err := r.client.Delete(paramsAs2PartnerDelete, files_sdk.WithContext(ctx))
	if err != nil && !files_sdk.IsNotExist(err) {
		resp.Diagnostics.AddError(
			"Error Deleting Files As2Partner",
			"Could not delete as2_partner id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
	}
}

func (r *as2PartnerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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

func (r *as2PartnerResource) populateResourceModel(ctx context.Context, as2Partner files_sdk.As2Partner, state *as2PartnerResourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(as2Partner.Id)
	state.WorkspaceId = types.Int64Value(as2Partner.WorkspaceId)
	state.As2StationId = types.Int64Value(as2Partner.As2StationId)
	state.Name = types.StringValue(as2Partner.Name)
	state.Uri = types.StringValue(as2Partner.Uri)
	state.ServerCertificate = types.StringValue(as2Partner.ServerCertificate)
	state.HttpAuthUsername = types.StringValue(as2Partner.HttpAuthUsername)
	state.AdditionalHttpHeaders, propDiags = lib.APIToDynamicJSON(ctx, path.Root("additional_http_headers"), as2Partner.AdditionalHttpHeaders, state.AdditionalHttpHeaders, []string{""}, []string{}, "")
	diags.Append(propDiags...)
	state.DefaultMimeType = types.StringValue(as2Partner.DefaultMimeType)
	state.MdnValidationLevel = types.StringValue(as2Partner.MdnValidationLevel)
	state.SignatureValidationLevel = types.StringValue(as2Partner.SignatureValidationLevel)
	state.EnableDedicatedIps = types.BoolPointerValue(as2Partner.EnableDedicatedIps)
	state.HexPublicCertificateSerial = types.StringValue(as2Partner.HexPublicCertificateSerial)
	state.PublicCertificate = types.StringValue(as2Partner.PublicCertificate)
	state.PublicCertificateMd5 = types.StringValue(as2Partner.PublicCertificateMd5)
	state.PublicCertificateSubject = types.StringValue(as2Partner.PublicCertificateSubject)
	state.PublicCertificateIssuer = types.StringValue(as2Partner.PublicCertificateIssuer)
	state.PublicCertificateSerial = types.StringValue(as2Partner.PublicCertificateSerial)
	state.PublicCertificateNotBefore = types.StringValue(as2Partner.PublicCertificateNotBefore)
	state.PublicCertificateNotAfter = types.StringValue(as2Partner.PublicCertificateNotAfter)

	return
}
