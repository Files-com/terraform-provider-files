package provider

import (
	"context"
	"fmt"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	remote_server "github.com/Files-com/files-sdk-go/v3/remoteserver"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = &remoteServerDataSource{}
	_ datasource.DataSourceWithConfigure = &remoteServerDataSource{}
)

func NewRemoteServerDataSource() datasource.DataSource {
	return &remoteServerDataSource{}
}

type remoteServerDataSource struct {
	client *remote_server.Client
}

type remoteServerDataSourceModel struct {
	Id                                      types.Int64  `tfsdk:"id"`
	Disabled                                types.Bool   `tfsdk:"disabled"`
	AuthenticationMethod                    types.String `tfsdk:"authentication_method"`
	Hostname                                types.String `tfsdk:"hostname"`
	RemoteHomePath                          types.String `tfsdk:"remote_home_path"`
	UploadStagingPath                       types.String `tfsdk:"upload_staging_path"`
	AllowRelativePaths                      types.Bool   `tfsdk:"allow_relative_paths"`
	Name                                    types.String `tfsdk:"name"`
	Description                             types.String `tfsdk:"description"`
	Port                                    types.Int64  `tfsdk:"port"`
	BufferUploads                           types.String `tfsdk:"buffer_uploads"`
	MaxConnections                          types.Int64  `tfsdk:"max_connections"`
	PinToSiteRegion                         types.Bool   `tfsdk:"pin_to_site_region"`
	PinnedRegion                            types.String `tfsdk:"pinned_region"`
	RemoteServerCredentialId                types.Int64  `tfsdk:"remote_server_credential_id"`
	S3Bucket                                types.String `tfsdk:"s3_bucket"`
	S3Region                                types.String `tfsdk:"s3_region"`
	S3KmsKeyId                              types.String `tfsdk:"s3_kms_key_id"`
	AwsAccessKey                            types.String `tfsdk:"aws_access_key"`
	S3AssumeRoleArn                         types.String `tfsdk:"s3_assume_role_arn"`
	S3AssumeRoleDurationSeconds             types.Int64  `tfsdk:"s3_assume_role_duration_seconds"`
	S3AssumeRoleExternalId                  types.String `tfsdk:"s3_assume_role_external_id"`
	ServerCertificate                       types.String `tfsdk:"server_certificate"`
	ServerHostKey                           types.String `tfsdk:"server_host_key"`
	ServerType                              types.String `tfsdk:"server_type"`
	SiteAdminAccess                         types.Bool   `tfsdk:"site_admin_access"`
	EffectiveSiteAdminAccess                types.Bool   `tfsdk:"effective_site_admin_access"`
	UserId                                  types.Int64  `tfsdk:"user_id"`
	WorkspaceId                             types.Int64  `tfsdk:"workspace_id"`
	Ssl                                     types.String `tfsdk:"ssl"`
	Username                                types.String `tfsdk:"username"`
	GoogleCloudStorageBucket                types.String `tfsdk:"google_cloud_storage_bucket"`
	GoogleCloudStorageAuthenticationMethod  types.String `tfsdk:"google_cloud_storage_authentication_method"`
	GoogleCloudStorageOauthScope            types.String `tfsdk:"google_cloud_storage_oauth_scope"`
	GoogleCloudStorageProjectId             types.String `tfsdk:"google_cloud_storage_project_id"`
	GoogleCloudStorageS3CompatibleAccessKey types.String `tfsdk:"google_cloud_storage_s3_compatible_access_key"`
	BackblazeB2S3Endpoint                   types.String `tfsdk:"backblaze_b2_s3_endpoint"`
	BackblazeB2Bucket                       types.String `tfsdk:"backblaze_b2_bucket"`
	WasabiBucket                            types.String `tfsdk:"wasabi_bucket"`
	WasabiRegion                            types.String `tfsdk:"wasabi_region"`
	WasabiAccessKey                         types.String `tfsdk:"wasabi_access_key"`
	AuthStatus                              types.String `tfsdk:"auth_status"`
	AuthAccountName                         types.String `tfsdk:"auth_account_name"`
	OneDriveAccountType                     types.String `tfsdk:"one_drive_account_type"`
	SharepointTenantId                      types.String `tfsdk:"sharepoint_tenant_id"`
	SharepointClientId                      types.String `tfsdk:"sharepoint_client_id"`
	SharepointAppAuthentication             types.Bool   `tfsdk:"sharepoint_app_authentication"`
	SharepointAppCredentialType             types.String `tfsdk:"sharepoint_app_credential_type"`
	SharepointSiteUrl                       types.String `tfsdk:"sharepoint_site_url"`
	AzureBlobStorageAccount                 types.String `tfsdk:"azure_blob_storage_account"`
	AzureBlobStorageContainer               types.String `tfsdk:"azure_blob_storage_container"`
	AzureBlobStorageHierarchicalNamespace   types.Bool   `tfsdk:"azure_blob_storage_hierarchical_namespace"`
	AzureBlobStorageDnsSuffix               types.String `tfsdk:"azure_blob_storage_dns_suffix"`
	AzureFilesStorageAccount                types.String `tfsdk:"azure_files_storage_account"`
	AzureFilesStorageShareName              types.String `tfsdk:"azure_files_storage_share_name"`
	AzureFilesStorageDnsSuffix              types.String `tfsdk:"azure_files_storage_dns_suffix"`
	S3CompatibleBucket                      types.String `tfsdk:"s3_compatible_bucket"`
	S3CompatibleEndpoint                    types.String `tfsdk:"s3_compatible_endpoint"`
	S3CompatibleRegion                      types.String `tfsdk:"s3_compatible_region"`
	S3CompatibleVirtualHostedStyle          types.Bool   `tfsdk:"s3_compatible_virtual_hosted_style"`
	S3CompatibleAccessKey                   types.String `tfsdk:"s3_compatible_access_key"`
	EnableDedicatedIps                      types.Bool   `tfsdk:"enable_dedicated_ips"`
	CustomDomainId                          types.Int64  `tfsdk:"custom_domain_id"`
	OutboundIpAddresses                     types.List   `tfsdk:"outbound_ip_addresses"`
	FilesAgentPermissionSet                 types.String `tfsdk:"files_agent_permission_set"`
	FilesAgentRoot                          types.String `tfsdk:"files_agent_root"`
	FilesAgentVersion                       types.String `tfsdk:"files_agent_version"`
	FilesAgentUpToDate                      types.Bool   `tfsdk:"files_agent_up_to_date"`
	FilesAgentLatestVersion                 types.String `tfsdk:"files_agent_latest_version"`
	FilesAgentSupportsPushUpdates           types.Bool   `tfsdk:"files_agent_supports_push_updates"`
	DirectTransferAvailable                 types.Bool   `tfsdk:"direct_transfer_available"`
	OutboundAgentId                         types.Int64  `tfsdk:"outbound_agent_id"`
	FilebaseBucket                          types.String `tfsdk:"filebase_bucket"`
	FilebaseAccessKey                       types.String `tfsdk:"filebase_access_key"`
	FilesApiKeyPrefix                       types.String `tfsdk:"files_api_key_prefix"`
	CloudflareBucket                        types.String `tfsdk:"cloudflare_bucket"`
	CloudflareAccessKey                     types.String `tfsdk:"cloudflare_access_key"`
	CloudflareEndpoint                      types.String `tfsdk:"cloudflare_endpoint"`
	DropboxTeams                            types.Bool   `tfsdk:"dropbox_teams"`
	LinodeBucket                            types.String `tfsdk:"linode_bucket"`
	LinodeAccessKey                         types.String `tfsdk:"linode_access_key"`
	LinodeRegion                            types.String `tfsdk:"linode_region"`
	SupportsVersioning                      types.Bool   `tfsdk:"supports_versioning"`
}

func (r *remoteServerDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

	r.client = &remote_server.Client{Config: sdk_config}
}

func (r *remoteServerDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_remote_server"
}

func (r *remoteServerDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A RemoteServer is a specific type of Behavior called `remote_server_sync`.\n\nRemote Servers can be either an FTP server, SFTP server, S3 bucket, Google Cloud Storage, Wasabi, Backblaze B2 Cloud Storage, Rackspace Cloud Files container, WebDAV, Box, Dropbox, OneDrive, SharePoint, Google Drive, Azure Blob Storage, or Files.com direct link.\n\nNot every attribute will apply to every remote server.\n\nFTP Servers require that you specify their `hostname`, `port`, `username`, `password`, and a value for `ssl`.  Optionally, provide `server_certificate`.\n\nSFTP Servers require that you specify their `hostname`, `port`, `username`, `password` or `private_key`, and a value for `ssl`.  Optionally, provide `server_certificate`, `private_key_passphrase`.\n\nS3 Buckets require that you specify their `s3_bucket` name, and `s3_region`.  Optionally provide a `aws_access_key`, and `aws_secret_key`.  If you don't provide credentials, you will need to use AWS to grant us access to your bucket.  If your bucket requires a customer-managed KMS key, provide its ARN in `s3_kms_key_id`.\n\nS3-Compatible Buckets require that you specify `s3_compatible_bucket`, `s3_compatible_endpoint`, `s3_compatible_access_key`, and `s3_compatible_secret_key`. Optionally provide `s3_compatible_virtual_hosted_style` to use virtual-hosted-style URLs instead of path-style URLs.\n\nGoogle Cloud Storage requires that you specify `google_cloud_storage_bucket`, and then one of the following sets of authentication credentials, selected by `google_cloud_storage_authentication_method` (defaults to `json`):\n  - for JSON authentication: `google_cloud_storage_project_id`, and `google_cloud_storage_credentials_json`\n  - for HMAC (S3-Compatible) authentication: `google_cloud_storage_s3_compatible_access_key`, and `google_cloud_storage_s3_compatible_secret_key`\n  - for OAuth authentication: `google_cloud_storage_oauth_scope`, then follow the `auth_setup_link` and login with Google\n\nWasabi requires `wasabi_bucket`, `wasabi_region`, `wasabi_access_key`, and `wasabi_secret_key`.\n\nBackblaze B2 Cloud Storage `backblaze_b2_bucket`, `backblaze_b2_s3_endpoint`, `backblaze_b2_application_key`, and `backblaze_b2_key_id`. (Requires S3 Compatible API) See https://help.backblaze.com/hc/en-us/articles/360047425453\n\nWebDAV Servers require that you specify their `hostname`, `username`, and `password`.\n\nOneDrive follow the `auth_setup_link` and login with Microsoft.\n\nSharePoint supports delegated authentication through `auth_setup_link`, or app-only authentication with `sharepoint_tenant_id`, `sharepoint_client_id`, and either `sharepoint_client_secret` or `sharepoint_client_certificate`. Set `sharepoint_site_url` to scope the remote server to a site granted through Microsoft Graph `Sites.Selected`; leave it blank to browse all sites.\n\nBox follow the `auth_setup_link` and login with Box.\n\nDropbox specify if `dropbox_teams` then follow the `auth_setup_link` and login with Dropbox.\n\nGoogle Drive follow the `auth_setup_link` and login with Google.\n\nAzure Blob Storage `azure_blob_storage_account`, `azure_blob_storage_container`, `azure_blob_storage_access_key`, `azure_blob_storage_sas_token`, `azure_blob_storage_dns_suffix`\n\nAzure File Storage `azure_files_storage_account`, `azure_files_storage_access_key`, `azure_files_storage_share_name`, `azure_files_storage_dns_suffix`\n\nFilebase requires `filebase_bucket`, `filebase_access_key`, and `filebase_secret_key`.\n\nCloudflare requires `cloudflare_bucket`, `cloudflare_access_key`, `cloudflare_secret_key` and `cloudflare_endpoint`.\n\nLinode requires `linode_bucket`, `linode_access_key`, `linode_secret_key` and `linode_region`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Description: "Remote Server ID",
				Required:    true,
			},
			"disabled": schema.BoolAttribute{
				Description: "If true, this Remote Server is disabled. Updating it clears this flag, except for retired Agent v1 records, which remain disabled.",
				Computed:    true,
			},
			"authentication_method": schema.StringAttribute{
				Description: "Type of authentication method to use",
				Computed:    true,
			},
			"hostname": schema.StringAttribute{
				Description: "Hostname or IP address. For Agent Remote Servers, the Agent reports the hostname it connects from at each registration, replacing the stored value. This field is not included in the generated Agent configuration file. Setting it on Create or Update does not change the running Agent. Except for Agent Remote Servers, changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"remote_home_path": schema.StringAttribute{
				Description: "Initial home folder on remote server",
				Computed:    true,
			},
			"upload_staging_path": schema.StringAttribute{
				Description: "Upload staging path.  Applies to SFTP only.  If a path is provided here, files will first be uploaded to this path on the remote folder and the moved into the final correct path via an SFTP move command.  This is required by some remote MFT systems to emulate atomic uploads, which are otherwise not supoprted by SFTP.",
				Computed:    true,
			},
			"allow_relative_paths": schema.BoolAttribute{
				Description: "Allow relative paths in SFTP. If true, paths will not be forced to be absolute, allowing operations relative to the user's home directory.",
				Computed:    true,
			},
			"name": schema.StringAttribute{
				Description: "Internal name for your reference",
				Computed:    true,
			},
			"description": schema.StringAttribute{
				Description: "Internal description for your reference",
				Computed:    true,
			},
			"port": schema.Int64Attribute{
				Description: "Port for remote server. For Agent Remote Servers, the Agent reports its downstream proxy port at each registration, replacing the stored value. This field is not included in the generated Agent configuration file. Setting it on Create or Update does not change the running Agent.",
				Computed:    true,
			},
			"buffer_uploads": schema.StringAttribute{
				Description: "If set to always, uploads to this server will be uploaded first to Files.com before being sent to the remote server. This can improve performance in certain access patterns, such as high-latency connections.  It will cause data to be temporarily stored in Files.com. If set to auto, we will perform this optimization if we believe it to be a benefit in a given situation.",
				Computed:    true,
			},
			"max_connections": schema.Int64Attribute{
				Description: "Max number of parallel connections.  Ignored for S3 connections (we will parallelize these as much as possible).",
				Computed:    true,
			},
			"pin_to_site_region": schema.BoolAttribute{
				Description: "If true, we will ensure that all communications with this remote server are made through the primary region of the site.  This setting can also be overridden by a site-wide setting which will force it to true.",
				Computed:    true,
			},
			"pinned_region": schema.StringAttribute{
				Description: "If set, all communications with this remote server are made through the provided region.",
				Computed:    true,
			},
			"remote_server_credential_id": schema.Int64Attribute{
				Description: "ID of Remote Server Credential, if applicable. Except for Agent Remote Servers, changing where the Remote Server connects clears this unless it is provided with the change.",
				Computed:    true,
			},
			"s3_bucket": schema.StringAttribute{
				Description: "S3 bucket name",
				Computed:    true,
			},
			"s3_region": schema.StringAttribute{
				Description: "S3 region",
				Computed:    true,
			},
			"s3_kms_key_id": schema.StringAttribute{
				Description: "ARN of the AWS KMS key that encrypts files written to the bucket (SSE-KMS). Leave blank unless your bucket requires a specific key.",
				Computed:    true,
			},
			"aws_access_key": schema.StringAttribute{
				Description: "AWS Access Key.",
				Computed:    true,
			},
			"s3_assume_role_arn": schema.StringAttribute{
				Description: "AWS IAM Role ARN for AssumeRole authentication.",
				Computed:    true,
			},
			"s3_assume_role_duration_seconds": schema.Int64Attribute{
				Description: "Session duration in seconds for AssumeRole authentication (900-43200).",
				Computed:    true,
			},
			"s3_assume_role_external_id": schema.StringAttribute{
				Description: "External ID for AssumeRole authentication.",
				Computed:    true,
			},
			"server_certificate": schema.StringAttribute{
				Description: "Remote server certificate",
				Computed:    true,
			},
			"server_host_key": schema.StringAttribute{
				Description: "Pinned SSH host key or OpenSSH host certificate for SFTP. If omitted, Files.com detects and stores a host key, preferring plain keys over certificates. With `server_certificate=require_match` (the default), the server must present the exact pinned key or certificate and prove it holds the matching private key. A pinned certificate is compared in full, so renewal can require updating `server_host_key` even when its underlying key is unchanged. Files.com does not check certificate CA signatures, principals, or validity periods. Certificate expiration alone does not end the pin. Update `server_host_key` to replace the pin.",
				Computed:    true,
			},
			"server_type": schema.StringAttribute{
				Description: "Remote server type.",
				Computed:    true,
			},
			"site_admin_access": schema.BoolAttribute{
				Description: "Owner's preference for administrator access to this user-owned Remote Server. Null uses the Site policy's default. Only the owner may change it when the Site policy allows user choice.",
				Computed:    true,
			},
			"effective_site_admin_access": schema.BoolAttribute{
				Description: "Whether Site and Workspace Administrators can access this Remote Server under the current Site policy.",
				Computed:    true,
			},
			"user_id": schema.Int64Attribute{
				Description: "ID of the Integration-Centric user who owns this personal Remote Server, if any. Connections created by Site and Workspace Administrators have no owner.",
				Computed:    true,
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace ID (0 for default workspace)",
				Computed:    true,
			},
			"ssl": schema.StringAttribute{
				Description: "Should we require SSL?",
				Computed:    true,
			},
			"username": schema.StringAttribute{
				Description: "Remote server username.",
				Computed:    true,
			},
			"google_cloud_storage_bucket": schema.StringAttribute{
				Description: "Google Cloud Storage: Bucket Name",
				Computed:    true,
			},
			"google_cloud_storage_authentication_method": schema.StringAttribute{
				Description: "Google Cloud Storage: Authentication method. Can be json, hmac, or oauth.",
				Computed:    true,
			},
			"google_cloud_storage_oauth_scope": schema.StringAttribute{
				Description: "Google Cloud Storage: OAuth scope. Can be https://www.googleapis.com/auth/devstorage.read_only or https://www.googleapis.com/auth/devstorage.read_write.",
				Computed:    true,
			},
			"google_cloud_storage_project_id": schema.StringAttribute{
				Description: "Google Cloud Storage: Project ID",
				Computed:    true,
			},
			"google_cloud_storage_s3_compatible_access_key": schema.StringAttribute{
				Description: "Google Cloud Storage: S3-compatible Access Key.",
				Computed:    true,
			},
			"backblaze_b2_s3_endpoint": schema.StringAttribute{
				Description: "Backblaze B2 Cloud Storage: S3 Endpoint",
				Computed:    true,
			},
			"backblaze_b2_bucket": schema.StringAttribute{
				Description: "Backblaze B2 Cloud Storage: Bucket name",
				Computed:    true,
			},
			"wasabi_bucket": schema.StringAttribute{
				Description: "Wasabi: Bucket name",
				Computed:    true,
			},
			"wasabi_region": schema.StringAttribute{
				Description: "Wasabi: Region",
				Computed:    true,
			},
			"wasabi_access_key": schema.StringAttribute{
				Description: "Wasabi: Access Key.",
				Computed:    true,
			},
			"auth_status": schema.StringAttribute{
				Description: "Either `in_setup` or `complete`",
				Computed:    true,
			},
			"auth_account_name": schema.StringAttribute{
				Description: "Describes the authorized account",
				Computed:    true,
			},
			"one_drive_account_type": schema.StringAttribute{
				Description: "OneDrive: Either personal or business_other account types",
				Computed:    true,
			},
			"sharepoint_tenant_id": schema.StringAttribute{
				Description: "SharePoint: Microsoft Entra tenant ID for app-only authentication.",
				Computed:    true,
			},
			"sharepoint_client_id": schema.StringAttribute{
				Description: "SharePoint: Microsoft Entra application client ID for app-only authentication.",
				Computed:    true,
			},
			"sharepoint_app_authentication": schema.BoolAttribute{
				Description: "SharePoint: If true, this remote server uses Microsoft Entra app-only authentication.",
				Computed:    true,
			},
			"sharepoint_app_credential_type": schema.StringAttribute{
				Description: "SharePoint: App-only credential type. Either secret or certificate.",
				Computed:    true,
			},
			"sharepoint_site_url": schema.StringAttribute{
				Description: "SharePoint: Site URL to scope app-only authentication to a single site. Leave blank to browse all sites.",
				Computed:    true,
			},
			"azure_blob_storage_account": schema.StringAttribute{
				Description: "Azure Blob Storage: Account name. Changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"azure_blob_storage_container": schema.StringAttribute{
				Description: "Azure Blob Storage: Container name",
				Computed:    true,
			},
			"azure_blob_storage_hierarchical_namespace": schema.BoolAttribute{
				Description: "Azure Blob Storage: Does the storage account has hierarchical namespace feature enabled?",
				Computed:    true,
			},
			"azure_blob_storage_dns_suffix": schema.StringAttribute{
				Description: "Azure Blob Storage: Custom DNS suffix. Changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"azure_files_storage_account": schema.StringAttribute{
				Description: "Azure Files: Storage Account name. Changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"azure_files_storage_share_name": schema.StringAttribute{
				Description: "Azure Files:  Storage Share name",
				Computed:    true,
			},
			"azure_files_storage_dns_suffix": schema.StringAttribute{
				Description: "Azure Files: Custom DNS suffix. Changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"s3_compatible_bucket": schema.StringAttribute{
				Description: "S3-compatible: Bucket name",
				Computed:    true,
			},
			"s3_compatible_endpoint": schema.StringAttribute{
				Description: "S3-compatible: endpoint. Changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"s3_compatible_region": schema.StringAttribute{
				Description: "S3-compatible: region",
				Computed:    true,
			},
			"s3_compatible_virtual_hosted_style": schema.BoolAttribute{
				Description: "S3-compatible: If true, use virtual-hosted-style URLs instead of path-style URLs",
				Computed:    true,
			},
			"s3_compatible_access_key": schema.StringAttribute{
				Description: "S3-compatible: Access Key",
				Computed:    true,
			},
			"enable_dedicated_ips": schema.BoolAttribute{
				Description: "`true` if remote server only accepts connections from dedicated IPs",
				Computed:    true,
			},
			"custom_domain_id": schema.Int64Attribute{
				Description: "Custom Domain ID whose dedicated IP addresses are selected when this Remote Server uses dedicated IPs. Must be available to this Remote Server's workspace. Requires enable_dedicated_ips and cannot be combined with an outbound Agent. Set to null to use the site's default dedicated IPs.",
				Computed:    true,
			},
			"outbound_ip_addresses": schema.ListAttribute{
				Description: "Current eligible public IP addresses for the selected Custom Domain. Any address in this list may originate a connection. Empty when no domain is selected or its configuration is unavailable. Only included in responses for a single Remote Server.",
				Computed:    true,
				ElementType: types.StringType,
			},
			"files_agent_permission_set": schema.StringAttribute{
				Description: "Agent file permissions: `read_only`, `write_only`, or `read_write`. Files.com writes this value as `permission_set` in the configuration file generated for this Remote Server. Setting it on Create or Update changes the generated file, not a running Agent. The Agent enforces the permissions in its local configuration file, controlled by the host's system administrator, and reports them at registration, replacing the stored value.",
				Computed:    true,
			},
			"files_agent_root": schema.StringAttribute{
				Description: "Agent local root path. Files.com writes this value as `root` in the configuration file generated for this Remote Server. Setting it on Create or Update changes the generated file, not a running Agent. The Agent enforces the root in its local configuration file, controlled by the host's system administrator, and reports it at registration, replacing the stored value.",
				Computed:    true,
			},
			"files_agent_version": schema.StringAttribute{
				Description: "Files.com Agent version reported by the Agent at each registration, replacing the stored value. This field is not included in the generated Agent configuration file. Setting it on Create or Update does not update the running Agent.",
				Computed:    true,
			},
			"files_agent_up_to_date": schema.BoolAttribute{
				Description: "If true, the Files Agent is up to date.",
				Computed:    true,
			},
			"files_agent_latest_version": schema.StringAttribute{
				Description: "Latest available Files Agent version",
				Computed:    true,
			},
			"files_agent_supports_push_updates": schema.BoolAttribute{
				Description: "Files Agent supports receiving push updates",
				Computed:    true,
			},
			"direct_transfer_available": schema.BoolAttribute{
				Description: "Whether the Files Agent Proxy recently validated a direct transfer connection. `true` means a direct connection was recently validated (actual availability can vary by client network), `false` means direct transfers are enabled but not currently available, and `null` means direct transfers are disabled or unsupported. Only provided for a connected Files Agent when showing a single Remote Server.",
				Computed:    true,
			},
			"outbound_agent_id": schema.Int64Attribute{
				Description: "Route traffic to outbound on a files-agent. Changing this clears any saved credentials that are not provided with the change. OAuth accounts must be reconnected after the change is saved.",
				Computed:    true,
			},
			"filebase_bucket": schema.StringAttribute{
				Description: "Filebase: Bucket name",
				Computed:    true,
			},
			"filebase_access_key": schema.StringAttribute{
				Description: "Filebase: Access Key.",
				Computed:    true,
			},
			"files_api_key_prefix": schema.StringAttribute{
				Description: "Files.com direct link: paired API key prefix.",
				Computed:    true,
			},
			"cloudflare_bucket": schema.StringAttribute{
				Description: "Cloudflare: Bucket name",
				Computed:    true,
			},
			"cloudflare_access_key": schema.StringAttribute{
				Description: "Cloudflare: Access Key.",
				Computed:    true,
			},
			"cloudflare_endpoint": schema.StringAttribute{
				Description: "Cloudflare: endpoint. Changing this clears any saved credentials that are not provided with the change.",
				Computed:    true,
			},
			"dropbox_teams": schema.BoolAttribute{
				Description: "Dropbox: If true, list Team folders in root?",
				Computed:    true,
			},
			"linode_bucket": schema.StringAttribute{
				Description: "Linode: Bucket name",
				Computed:    true,
			},
			"linode_access_key": schema.StringAttribute{
				Description: "Linode: Access Key",
				Computed:    true,
			},
			"linode_region": schema.StringAttribute{
				Description: "Linode: region",
				Computed:    true,
			},
			"supports_versioning": schema.BoolAttribute{
				Description: "If true, this remote server supports file versioning. This value is determined automatically by Files.com.",
				Computed:    true,
			},
		},
	}
}

func (r *remoteServerDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data remoteServerDataSourceModel
	diags := req.Config.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsRemoteServerFind := files_sdk.RemoteServerFindParams{}
	paramsRemoteServerFind.Id = data.Id.ValueInt64()

	remoteServer, err := r.client.Find(paramsRemoteServerFind, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Reading Files RemoteServer",
			"Could not read remote_server id "+fmt.Sprint(data.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateDataSourceModel(ctx, remoteServer, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, data)
	resp.Diagnostics.Append(diags...)
}

func (r *remoteServerDataSource) populateDataSourceModel(ctx context.Context, remoteServer files_sdk.RemoteServer, state *remoteServerDataSourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(remoteServer.Id)
	state.Disabled = types.BoolPointerValue(remoteServer.Disabled)
	state.AuthenticationMethod = types.StringValue(remoteServer.AuthenticationMethod)
	state.Hostname = types.StringValue(remoteServer.Hostname)
	state.RemoteHomePath = types.StringValue(remoteServer.RemoteHomePath)
	state.UploadStagingPath = types.StringValue(remoteServer.UploadStagingPath)
	state.AllowRelativePaths = types.BoolPointerValue(remoteServer.AllowRelativePaths)
	state.Name = types.StringValue(remoteServer.Name)
	state.Description = types.StringValue(remoteServer.Description)
	state.Port = types.Int64Value(remoteServer.Port)
	state.BufferUploads = types.StringValue(remoteServer.BufferUploads)
	state.MaxConnections = types.Int64Value(remoteServer.MaxConnections)
	state.PinToSiteRegion = types.BoolPointerValue(remoteServer.PinToSiteRegion)
	state.PinnedRegion = types.StringValue(remoteServer.PinnedRegion)
	state.RemoteServerCredentialId = types.Int64Value(remoteServer.RemoteServerCredentialId)
	state.S3Bucket = types.StringValue(remoteServer.S3Bucket)
	state.S3Region = types.StringValue(remoteServer.S3Region)
	state.S3KmsKeyId = types.StringValue(remoteServer.S3KmsKeyId)
	state.AwsAccessKey = types.StringValue(remoteServer.AwsAccessKey)
	state.S3AssumeRoleArn = types.StringValue(remoteServer.S3AssumeRoleArn)
	state.S3AssumeRoleDurationSeconds = types.Int64Value(remoteServer.S3AssumeRoleDurationSeconds)
	state.S3AssumeRoleExternalId = types.StringValue(remoteServer.S3AssumeRoleExternalId)
	state.ServerCertificate = types.StringValue(remoteServer.ServerCertificate)
	state.ServerHostKey = types.StringValue(remoteServer.ServerHostKey)
	state.ServerType = types.StringValue(remoteServer.ServerType)
	state.SiteAdminAccess = types.BoolPointerValue(remoteServer.SiteAdminAccess)
	state.EffectiveSiteAdminAccess = types.BoolPointerValue(remoteServer.EffectiveSiteAdminAccess)
	state.UserId = types.Int64Value(remoteServer.UserId)
	state.WorkspaceId = types.Int64Value(remoteServer.WorkspaceId)
	state.Ssl = types.StringValue(remoteServer.Ssl)
	state.Username = types.StringValue(remoteServer.Username)
	state.GoogleCloudStorageBucket = types.StringValue(remoteServer.GoogleCloudStorageBucket)
	state.GoogleCloudStorageAuthenticationMethod = types.StringValue(remoteServer.GoogleCloudStorageAuthenticationMethod)
	state.GoogleCloudStorageOauthScope = types.StringValue(remoteServer.GoogleCloudStorageOauthScope)
	state.GoogleCloudStorageProjectId = types.StringValue(remoteServer.GoogleCloudStorageProjectId)
	state.GoogleCloudStorageS3CompatibleAccessKey = types.StringValue(remoteServer.GoogleCloudStorageS3CompatibleAccessKey)
	state.BackblazeB2S3Endpoint = types.StringValue(remoteServer.BackblazeB2S3Endpoint)
	state.BackblazeB2Bucket = types.StringValue(remoteServer.BackblazeB2Bucket)
	state.WasabiBucket = types.StringValue(remoteServer.WasabiBucket)
	state.WasabiRegion = types.StringValue(remoteServer.WasabiRegion)
	state.WasabiAccessKey = types.StringValue(remoteServer.WasabiAccessKey)
	state.AuthStatus = types.StringValue(remoteServer.AuthStatus)
	state.AuthAccountName = types.StringValue(remoteServer.AuthAccountName)
	state.OneDriveAccountType = types.StringValue(remoteServer.OneDriveAccountType)
	state.SharepointTenantId = types.StringValue(remoteServer.SharepointTenantId)
	state.SharepointClientId = types.StringValue(remoteServer.SharepointClientId)
	state.SharepointAppAuthentication = types.BoolPointerValue(remoteServer.SharepointAppAuthentication)
	state.SharepointAppCredentialType = types.StringValue(remoteServer.SharepointAppCredentialType)
	state.SharepointSiteUrl = types.StringValue(remoteServer.SharepointSiteUrl)
	state.AzureBlobStorageAccount = types.StringValue(remoteServer.AzureBlobStorageAccount)
	state.AzureBlobStorageContainer = types.StringValue(remoteServer.AzureBlobStorageContainer)
	state.AzureBlobStorageHierarchicalNamespace = types.BoolPointerValue(remoteServer.AzureBlobStorageHierarchicalNamespace)
	state.AzureBlobStorageDnsSuffix = types.StringValue(remoteServer.AzureBlobStorageDnsSuffix)
	state.AzureFilesStorageAccount = types.StringValue(remoteServer.AzureFilesStorageAccount)
	state.AzureFilesStorageShareName = types.StringValue(remoteServer.AzureFilesStorageShareName)
	state.AzureFilesStorageDnsSuffix = types.StringValue(remoteServer.AzureFilesStorageDnsSuffix)
	state.S3CompatibleBucket = types.StringValue(remoteServer.S3CompatibleBucket)
	state.S3CompatibleEndpoint = types.StringValue(remoteServer.S3CompatibleEndpoint)
	state.S3CompatibleRegion = types.StringValue(remoteServer.S3CompatibleRegion)
	state.S3CompatibleVirtualHostedStyle = types.BoolPointerValue(remoteServer.S3CompatibleVirtualHostedStyle)
	state.S3CompatibleAccessKey = types.StringValue(remoteServer.S3CompatibleAccessKey)
	state.EnableDedicatedIps = types.BoolPointerValue(remoteServer.EnableDedicatedIps)
	state.CustomDomainId = types.Int64Value(remoteServer.CustomDomainId)
	state.OutboundIpAddresses, propDiags = types.ListValueFrom(ctx, types.StringType, remoteServer.OutboundIpAddresses)
	diags.Append(propDiags...)
	state.FilesAgentPermissionSet = types.StringValue(remoteServer.FilesAgentPermissionSet)
	state.FilesAgentRoot = types.StringValue(remoteServer.FilesAgentRoot)
	state.FilesAgentVersion = types.StringValue(remoteServer.FilesAgentVersion)
	state.FilesAgentUpToDate = types.BoolPointerValue(remoteServer.FilesAgentUpToDate)
	state.FilesAgentLatestVersion = types.StringValue(remoteServer.FilesAgentLatestVersion)
	state.FilesAgentSupportsPushUpdates = types.BoolPointerValue(remoteServer.FilesAgentSupportsPushUpdates)
	state.DirectTransferAvailable = types.BoolPointerValue(remoteServer.DirectTransferAvailable)
	state.OutboundAgentId = types.Int64Value(remoteServer.OutboundAgentId)
	state.FilebaseBucket = types.StringValue(remoteServer.FilebaseBucket)
	state.FilebaseAccessKey = types.StringValue(remoteServer.FilebaseAccessKey)
	state.FilesApiKeyPrefix = types.StringValue(remoteServer.FilesApiKeyPrefix)
	state.CloudflareBucket = types.StringValue(remoteServer.CloudflareBucket)
	state.CloudflareAccessKey = types.StringValue(remoteServer.CloudflareAccessKey)
	state.CloudflareEndpoint = types.StringValue(remoteServer.CloudflareEndpoint)
	state.DropboxTeams = types.BoolPointerValue(remoteServer.DropboxTeams)
	state.LinodeBucket = types.StringValue(remoteServer.LinodeBucket)
	state.LinodeAccessKey = types.StringValue(remoteServer.LinodeAccessKey)
	state.LinodeRegion = types.StringValue(remoteServer.LinodeRegion)
	state.SupportsVersioning = types.BoolPointerValue(remoteServer.SupportsVersioning)

	return
}
