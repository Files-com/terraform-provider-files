package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	sso_strategy "github.com/Files-com/files-sdk-go/v3/ssostrategy"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &ssoStrategyDataSource{}
	_ datasource.DataSourceWithConfigure = &ssoStrategyDataSource{}
)

func NewSsoStrategyDataSource() datasource.DataSource {
	return &ssoStrategyDataSource{}
}

type ssoStrategyDataSource struct {
	client *sso_strategy.Client
}

type ssoStrategyDataSourceModel struct {
	Id                               types.Int64  `tfsdk:"id"`
	Protocol                         types.String `tfsdk:"protocol"`
	Provider_                        types.String `tfsdk:"provider_"`
	Label                            types.String `tfsdk:"label"`
	LogoUrl                          types.String `tfsdk:"logo_url"`
	Enabled                          types.Bool   `tfsdk:"enabled"`
	UserCount                        types.Int64  `tfsdk:"user_count"`
	SamlProviderCertFingerprint      types.String `tfsdk:"saml_provider_cert_fingerprint"`
	SamlProviderIssuerUrl            types.String `tfsdk:"saml_provider_issuer_url"`
	SamlProviderMetadataContent      types.String `tfsdk:"saml_provider_metadata_content"`
	SamlProviderMetadataUrl          types.String `tfsdk:"saml_provider_metadata_url"`
	SamlProviderSloTargetUrl         types.String `tfsdk:"saml_provider_slo_target_url"`
	SamlProviderSsoTargetUrl         types.String `tfsdk:"saml_provider_sso_target_url"`
	ScimAuthenticationMethod         types.String `tfsdk:"scim_authentication_method"`
	ScimUsername                     types.String `tfsdk:"scim_username"`
	ScimOauthAccessToken             types.String `tfsdk:"scim_oauth_access_token"`
	ScimOauthAccessTokenExpiresAt    types.String `tfsdk:"scim_oauth_access_token_expires_at"`
	Subdomain                        types.String `tfsdk:"subdomain"`
	ProvisionUsers                   types.Bool   `tfsdk:"provision_users"`
	ProvisionGroups                  types.Bool   `tfsdk:"provision_groups"`
	DeprovisionUsers                 types.Bool   `tfsdk:"deprovision_users"`
	DeprovisionGroups                types.Bool   `tfsdk:"deprovision_groups"`
	DeprovisionBehavior              types.String `tfsdk:"deprovision_behavior"`
	ProvisionGroupDefault            types.String `tfsdk:"provision_group_default"`
	ProvisionGroupExclusion          types.String `tfsdk:"provision_group_exclusion"`
	ProvisionGroupInclusion          types.String `tfsdk:"provision_group_inclusion"`
	ProvisionGroupRequired           types.String `tfsdk:"provision_group_required"`
	ProvisionEmailSignupGroups       types.String `tfsdk:"provision_email_signup_groups"`
	ProvisionReadonlySiteAdminGroups types.String `tfsdk:"provision_readonly_site_admin_groups"`
	ProvisionSiteAdminGroups         types.String `tfsdk:"provision_site_admin_groups"`
	ProvisionGroupAdminGroups        types.String `tfsdk:"provision_group_admin_groups"`
	ProvisionAttachmentsPermission   types.Bool   `tfsdk:"provision_attachments_permission"`
	ProvisionDavPermission           types.Bool   `tfsdk:"provision_dav_permission"`
	ProvisionFtpPermission           types.Bool   `tfsdk:"provision_ftp_permission"`
	ProvisionSftpPermission          types.Bool   `tfsdk:"provision_sftp_permission"`
	ProvisionTimeZone                types.String `tfsdk:"provision_time_zone"`
	ProvisionCompany                 types.String `tfsdk:"provision_company"`
	ProvisionRequire2fa              types.String `tfsdk:"provision_require_2fa"`
	ProvisionFilesystemLayout        types.String `tfsdk:"provision_filesystem_layout"`
	ProviderIdentifier               types.String `tfsdk:"provider_identifier"`
	LdapBaseDn                       types.String `tfsdk:"ldap_base_dn"`
	LdapDomain                       types.String `tfsdk:"ldap_domain"`
	DisplayOnLoginPage               types.Bool   `tfsdk:"display_on_login_page"`
	PublicSsoDomain                  types.String `tfsdk:"public_sso_domain"`
	LdapHost                         types.String `tfsdk:"ldap_host"`
	LdapHost2                        types.String `tfsdk:"ldap_host_2"`
	LdapHost3                        types.String `tfsdk:"ldap_host_3"`
	LdapPort                         types.Int64  `tfsdk:"ldap_port"`
	LdapProvisioningEnabled          types.Bool   `tfsdk:"ldap_provisioning_enabled"`
	LdapSecure                       types.Bool   `tfsdk:"ldap_secure"`
	LdapServerCertificate            types.String `tfsdk:"ldap_server_certificate"`
	LdapType                         types.String `tfsdk:"ldap_type"`
	LdapUsername                     types.String `tfsdk:"ldap_username"`
	LdapUsernameField                types.String `tfsdk:"ldap_username_field"`
}

func (r *ssoStrategyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &sso_strategy.Client{Config: sdk_config}
}

func (r *ssoStrategyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sso_strategy"
}

func (r *ssoStrategyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An SSOStrategy is a way for users to sign in via another identity provider, such as Okta or Auth0.\n\nIt is rare that you will need to use API endpoints for managing these, and we recommend instead managing these via the web interface.\nNevertheless, we share the API documentation here.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "ID",
				Required:    true,
			},
			"protocol": schema.StringAttribute{
				Description: "SSO Protocol",
				Computed:    true,
			},
			"provider_": schema.StringAttribute{
				Description: "Provider name",
				Computed:    true,
			},
			"label": schema.StringAttribute{
				Description: "Custom label for the SSO provider on the login page.",
				Computed:    true,
			},
			"logo_url": schema.StringAttribute{
				Description: "URL holding a custom logo for the SSO provider on the login page.",
				Computed:    true,
			},
			"enabled": schema.BoolAttribute{
				Description: "Is strategy enabled?  This may become automatically set to `false` after a high number and duration of failures.",
				Computed:    true,
			},
			"user_count": schema.Int64Attribute{
				Description: "Count of users with this SSO Strategy",
				Computed:    true,
			},
			"saml_provider_cert_fingerprint": schema.StringAttribute{
				Description: "Identity provider sha256 cert fingerprint if saml_provider_metadata_url is not available.",
				Computed:    true,
			},
			"saml_provider_issuer_url": schema.StringAttribute{
				Description: "Identity provider issuer url",
				Computed:    true,
			},
			"saml_provider_metadata_content": schema.StringAttribute{
				Description: "Custom identity provider metadata",
				Computed:    true,
			},
			"saml_provider_metadata_url": schema.StringAttribute{
				Description: "Metadata URL for the SAML identity provider",
				Computed:    true,
			},
			"saml_provider_slo_target_url": schema.StringAttribute{
				Description: "Identity provider SLO endpoint",
				Computed:    true,
			},
			"saml_provider_sso_target_url": schema.StringAttribute{
				Description: "Identity provider SSO endpoint if saml_provider_metadata_url is not available.",
				Computed:    true,
			},
			"scim_authentication_method": schema.StringAttribute{
				Description: "SCIM authentication type.",
				Computed:    true,
			},
			"scim_username": schema.StringAttribute{
				Description: "SCIM username.",
				Computed:    true,
			},
			"scim_oauth_access_token": schema.StringAttribute{
				Description: "SCIM OAuth Access Token. Only returned when the token is first issued or reset.",
				Computed:    true,
			},
			"scim_oauth_access_token_expires_at": schema.StringAttribute{
				Description: "SCIM OAuth Access Token Expiration Time.",
				Computed:    true,
			},
			"subdomain": schema.StringAttribute{
				Description: "Subdomain or domain name for your auth provider.   Example: `https://[subdomain].okta.com/`",
				Computed:    true,
			},
			"provision_users": schema.BoolAttribute{
				Description: "Auto-provision users?",
				Computed:    true,
			},
			"provision_groups": schema.BoolAttribute{
				Description: "Auto-provision group membership based on group memberships on the SSO side?",
				Computed:    true,
			},
			"deprovision_users": schema.BoolAttribute{
				Description: "Auto-deprovision users?",
				Computed:    true,
			},
			"deprovision_groups": schema.BoolAttribute{
				Description: "Auto-deprovision group membership based on group memberships on the SSO side?",
				Computed:    true,
			},
			"deprovision_behavior": schema.StringAttribute{
				Description: "Method used for deprovisioning users.",
				Computed:    true,
			},
			"provision_group_default": schema.StringAttribute{
				Description: "Comma-separated list of group names for groups to automatically add all auto-provisioned users to.",
				Computed:    true,
			},
			"provision_group_exclusion": schema.StringAttribute{
				Description: "Comma-separated list of group names for groups (with optional wildcards) that will be excluded from auto-provisioning.",
				Computed:    true,
			},
			"provision_group_inclusion": schema.StringAttribute{
				Description: "Comma-separated list of group names for groups (with optional wildcards) that will be auto-provisioned.",
				Computed:    true,
			},
			"provision_group_required": schema.StringAttribute{
				Description: "Comma or newline separated list of group names (with optional wildcards) to require membership for user provisioning.",
				Computed:    true,
			},
			"provision_email_signup_groups": schema.StringAttribute{
				Description: "Comma-separated list of group names whose members sign in with email_signup authentication instead of SSO. Applies when a directory sync adds a user to a listed group, or first includes a member who was added another way; adding a member any other way does not itself change how they sign in. A user who is no longer in any listed group returns to SSO.",
				Computed:    true,
			},
			"provision_readonly_site_admin_groups": schema.StringAttribute{
				Description: "Comma-separated list of group names used to grant or remove Read-Only Site Admin access for users on this SSO provider. A directory sync that adds a user to a listed group, or first includes a member who was added another way, grants this access. When this list is nonempty, a directory sync that changes a user's groups and leaves them in no listed group removes it, including access granted manually. Directory syncs include SCIM requests from any provider on the site, LDAP syncs, and sign-ins that set the user's groups from the identity provider. Membership changes made any other way, including through the web app, API, SDKs, or CLI, do not affect administrator access.",
				Computed:    true,
			},
			"provision_site_admin_groups": schema.StringAttribute{
				Description: "Comma-separated list of group names used to grant or remove Site Admin access for users on this SSO provider. A directory sync that adds a user to a listed group, or first includes a member who was added another way, grants this access. When this list is nonempty, a directory sync that changes a user's groups and leaves them in no listed group removes it, including access granted manually. Directory syncs include SCIM requests from any provider on the site, LDAP syncs, and sign-ins that set the user's groups from the identity provider. Membership changes made any other way, including through the web app, API, SDKs, or CLI, do not affect administrator access.",
				Computed:    true,
			},
			"provision_group_admin_groups": schema.StringAttribute{
				Description: "Comma-separated list of group names whose members become Group Admins of that group when a directory sync adds them, or first includes them after they were added another way.",
				Computed:    true,
			},
			"provision_attachments_permission": schema.BoolAttribute{
				Computed: true,
			},
			"provision_dav_permission": schema.BoolAttribute{
				Description: "Auto-provisioned users get WebDAV permission?",
				Computed:    true,
			},
			"provision_ftp_permission": schema.BoolAttribute{
				Description: "Auto-provisioned users get FTP permission?",
				Computed:    true,
			},
			"provision_sftp_permission": schema.BoolAttribute{
				Description: "Auto-provisioned users get SFTP permission?",
				Computed:    true,
			},
			"provision_time_zone": schema.StringAttribute{
				Description: "Default time zone for auto provisioned users.",
				Computed:    true,
			},
			"provision_company": schema.StringAttribute{
				Description: "Default company for auto provisioned users.",
				Computed:    true,
			},
			"provision_require_2fa": schema.StringAttribute{
				Description: "2FA required setting for auto provisioned users. `use_system_setting` uses the site-wide setting, including SSO exemptions. `always_require` and `never_require` override the site-wide setting when user-level overrides are allowed.",
				Computed:    true,
			},
			"provision_filesystem_layout": schema.StringAttribute{
				Description: "File System layout to use for auto provisioned users.",
				Computed:    true,
			},
			"provider_identifier": schema.StringAttribute{
				Description: "URL-friendly, unique identifier for Azure SAML configuration",
				Computed:    true,
			},
			"ldap_base_dn": schema.StringAttribute{
				Description: "Base DN for looking up users in LDAP server",
				Computed:    true,
			},
			"ldap_domain": schema.StringAttribute{
				Description: "Domain name that will be appended to LDAP usernames",
				Computed:    true,
			},
			"display_on_login_page": schema.BoolAttribute{
				Description: "Should this strategy be displayed on the login page?",
				Computed:    true,
			},
			"public_sso_domain": schema.StringAttribute{
				Description: "Username domain that can publicly discover this SSO provider on this site. Set to null to turn off discovery.",
				Computed:    true,
			},
			"ldap_host": schema.StringAttribute{
				Description: "LDAP host. Changing this to a new host clears the saved LDAP password unless ldap_password is provided with the change.",
				Computed:    true,
			},
			"ldap_host_2": schema.StringAttribute{
				Description: "LDAP backup host. Changing this to a new host clears the saved LDAP password unless ldap_password is provided with the change.",
				Computed:    true,
			},
			"ldap_host_3": schema.StringAttribute{
				Description: "LDAP backup host. Changing this to a new host clears the saved LDAP password unless ldap_password is provided with the change.",
				Computed:    true,
			},
			"ldap_port": schema.Int64Attribute{
				Description: "LDAP port. Changing this clears the saved LDAP password unless ldap_password is provided with the change.",
				Computed:    true,
			},
			"ldap_provisioning_enabled": schema.BoolAttribute{
				Description: "Use LDAP server settings for scheduled provisioning while using this SSO provider for authentication?",
				Computed:    true,
			},
			"ldap_secure": schema.BoolAttribute{
				Description: "Use secure LDAP?",
				Computed:    true,
			},
			"ldap_server_certificate": schema.StringAttribute{
				Description: "How to validate the LDAP server certificate. `require_match` validates the certificate chain and hostname; `allow_any` disables certificate validation.",
				Computed:    true,
			},
			"ldap_type": schema.StringAttribute{
				Description: "LDAP server type",
				Computed:    true,
			},
			"ldap_username": schema.StringAttribute{
				Description: "Username for signing in to LDAP server.",
				Computed:    true,
			},
			"ldap_username_field": schema.StringAttribute{
				Description: "LDAP username field",
				Computed:    true,
			},
		},
	}
}

func (r *ssoStrategyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data ssoStrategyDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsSsoStrategyFind := files_sdk.SsoStrategyFindParams{}
	paramsSsoStrategyFind.Id = data.Id.ValueInt64()

	ssoStrategy, err := r.client.Find(paramsSsoStrategyFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files SsoStrategy",
			"Could not read sso_strategy id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, ssoStrategy, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *ssoStrategyDataSource) populateDataSourceModel(ctx context.Context, ssoStrategy files_sdk.SsoStrategy, state *ssoStrategyDataSourceModel) (diags diag.Diagnostics) {
	state.Protocol = types.StringValue(ssoStrategy.Protocol)
	state.Provider_ = types.StringValue(ssoStrategy.Provider)
	state.Label = types.StringValue(ssoStrategy.Label)
	state.LogoUrl = types.StringValue(ssoStrategy.LogoUrl)
	state.Id = types.Int64Value(ssoStrategy.Id)
	state.Enabled = types.BoolPointerValue(ssoStrategy.Enabled)
	state.UserCount = types.Int64Value(ssoStrategy.UserCount)
	state.SamlProviderCertFingerprint = types.StringValue(ssoStrategy.SamlProviderCertFingerprint)
	state.SamlProviderIssuerUrl = types.StringValue(ssoStrategy.SamlProviderIssuerUrl)
	state.SamlProviderMetadataContent = types.StringValue(ssoStrategy.SamlProviderMetadataContent)
	state.SamlProviderMetadataUrl = types.StringValue(ssoStrategy.SamlProviderMetadataUrl)
	state.SamlProviderSloTargetUrl = types.StringValue(ssoStrategy.SamlProviderSloTargetUrl)
	state.SamlProviderSsoTargetUrl = types.StringValue(ssoStrategy.SamlProviderSsoTargetUrl)
	state.ScimAuthenticationMethod = types.StringValue(ssoStrategy.ScimAuthenticationMethod)
	state.ScimUsername = types.StringValue(ssoStrategy.ScimUsername)
	state.ScimOauthAccessToken = types.StringValue(ssoStrategy.ScimOauthAccessToken)
	state.ScimOauthAccessTokenExpiresAt = types.StringValue(ssoStrategy.ScimOauthAccessTokenExpiresAt)
	state.Subdomain = types.StringValue(ssoStrategy.Subdomain)
	state.ProvisionUsers = types.BoolPointerValue(ssoStrategy.ProvisionUsers)
	state.ProvisionGroups = types.BoolPointerValue(ssoStrategy.ProvisionGroups)
	state.DeprovisionUsers = types.BoolPointerValue(ssoStrategy.DeprovisionUsers)
	state.DeprovisionGroups = types.BoolPointerValue(ssoStrategy.DeprovisionGroups)
	state.DeprovisionBehavior = types.StringValue(ssoStrategy.DeprovisionBehavior)
	state.ProvisionGroupDefault = types.StringValue(ssoStrategy.ProvisionGroupDefault)
	state.ProvisionGroupExclusion = types.StringValue(ssoStrategy.ProvisionGroupExclusion)
	state.ProvisionGroupInclusion = types.StringValue(ssoStrategy.ProvisionGroupInclusion)
	state.ProvisionGroupRequired = types.StringValue(ssoStrategy.ProvisionGroupRequired)
	state.ProvisionEmailSignupGroups = types.StringValue(ssoStrategy.ProvisionEmailSignupGroups)
	state.ProvisionReadonlySiteAdminGroups = types.StringValue(ssoStrategy.ProvisionReadonlySiteAdminGroups)
	state.ProvisionSiteAdminGroups = types.StringValue(ssoStrategy.ProvisionSiteAdminGroups)
	state.ProvisionGroupAdminGroups = types.StringValue(ssoStrategy.ProvisionGroupAdminGroups)
	state.ProvisionAttachmentsPermission = types.BoolPointerValue(ssoStrategy.ProvisionAttachmentsPermission)
	state.ProvisionDavPermission = types.BoolPointerValue(ssoStrategy.ProvisionDavPermission)
	state.ProvisionFtpPermission = types.BoolPointerValue(ssoStrategy.ProvisionFtpPermission)
	state.ProvisionSftpPermission = types.BoolPointerValue(ssoStrategy.ProvisionSftpPermission)
	state.ProvisionTimeZone = types.StringValue(ssoStrategy.ProvisionTimeZone)
	state.ProvisionCompany = types.StringValue(ssoStrategy.ProvisionCompany)
	state.ProvisionRequire2fa = types.StringValue(ssoStrategy.ProvisionRequire2fa)
	state.ProvisionFilesystemLayout = types.StringValue(ssoStrategy.ProvisionFilesystemLayout)
	state.ProviderIdentifier = types.StringValue(ssoStrategy.ProviderIdentifier)
	state.LdapBaseDn = types.StringValue(ssoStrategy.LdapBaseDn)
	state.LdapDomain = types.StringValue(ssoStrategy.LdapDomain)
	state.DisplayOnLoginPage = types.BoolPointerValue(ssoStrategy.DisplayOnLoginPage)
	state.PublicSsoDomain = types.StringValue(ssoStrategy.PublicSsoDomain)
	state.LdapHost = types.StringValue(ssoStrategy.LdapHost)
	state.LdapHost2 = types.StringValue(ssoStrategy.LdapHost2)
	state.LdapHost3 = types.StringValue(ssoStrategy.LdapHost3)
	state.LdapPort = types.Int64Value(ssoStrategy.LdapPort)
	state.LdapProvisioningEnabled = types.BoolPointerValue(ssoStrategy.LdapProvisioningEnabled)
	state.LdapSecure = types.BoolPointerValue(ssoStrategy.LdapSecure)
	state.LdapServerCertificate = types.StringValue(ssoStrategy.LdapServerCertificate)
	state.LdapType = types.StringValue(ssoStrategy.LdapType)
	state.LdapUsername = types.StringValue(ssoStrategy.LdapUsername)
	state.LdapUsernameField = types.StringValue(ssoStrategy.LdapUsernameField)

	return
}
