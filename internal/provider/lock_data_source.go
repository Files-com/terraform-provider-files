package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	lock "github.com/Files-com/files-sdk-go/v3/lock"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &lockDataSource{}
	_ datasource.DataSourceWithConfigure = &lockDataSource{}
)

func NewLockDataSource() datasource.DataSource {
	return &lockDataSource{}
}

type lockDataSource struct {
	client *lock.Client
}

type lockDataSourceModel struct {
	Path                 types.String `tfsdk:"path"`
	Timeout              types.Int64  `tfsdk:"timeout"`
	Depth                types.String `tfsdk:"depth"`
	Recursive            types.Bool   `tfsdk:"recursive"`
	Owner                types.String `tfsdk:"owner"`
	Scope                types.String `tfsdk:"scope"`
	Exclusive            types.Bool   `tfsdk:"exclusive"`
	Token                types.String `tfsdk:"token"`
	Type                 types.String `tfsdk:"type"`
	AllowAccessByAnyUser types.Bool   `tfsdk:"allow_access_by_any_user"`
	UserId               types.Int64  `tfsdk:"user_id"`
	Username             types.String `tfsdk:"username"`
}

func (r *lockDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &lock.Client{Config: sdk_config}
}

func (r *lockDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_lock"
}

func (r *lockDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Lock can be used by your custom-developed applications to implement file locking and concurrency features. These locks are advisory, meaning that while a lock can be created, it does not prevent other API requests from being processed concurrently.  You are responsible for checking locks prior to accessing a file.\n\nThe lock feature is designed to emulate the locking functionality provided by WebDAV. For a deeper understanding of how the lock mechanism works, refer to the WebDAV specification, which outlines how these endpoints function.\n\nFiles.com's WebDAV offering and desktop app leverage this locking API to manage concurrent file operations, ensuring consistency when multiple users or systems interact with the same files.  It is not used within the Files.com web interface.\n\nListing locks requires Write permission at the requested path. The caller's own locks are returned in full. With include_children, another user's lock below the requested path is returned only when the caller has List permission on the locked path itself, so a Permission Fence or a non-recursive permission on the parent folder keeps locks on its subfolders private. Without List permission on the requested path, other users' locks on that path and its parent folders are returned with a blank token and no owner, user_id, or username, and their locks below it are omitted. Lock-conflict errors include the conflicting lock's token only when the caller has List permission on the requested path and, for a lock below it, on the locked path.\n\nThe optional owner parameter is a descriptive label, not the lock creator or a grant of permission. It can be set when creating a lock; refreshing a lock or replacing its token preserves it.\n\nTo refresh only an existing lock or replace its token, send expected_token, token, and timeout to the create endpoint. Set token to expected_token to refresh, or to a different value to replace. The expected token must identify an existing, unexpired lock on that path, and the caller must have permission to modify it. The token check and update happen together; invalid replacement values leave the stored lock unchanged.\n\nA missing, expired, or mismatched expected token returns processing-failure/resource-locked with data.lock_token containing an active token on that path, or an empty string when none exists or the caller lacks List permission. Omitting expected_token retains the existing acquire-or-refresh behavior. Shared locks retain their existing semantics.",
		Attributes: map[string]schema.Attribute{
			"path": schema.StringAttribute{
				Description: "Path. This must be slash-delimited, but it must neither start nor end with a slash. Maximum of 5000 characters.",
				Required:    true,
			},
			"timeout": schema.Int64Attribute{
				Description: "Lock timeout in seconds",
				Computed:    true,
			},
			"depth": schema.StringAttribute{
				Computed: true,
			},
			"recursive": schema.BoolAttribute{
				Description: "Does lock apply to subfolders?",
				Computed:    true,
			},
			"owner": schema.StringAttribute{
				Description: "Arbitrary descriptive label for the lock. Does not change the lock creator or permissions.",
				Computed:    true,
			},
			"scope": schema.StringAttribute{
				Computed: true,
			},
			"exclusive": schema.BoolAttribute{
				Description: "Is lock exclusive?",
				Computed:    true,
			},
			"token": schema.StringAttribute{
				Description: "Lock token.  Use to release lock.",
				Computed:    true,
			},
			"type": schema.StringAttribute{
				Computed: true,
			},
			"allow_access_by_any_user": schema.BoolAttribute{
				Description: "Can lock be modified by users other than its creator?",
				Computed:    true,
			},
			"user_id": schema.Int64Attribute{
				Description: "Lock creator user ID",
				Computed:    true,
			},
			"username": schema.StringAttribute{
				Description: "Lock creator username",
				Computed:    true,
			},
		},
	}
}

func (r *lockDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data lockDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsLockListFor := files_sdk.LockListForParams{}
	paramsLockListFor.Path = data.Path.ValueString()

	lockIt, err := r.client.ListFor(paramsLockListFor, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files Lock",
			"Could not read lock path "+fmt.Sprint(data.Path.ValueString())+": "+err.Error(),
		)
		return
	}

	var lock *files_sdk.Lock
	for lockIt.Next() {
		entry := lockIt.Lock()
		if entry.Path == data.Path.ValueString() {
			lock = &entry
			break
		}
	}

	if err = lockIt.Err(); err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files Lock",
			"Could not read lock path "+fmt.Sprint(data.Path.ValueString())+": "+err.Error(),
		)
	}

	if lock == nil {
		resp.Diagnostics.AddError(
			"Error Reading Files Lock",
			"Could not find lock path "+fmt.Sprint(data.Path.ValueString())+"",
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, *lock, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *lockDataSource) populateDataSourceModel(ctx context.Context, lock files_sdk.Lock, state *lockDataSourceModel) (diags diag.Diagnostics) {
	state.Path = types.StringValue(lock.Path)
	state.Timeout = types.Int64Value(lock.Timeout)
	state.Depth = types.StringValue(lock.Depth)
	state.Recursive = types.BoolPointerValue(lock.Recursive)
	state.Owner = types.StringValue(lock.Owner)
	state.Scope = types.StringValue(lock.Scope)
	state.Exclusive = types.BoolPointerValue(lock.Exclusive)
	state.Token = types.StringValue(lock.Token)
	state.Type = types.StringValue(lock.Type)
	state.AllowAccessByAnyUser = types.BoolPointerValue(lock.AllowAccessByAnyUser)
	state.UserId = types.Int64Value(lock.UserId)
	state.Username = types.StringValue(lock.Username)

	return
}
