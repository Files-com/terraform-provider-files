package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	group "github.com/Files-com/files-sdk-go/v3/group"

	"github.com/hashicorp/terraform-plugin-framework-validators/datasourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource                     = &groupDataSource{}
	_ datasource.DataSourceWithConfigure        = &groupDataSource{}
	_ datasource.DataSourceWithConfigValidators = &groupDataSource{}
)

func NewGroupDataSource() datasource.DataSource {
	return &groupDataSource{}
}

type groupDataSource struct {
	client *group.Client
}

type groupDataSourceModel struct {
	Id                             types.Int64  `tfsdk:"id"`
	Name                           types.String `tfsdk:"name"`
	AllowedIps                     types.String `tfsdk:"allowed_ips"`
	AdminIds                       types.String `tfsdk:"admin_ids"`
	Notes                          types.String `tfsdk:"notes"`
	UserIds                        types.String `tfsdk:"user_ids"`
	Usernames                      types.String `tfsdk:"usernames"`
	AiAssistantPersonalityId       types.Int64  `tfsdk:"ai_assistant_personality_id"`
	FtpPermission                  types.Bool   `tfsdk:"ftp_permission"`
	SftpPermission                 types.Bool   `tfsdk:"sftp_permission"`
	DavPermission                  types.Bool   `tfsdk:"dav_permission"`
	RestapiPermission              types.Bool   `tfsdk:"restapi_permission"`
	S3CompatibleEndpointPermission types.Bool   `tfsdk:"s3_compatible_endpoint_permission"`
	DesktopConfigurationProfileId  types.Int64  `tfsdk:"desktop_configuration_profile_id"`
	IntegrationCentricProfileId    types.Int64  `tfsdk:"integration_centric_profile_id"`
	PreferredWorkspaceId           types.Int64  `tfsdk:"preferred_workspace_id"`
	SiteId                         types.Int64  `tfsdk:"site_id"`
	WorkspaceId                    types.Int64  `tfsdk:"workspace_id"`
}

func (r *groupDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &group.Client{Config: sdk_config}
}

func (r *groupDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_group"
}

func (r *groupDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Group is a powerful tool for permissions and user management on Files.com.  Users can belong to multiple groups.\n\nAll permissions can be managed via Groups, and Groups can also be synced to your identity platform via LDAP or SCIM.\n\nFiles.com's Group Admin feature allows you to define Group Admins, who then have access to add and remove users within their groups.\n\nGroup Admins are always members of the groups they administer. They receive the group's folder permissions, protocol access, and any Workspace or Child Site administration assigned to the group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "Group ID. Provide `id` or `name`.",
				Computed:    true,
				Optional:    true,
			},
			"name": schema.StringAttribute{
				Description: "Group name. Provide `id` or `name`.",
				Computed:    true,
				Optional:    true,
			},
			"allowed_ips": schema.StringAttribute{
				Description: "A list of allowed IPs if applicable.  Newline delimited",
				Computed:    true,
			},
			"admin_ids": schema.StringAttribute{
				Description: "Comma-delimited list of Group Admin user IDs. These users are also group members and are included in `user_ids`.",
				Computed:    true,
			},
			"notes": schema.StringAttribute{
				Description: "Notes about this group",
				Computed:    true,
			},
			"user_ids": schema.StringAttribute{
				Description: "Comma-delimited list of user IDs who belong to this group, including all Group Admins.",
				Computed:    true,
			},
			"usernames": schema.StringAttribute{
				Description: "Comma-delimited list of usernames who belong to this group (separated by commas)",
				Computed:    true,
			},
			"ai_assistant_personality_id": schema.Int64Attribute{
				Description: "AI Assistant Personality ID assigned to this Group, if any. Users in the Group inherit it unless a direct per-user or Partner assignment overrides it.",
				Computed:    true,
			},
			"ftp_permission": schema.BoolAttribute{
				Description: "If true, users in this group can use FTP to login.  This will override a false value of `ftp_permission` on the user level.",
				Computed:    true,
			},
			"sftp_permission": schema.BoolAttribute{
				Description: "If true, users in this group can use SFTP to login.  This will override a false value of `sftp_permission` on the user level.",
				Computed:    true,
			},
			"dav_permission": schema.BoolAttribute{
				Description: "If true, users in this group can use WebDAV to login.  This will override a false value of `dav_permission` on the user level.",
				Computed:    true,
			},
			"restapi_permission": schema.BoolAttribute{
				Description: "If true, users in this group can use the REST API to login.  This will override a false value of `restapi_permission` on the user level.",
				Computed:    true,
			},
			"s3_compatible_endpoint_permission": schema.BoolAttribute{
				Description: "If true, users in this group can access the S3-compatible endpoint. This will override a false value of `s3_compatible_endpoint_permission` on the user level. Defaults to false.",
				Computed:    true,
			},
			"desktop_configuration_profile_id": schema.Int64Attribute{
				Description: "Desktop Configuration Profile ID assigned to this Group, if any. Users in the Group inherit it unless a direct per-user assignment overrides it.",
				Computed:    true,
			},
			"integration_centric_profile_id": schema.Int64Attribute{
				Description: "Integration Centric Profile ID assigned to this Group, if any. Users in the Group inherit it unless a direct per-user assignment overrides it.",
				Computed:    true,
			},
			"preferred_workspace_id": schema.Int64Attribute{
				Description: "Custom Workspace a new Group member will use as their Preferred Workspace if they have no saved preference. The Group must have a Permission in that Workspace.",
				Computed:    true,
			},
			"site_id": schema.Int64Attribute{
				Description: "Site ID",
				Computed:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace ID",
				Computed:    true,
			},
		},
	}
}

func (r *groupDataSource) ConfigValidators(_ context.Context) []datasource.ConfigValidator {
	return []datasource.ConfigValidator{
		datasourcevalidator.ExactlyOneOf(
			path.MatchRoot("id"),
			path.MatchRoot("name"),
		),
	}
}

func (r *groupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data groupDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Id.IsNull() {
		groupIt, err := r.client.List(files_sdk.GroupListParams{
			Filter: map[string]interface{}{"name": data.Name.ValueString()},
		}, files_sdk.WithContext(ctx))
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Reading Files Group",
				"Could not read group name "+data.Name.ValueString()+": "+err.Error(),
			)
			return
		}

		if !groupIt.Next() {
			if err = groupIt.Err(); err != nil {
				resp.Diagnostics.AddError(
					"Error Reading Files Group",
					"Could not read group name "+data.Name.ValueString()+": "+err.Error(),
				)
			} else {
				resp.Diagnostics.AddError(
					"Error Reading Files Group",
					"Could not find group name "+data.Name.ValueString(),
				)
			}
			return
		}

		data.Id = types.Int64Value(groupIt.Group().Id)
	}

	paramsGroupFind := files_sdk.GroupFindParams{}
	paramsGroupFind.Id = data.Id.ValueInt64()

	group, err := r.client.Find(paramsGroupFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files Group",
			"Could not read group id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, group, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *groupDataSource) populateDataSourceModel(ctx context.Context, group files_sdk.Group, state *groupDataSourceModel) (diags diag.Diagnostics) {
	state.Id = types.Int64Value(group.Id)
	state.Name = types.StringValue(group.Name)
	state.AllowedIps = types.StringValue(group.AllowedIps)
	state.AdminIds = types.StringValue(group.AdminIds)
	state.Notes = types.StringValue(group.Notes)
	state.UserIds = types.StringValue(group.UserIds)
	state.Usernames = types.StringValue(group.Usernames)
	state.AiAssistantPersonalityId = types.Int64Value(group.AiAssistantPersonalityId)
	state.FtpPermission = types.BoolPointerValue(group.FtpPermission)
	state.SftpPermission = types.BoolPointerValue(group.SftpPermission)
	state.DavPermission = types.BoolPointerValue(group.DavPermission)
	state.RestapiPermission = types.BoolPointerValue(group.RestapiPermission)
	state.S3CompatibleEndpointPermission = types.BoolPointerValue(group.S3CompatibleEndpointPermission)
	state.DesktopConfigurationProfileId = types.Int64Value(group.DesktopConfigurationProfileId)
	state.IntegrationCentricProfileId = types.Int64Value(group.IntegrationCentricProfileId)
	state.PreferredWorkspaceId = types.Int64Value(group.PreferredWorkspaceId)
	state.SiteId = types.Int64Value(group.SiteId)
	state.WorkspaceId = types.Int64Value(group.WorkspaceId)

	return
}
