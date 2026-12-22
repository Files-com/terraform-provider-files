package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	partner "github.com/Files-com/files-sdk-go/v3/partner"
	"github.com/Files-com/terraform-provider-files/lib"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &partnerDataSource{}
	_ datasource.DataSourceWithConfigure = &partnerDataSource{}
)

func NewPartnerDataSource() datasource.DataSource {
	return &partnerDataSource{}
}

type partnerDataSource struct {
	client *partner.Client
}

type partnerDataSourceModel struct {
	Id                         types.Int64   `tfsdk:"id"`
	AllowBypassing2faPolicies  types.Bool    `tfsdk:"allow_bypassing_2fa_policies"`
	AllowedIps                 types.String  `tfsdk:"allowed_ips"`
	AllowCredentialChanges     types.Bool    `tfsdk:"allow_credential_changes"`
	AllowProvidingGpgKeys      types.Bool    `tfsdk:"allow_providing_gpg_keys"`
	AllowUserCreation          types.Bool    `tfsdk:"allow_user_creation"`
	CcEmailsToResponsibleParty types.Bool    `tfsdk:"cc_emails_to_responsible_party"`
	Connections                types.Dynamic `tfsdk:"connections"`
	AiAssistantPersonalityId   types.Int64   `tfsdk:"ai_assistant_personality_id"`
	WorkspaceId                types.Int64   `tfsdk:"workspace_id"`
	Name                       types.String  `tfsdk:"name"`
	Notes                      types.String  `tfsdk:"notes"`
	PartnerAdminIds            types.List    `tfsdk:"partner_admin_ids"`
	PartnerChannelTemplateId   types.Int64   `tfsdk:"partner_channel_template_id"`
	PartnerChannelTemplateIds  types.List    `tfsdk:"partner_channel_template_ids"`
	PartnershipRole            types.String  `tfsdk:"partnership_role"`
	ResponsibleGroupId         types.Int64   `tfsdk:"responsible_group_id"`
	ResponsibleUserId          types.Int64   `tfsdk:"responsible_user_id"`
	RootFolder                 types.String  `tfsdk:"root_folder"`
	ShowPartnerChannelHomePage types.Bool    `tfsdk:"show_partner_channel_home_page"`
	Tags                       types.String  `tfsdk:"tags"`
	UserIds                    types.List    `tfsdk:"user_ids"`
}

func (r *partnerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &partner.Client{Config: sdk_config}
}

func (r *partnerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_partner"
}

func (r *partnerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Partner is a first-class entity that cleanly represents an external organization, enables delegated administration, and enforces strict boundaries.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "The unique ID of the Partner.",
				Required:    true,
			},
			"allow_bypassing_2fa_policies": schema.BoolAttribute{
				Description: "Allow Partner Admins to change Two-Factor Authentication requirements for Partner Users.",
				Computed:    true,
			},
			"allowed_ips": schema.StringAttribute{
				Description: "A list of allowed IPs for this Partner. Newline delimited. Partner User IP access is allowed when the IP matches the Partner, User, or Site allowed IP lists.",
				Computed:    true,
			},
			"allow_credential_changes": schema.BoolAttribute{
				Description: "Allow Partner Admins to change usernames and email addresses, and change or reset credentials, for users belonging to this Partner.",
				Computed:    true,
			},
			"allow_providing_gpg_keys": schema.BoolAttribute{
				Description: "Allow Partner Admins to provide GPG keys.",
				Computed:    true,
			},
			"allow_user_creation": schema.BoolAttribute{
				Description: "Allow Partner Admins to create users.",
				Computed:    true,
			},
			"cc_emails_to_responsible_party": schema.BoolAttribute{
				Description: "When `true`, the responsible User or Group receives eligible email copies for Partner Users without their own Responsible Party. Welcome emails trigger a separate onboarding notice. Password recovery links, email verification codes, and signed export links go only to the primary email address.",
				Computed:    true,
			},
			"connections": schema.DynamicAttribute{
				Description: "Approved Connected Sites relationships for this Partner, in both directions. Empty when this Partner has no connections. Read-only.",
				Computed:    true,
			},
			"ai_assistant_personality_id": schema.Int64Attribute{
				Description: "AI Assistant Personality ID assigned to this Partner, if any. Users in the Partner inherit it unless a direct per-user assignment overrides it.",
				Computed:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "ID of the Workspace associated with this Partner.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "The name of the Partner.",
				Computed:    true,
			},
			"notes": schema.StringAttribute{
				Description: "Notes about this Partner.",
				Computed:    true,
			},
			"partner_admin_ids": schema.ListAttribute{
				Description: "Array of User IDs that are Partner Admins for this Partner.",
				Computed:    true,
				ElementType: types.Int64Type,
			},
			"partner_channel_template_id": schema.Int64Attribute{
				Description: "First assigned Partner Channel Template ID, for compatibility. Use partner_channel_template_ids for all assignments. Writing this field replaces all assignments with this one Template; null removes all assignments. The list takes precedence when both fields are provided.",
				Computed:    true,
			},
			"partner_channel_template_ids": schema.ListAttribute{
				Description: "IDs of Partner Channel Templates assigned to this Partner, in the same Site and Workspace. Providing this replaces all assignments; an empty array removes all assignments. Each Template maintains its own Channel. Unassigned Channels remain in place as manually managed Channels.",
				Computed:    true,
				ElementType: types.Int64Type,
			},
			"partnership_role": schema.StringAttribute{
				Description: "This site's role for this Partner in Connected Sites relationships. `host` is a Partner this site configured. `guest` is a Partner created by approving another site's connection request; it has no root folder and cannot hold users, permissions, or Partner Channels, or host a connection. `host_and_guest` is a configured Partner that is also the guest side of a connection. Promote a `guest` Partner by setting this to `host_and_guest` together with a `root_folder`.",
				Computed:    true,
			},
			"responsible_group_id": schema.Int64Attribute{
				Description: "ID of the Group responsible for this Partner.",
				Computed:    true,
			},
			"responsible_user_id": schema.Int64Attribute{
				Description: "ID of the User responsible for this Partner.",
				Computed:    true,
			},
			"root_folder": schema.StringAttribute{
				Description: "The root folder path for this Partner.",
				Computed:    true,
			},
			"show_partner_channel_home_page": schema.BoolAttribute{
				Description: "Show Partner users a simplified home page built from this Partner's Channels.",
				Computed:    true,
			},
			"tags": schema.StringAttribute{
				Description: "Comma-separated list of Tags for this Partner. Tags are used for other features, such as UserLifecycleRules, which can target specific tags.  Tags must only contain lowercase letters, numbers, and hyphens.",
				Computed:    true,
			},
			"user_ids": schema.ListAttribute{
				Description: "Array of User IDs that belong to this Partner.",
				Computed:    true,
				ElementType: types.Int64Type,
			},
		},
	}
}

func (r *partnerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data partnerDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsPartnerFind := files_sdk.PartnerFindParams{}
	paramsPartnerFind.Id = data.Id.ValueInt64()

	partner, err := r.client.Find(paramsPartnerFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files Partner",
			"Could not read partner id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, partner, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *partnerDataSource) populateDataSourceModel(ctx context.Context, partner files_sdk.Partner, state *partnerDataSourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.AllowBypassing2faPolicies = types.BoolPointerValue(partner.AllowBypassing2faPolicies)
	state.AllowedIps = types.StringValue(partner.AllowedIps)
	state.AllowCredentialChanges = types.BoolPointerValue(partner.AllowCredentialChanges)
	state.AllowProvidingGpgKeys = types.BoolPointerValue(partner.AllowProvidingGpgKeys)
	state.AllowUserCreation = types.BoolPointerValue(partner.AllowUserCreation)
	state.CcEmailsToResponsibleParty = types.BoolPointerValue(partner.CcEmailsToResponsibleParty)
	state.Connections, propDiags = lib.ToDynamic(ctx, path.Root("connections"), partner.Connections, state.Connections.UnderlyingValue())
	diags.Append(propDiags...)
	state.Id = types.Int64Value(partner.Id)
	state.AiAssistantPersonalityId = types.Int64Value(partner.AiAssistantPersonalityId)
	state.WorkspaceId = types.Int64Value(partner.WorkspaceId)
	state.Name = types.StringValue(partner.Name)
	state.Notes = types.StringValue(partner.Notes)
	state.PartnerAdminIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, partner.PartnerAdminIds)
	diags.Append(propDiags...)
	state.PartnerChannelTemplateId = types.Int64Value(partner.PartnerChannelTemplateId)
	state.PartnerChannelTemplateIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, partner.PartnerChannelTemplateIds)
	diags.Append(propDiags...)
	state.PartnershipRole = types.StringValue(partner.PartnershipRole)
	state.ResponsibleGroupId = types.Int64Value(partner.ResponsibleGroupId)
	state.ResponsibleUserId = types.Int64Value(partner.ResponsibleUserId)
	state.RootFolder = types.StringValue(partner.RootFolder)
	state.ShowPartnerChannelHomePage = types.BoolPointerValue(partner.ShowPartnerChannelHomePage)
	state.Tags = types.StringValue(partner.Tags)
	state.UserIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, partner.UserIds)
	diags.Append(propDiags...)

	return
}
