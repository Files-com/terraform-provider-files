package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	behavior "github.com/Files-com/files-sdk-go/v3/behavior"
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
	_ resource.Resource                = &behaviorResource{}
	_ resource.ResourceWithConfigure   = &behaviorResource{}
	_ resource.ResourceWithImportState = &behaviorResource{}
)

func NewBehaviorResource() resource.Resource {
	return &behaviorResource{}
}

type behaviorResource struct {
	client *behavior.Client
}

type behaviorResourceModel struct {
	Path                        types.String  `tfsdk:"path"`
	Behavior                    types.String  `tfsdk:"behavior"`
	Name                        types.String  `tfsdk:"name"`
	Description                 types.String  `tfsdk:"description"`
	Value                       types.Dynamic `tfsdk:"value"`
	DisableParentFolderBehavior types.Bool    `tfsdk:"disable_parent_folder_behavior"`
	Recursive                   types.Bool    `tfsdk:"recursive"`
	Id                          types.Int64   `tfsdk:"id"`
	AttachmentUrl               types.String  `tfsdk:"attachment_url"`
	PublicHostingUrl            types.String  `tfsdk:"public_hosting_url"`
	Inherited                   types.Bool    `tfsdk:"inherited"`
	Managed                     types.Bool    `tfsdk:"managed"`
	RootBehaviorSiteAdminOnly   types.Bool    `tfsdk:"root_behavior_site_admin_only"`
}

func (r *behaviorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = &behavior.Client{Config: sdk_config}
}

func (r *behaviorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_behavior"
}

func (r *behaviorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A Behavior is an API resource for what are also known as Folder Settings.  Every behavior is associated with a folder.\n\nDepending on the behavior, it may also operate on child folders.  It may be overridable at the child folder level or maybe can be added to at the child folder level.  The exact options for each behavior type are explained in the table below.\n\nEach behavior type also has a recursion mode in the behavior type documentation. `always` means the behavior is always recursive, `never` means it is never recursive, and `sometimes` means callers may choose the value of the `recursive` field.\n\nSome behavior types are visible to users without administrative permission on the behavior's folder, as indicated by `Visible to non-admins?` below. List Behaviors and List Behaviors by Path return these types when the user can see that the folder exists through a permission on that folder, an applicable permission on an ancestor folder, or a permission on a descendant folder. Seeing that a folder exists does not grant access to its files. Every user can see the site root, so root-level behaviors of these types appear in site-wide lists even for users with no folder permissions.\n\nUsers whose view starts at a Partner Root or User Root are the exception. They see a behavior from a folder above that root, including the site root, only when the behavior is recursive and applies to a folder they can see, because it affects their own files. Other behaviors above the root are not returned, because they apply to nothing these users can reach.\n\nLists remain subject to the request's workspace scope. The same folder visibility rules apply to exports of these lists.\n\nIn API list responses, site administrators and users with administrative permission on the behavior's own folder receive administrator values. Other users receive reduced values with sensitive settings removed. For Serve Publicly, these responses retain `value.key` and `public_hosting_url`, when configured, but omit the hosting `username` and `password`. The password is write-only for everyone. Some behavior types are also settable by users without administrative permission, as described below.\n\nEach behavior uses a different format for its settings value. The accepted fields and an example are shown with each behavior type. In the REST API, send these settings as JSON within the `value` field.\n\nNote: Append Timestamp behavior removed. Check [Override Upload Filename](#override-upload-filename-behaviors) behavior which have even more functionality to modify name on upload.",
		Attributes: map[string]schema.Attribute{
			"path": schema.StringAttribute{
				Description: "Folder path.  Note that Behavior paths cannot be updated once initially set.  You will need to remove and re-create the behavior on the new path. This must be slash-delimited, but it must neither start nor end with a slash. Maximum of 5000 characters.",
				Required:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"behavior": schema.StringAttribute{
				Description: "Behavior type.",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("webhook", "file_expiration", "auto_encrypt", "lock_subfolders", "storage_region", "serve_publicly", "create_user_folders", "inbox", "limit_file_extensions", "limit_file_regex", "amazon_sns", "watermark", "remote_server_mount", "slack_webhook", "auto_decrypt", "override_upload_filename", "permission_fence", "limit_filename_length", "organize_files_into_subfolders", "teams_webhook", "google_pub_sub", "archive_overwritten_or_deleted_files", "auto_recrypt", "metadata_category", "auto_unzip", "remote_server_metadata_index", "malware_scanning"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name for this behavior.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Description: "Description for this behavior.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"value": schema.DynamicAttribute{
				Description: "Settings for this behavior. Wrap the value under the selected behavior name. See the Behavior sections above for fields and examples.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Dynamic{
					lib.DeprecatedSiblingDiscriminatorValue("files_behavior.value", "behavior", []lib.JSONSchemaVariant{{Name: "webhook", Value: "webhook", RootType: "object", Writable: []string{"urls", "method", "triggers", "triggering_filenames", "exclude_filenames", "encoding", "headers", "body", "verification_token", "file_form_field", "file_as_body", "use_dedicated_ips"}, LegacyProperty: "urls", LegacyList: true, ValueTypes: map[string]string{"urls": "list", "triggers": "list", "triggering_filenames": "list", "exclude_filenames": "list", "file_as_body": "boolean", "use_dedicated_ips": "boolean"}}, {Name: "file_expiration", Value: "file_expiration", RootType: "object", Writable: []string{"days_to_retain", "delete_empty_folders"}, LegacyProperty: "days_to_retain", ValueTypes: map[string]string{"days_to_retain": "integer", "delete_empty_folders": "boolean"}}, {Name: "auto_encrypt", Value: "auto_encrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "signing_key_id", "suffix", "armor", "gpg_key_partner_id"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "signing_key_id": "integer", "armor": "boolean", "gpg_key_partner_id": "integer"}}, {Name: "lock_subfolders", Value: "lock_subfolders", RootType: "object", Writable: []string{"level"}}, {Name: "storage_region", Value: "storage_region", RootType: "string"}, {Name: "serve_publicly", Value: "serve_publicly", RootType: "object", Writable: []string{"key", "show_index", "force_download", "sandbox_html", "custom_domain_only", "username", "password", "cors_enabled", "cors_allowed_origins", "require_site_authentication"}, WriteOnly: []string{"password"}, ValueTypes: map[string]string{"show_index": "boolean", "force_download": "boolean", "sandbox_html": "boolean", "custom_domain_only": "boolean", "cors_enabled": "boolean", "cors_allowed_origins": "list", "require_site_authentication": "boolean"}}, {Name: "create_user_folders", Value: "create_user_folders", RootType: "object", Writable: []string{"permission", "additional_permission", "existing_users", "group_id", "new_folder_name", "subfolders"}, ValueTypes: map[string]string{"existing_users": "boolean", "group_id": "integer", "subfolders": "list"}}, {Name: "inbox", Value: "inbox", RootType: "object", Writable: []string{"key", "dont_separate_submissions_by_folder", "dont_separate_submissions_by_folder_for_inbound_email", "dont_allow_folders_in_uploads", "require_inbox_recipient", "show_on_login_page", "clickwrap_id", "form_field_set_id", "title", "description", "help_text", "require_registration", "password", "path_template", "path_template_time_zone", "enable_inbound_email_address", "notify_senders_on_successful_uploads_via_email", "notify_senders_on_successful_uploads_via_web", "allow_whitelisting", "whitelist", "disable_web_upload", "capture_email_body_filename", "capture_email_body_html_filename", "capture_email_raw_filename", "requested_upload_slots"}, WriteOnly: []string{"password", "enable_inbound_email_address"}, ValueTypes: map[string]string{"dont_separate_submissions_by_folder": "boolean", "dont_separate_submissions_by_folder_for_inbound_email": "boolean", "dont_allow_folders_in_uploads": "boolean", "require_inbox_recipient": "boolean", "show_on_login_page": "boolean", "clickwrap_id": "integer", "form_field_set_id": "integer", "require_registration": "boolean", "enable_inbound_email_address": "boolean", "notify_senders_on_successful_uploads_via_email": "boolean", "notify_senders_on_successful_uploads_via_web": "boolean", "allow_whitelisting": "boolean", "disable_web_upload": "boolean", "requested_upload_slots": "list", "requested_upload_slots[]": "object"}}, {Name: "limit_file_extensions", Value: "limit_file_extensions", RootType: "object", Writable: []string{"extensions", "mode"}, ValueTypes: map[string]string{"extensions": "list"}}, {Name: "limit_file_regex", Value: "limit_file_regex", RootType: "array", ValueTypes: map[string]string{"": "list"}}, {Name: "amazon_sns", Value: "amazon_sns", RootType: "object", Writable: []string{"arns", "triggers", "aws_credentials", "body"}, WriteOnly: []string{"aws_credentials.secret_access_key"}, ValueTypes: map[string]string{"arns": "list", "triggers": "list", "aws_credentials": "object"}}, {Name: "watermark", Value: "watermark", RootType: "object", Writable: []string{"gravity", "max_height_or_width", "transparency", "dynamic_text"}, ValueTypes: map[string]string{"max_height_or_width": "integer", "transparency": "integer"}}, {Name: "remote_server_mount", Value: "remote_server_mount", RootType: "object", Writable: []string{"remote_server_id", "remote_path"}, ValueTypes: map[string]string{"remote_server_id": "integer"}}, {Name: "slack_webhook", Value: "slack_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "username", "channel", "icon_emoji", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "auto_decrypt", Value: "auto_decrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "suffix", "suffixes", "ignore_mdc_error", "gpg_key_partner_id", "use_all_private_keys"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "suffixes": "list", "ignore_mdc_error": "boolean", "gpg_key_partner_id": "integer", "use_all_private_keys": "boolean"}}, {Name: "override_upload_filename", Value: "override_upload_filename", RootType: "object", Writable: []string{"filename_override_pattern", "filename_replace_from", "filename_replace_to", "filename_regex_replace_from", "filename_regex_replace_to", "time_zone"}}, {Name: "permission_fence", Value: "permission_fence", RootType: "object", Writable: []string{"fenced_permissions"}}, {Name: "limit_filename_length", Value: "limit_filename_length", RootType: "object", Writable: []string{"max_length", "shorten"}, ValueTypes: map[string]string{"max_length": "integer", "shorten": "boolean"}}, {Name: "organize_files_into_subfolders", Value: "organize_files_into_subfolders", RootType: "object", Writable: []string{"subfolder_name_type", "regex", "strftime_format", "time_zone", "apply_behavior"}, WriteOnly: []string{"apply_behavior"}, ValueTypes: map[string]string{"apply_behavior": "boolean"}}, {Name: "teams_webhook", Value: "teams_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "google_pub_sub", Value: "google_pub_sub", RootType: "object", Writable: []string{"projects_topics", "triggers", "google_credentials", "body"}, WriteOnly: []string{"google_credentials.private_key"}, ValueTypes: map[string]string{"projects_topics": "list", "projects_topics[]": "object", "triggers": "list", "google_credentials": "object"}}, {Name: "archive_overwritten_or_deleted_files", Value: "archive_overwritten_or_deleted_files", RootType: "object", Writable: []string{"archive_path"}}, {Name: "auto_recrypt", Value: "auto_recrypt", RootType: "object", Writable: []string{"decrypt_gpg_key_ids", "encrypt_gpg_key_ids", "decrypt_gpg_key_partner_id", "encrypt_gpg_key_partner_id", "ignore_mdc_error", "signing_key_id", "armor"}, ValueTypes: map[string]string{"decrypt_gpg_key_ids": "list", "decrypt_gpg_key_ids[]": "integer", "encrypt_gpg_key_ids": "list", "encrypt_gpg_key_ids[]": "integer", "decrypt_gpg_key_partner_id": "integer", "encrypt_gpg_key_partner_id": "integer", "ignore_mdc_error": "boolean", "signing_key_id": "integer", "armor": "boolean"}}, {Name: "metadata_category", Value: "metadata_category", RootType: "object", Writable: []string{"metadata_category_id"}, ValueTypes: map[string]string{"metadata_category_id": "integer"}}, {Name: "auto_unzip", Value: "auto_unzip", RootType: "object", Writable: []string{"destination_path", "path_time_zone"}}, {Name: "remote_server_metadata_index", Value: "remote_server_metadata_index", RootType: "object", Writable: []string{"interval_minutes"}, ValueTypes: map[string]string{"interval_minutes": "integer"}}, {Name: "malware_scanning", Value: "malware_scanning", RootType: "object"}}, "Nested validation begins and legacy files_behavior.value formats stop being supported on March 1, 2027. See https://registry.terraform.io/providers/Files-com/files/latest/docs/resources/behavior for examples."),
				},
				PlanModifiers: []planmodifier.Dynamic{
					dynamicplanmodifier.UseStateForUnknown(),
				},
			},
			"disable_parent_folder_behavior": schema.BoolAttribute{
				Description: "If true, disables the inherited behavior for this folder and its children. Valid only for behavior types that child folders may override, and requires recursive to be true. Rejected for all other behavior types.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"recursive": schema.BoolAttribute{
				Description: "Whether this behavior is recursive for this record. `always` behaviors are always `true`, `never` behaviors are always `false`, and `sometimes` behaviors may be either value.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"id": schema.Int64Attribute{
				Description: "Folder behavior ID",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"attachment_url": schema.StringAttribute{
				Description: "URL for attached file",
				Computed:    true,
			},
			"public_hosting_url": schema.StringAttribute{
				Description: "Public URL for this publicly hosted folder when the `Serve Publicly` behavior has a key configured. When a Custom Domain with `public_hosting` destination is attached to this behavior, the URL uses that domain. Otherwise it uses the site's `subdomain.hosted-by-files.com` host, unless `custom_domain_only` is enabled, in which case no URL is returned.",
				Computed:    true,
			},
			"inherited": schema.BoolAttribute{
				Description: "If true, this behavior is inherited from a higher scope rather than owned by the requested workspace.",
				Computed:    true,
			},
			"managed": schema.BoolAttribute{
				Description: "If true, this behavior is controlled by a parent-site policy and cannot be modified locally.",
				Computed:    true,
			},
			"root_behavior_site_admin_only": schema.BoolAttribute{
				Description: "If true, this behavior may only be modified by a site admin because it is at the site root or disables a root behavior.",
				Computed:    true,
			},
		},
	}
}

func (r *behaviorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan behaviorResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config behaviorResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsBehaviorCreate := files_sdk.BehaviorCreateParams{}
	createValue, diags := lib.DynamicSiblingDiscriminatorToAPI(ctx, path.Root("value"), config.Value, config.Behavior.ValueString(), []lib.JSONSchemaVariant{{Name: "webhook", Value: "webhook", RootType: "object", Writable: []string{"urls", "method", "triggers", "triggering_filenames", "exclude_filenames", "encoding", "headers", "body", "verification_token", "file_form_field", "file_as_body", "use_dedicated_ips"}, LegacyProperty: "urls", LegacyList: true, ValueTypes: map[string]string{"urls": "list", "triggers": "list", "triggering_filenames": "list", "exclude_filenames": "list", "file_as_body": "boolean", "use_dedicated_ips": "boolean"}}, {Name: "file_expiration", Value: "file_expiration", RootType: "object", Writable: []string{"days_to_retain", "delete_empty_folders"}, LegacyProperty: "days_to_retain", ValueTypes: map[string]string{"days_to_retain": "integer", "delete_empty_folders": "boolean"}}, {Name: "auto_encrypt", Value: "auto_encrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "signing_key_id", "suffix", "armor", "gpg_key_partner_id"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "signing_key_id": "integer", "armor": "boolean", "gpg_key_partner_id": "integer"}}, {Name: "lock_subfolders", Value: "lock_subfolders", RootType: "object", Writable: []string{"level"}}, {Name: "storage_region", Value: "storage_region", RootType: "string"}, {Name: "serve_publicly", Value: "serve_publicly", RootType: "object", Writable: []string{"key", "show_index", "force_download", "sandbox_html", "custom_domain_only", "username", "password", "cors_enabled", "cors_allowed_origins", "require_site_authentication"}, WriteOnly: []string{"password"}, ValueTypes: map[string]string{"show_index": "boolean", "force_download": "boolean", "sandbox_html": "boolean", "custom_domain_only": "boolean", "cors_enabled": "boolean", "cors_allowed_origins": "list", "require_site_authentication": "boolean"}}, {Name: "create_user_folders", Value: "create_user_folders", RootType: "object", Writable: []string{"permission", "additional_permission", "existing_users", "group_id", "new_folder_name", "subfolders"}, ValueTypes: map[string]string{"existing_users": "boolean", "group_id": "integer", "subfolders": "list"}}, {Name: "inbox", Value: "inbox", RootType: "object", Writable: []string{"key", "dont_separate_submissions_by_folder", "dont_separate_submissions_by_folder_for_inbound_email", "dont_allow_folders_in_uploads", "require_inbox_recipient", "show_on_login_page", "clickwrap_id", "form_field_set_id", "title", "description", "help_text", "require_registration", "password", "path_template", "path_template_time_zone", "enable_inbound_email_address", "notify_senders_on_successful_uploads_via_email", "notify_senders_on_successful_uploads_via_web", "allow_whitelisting", "whitelist", "disable_web_upload", "capture_email_body_filename", "capture_email_body_html_filename", "capture_email_raw_filename", "requested_upload_slots"}, WriteOnly: []string{"password", "enable_inbound_email_address"}, ValueTypes: map[string]string{"dont_separate_submissions_by_folder": "boolean", "dont_separate_submissions_by_folder_for_inbound_email": "boolean", "dont_allow_folders_in_uploads": "boolean", "require_inbox_recipient": "boolean", "show_on_login_page": "boolean", "clickwrap_id": "integer", "form_field_set_id": "integer", "require_registration": "boolean", "enable_inbound_email_address": "boolean", "notify_senders_on_successful_uploads_via_email": "boolean", "notify_senders_on_successful_uploads_via_web": "boolean", "allow_whitelisting": "boolean", "disable_web_upload": "boolean", "requested_upload_slots": "list", "requested_upload_slots[]": "object"}}, {Name: "limit_file_extensions", Value: "limit_file_extensions", RootType: "object", Writable: []string{"extensions", "mode"}, ValueTypes: map[string]string{"extensions": "list"}}, {Name: "limit_file_regex", Value: "limit_file_regex", RootType: "array", ValueTypes: map[string]string{"": "list"}}, {Name: "amazon_sns", Value: "amazon_sns", RootType: "object", Writable: []string{"arns", "triggers", "aws_credentials", "body"}, WriteOnly: []string{"aws_credentials.secret_access_key"}, ValueTypes: map[string]string{"arns": "list", "triggers": "list", "aws_credentials": "object"}}, {Name: "watermark", Value: "watermark", RootType: "object", Writable: []string{"gravity", "max_height_or_width", "transparency", "dynamic_text"}, ValueTypes: map[string]string{"max_height_or_width": "integer", "transparency": "integer"}}, {Name: "remote_server_mount", Value: "remote_server_mount", RootType: "object", Writable: []string{"remote_server_id", "remote_path"}, ValueTypes: map[string]string{"remote_server_id": "integer"}}, {Name: "slack_webhook", Value: "slack_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "username", "channel", "icon_emoji", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "auto_decrypt", Value: "auto_decrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "suffix", "suffixes", "ignore_mdc_error", "gpg_key_partner_id", "use_all_private_keys"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "suffixes": "list", "ignore_mdc_error": "boolean", "gpg_key_partner_id": "integer", "use_all_private_keys": "boolean"}}, {Name: "override_upload_filename", Value: "override_upload_filename", RootType: "object", Writable: []string{"filename_override_pattern", "filename_replace_from", "filename_replace_to", "filename_regex_replace_from", "filename_regex_replace_to", "time_zone"}}, {Name: "permission_fence", Value: "permission_fence", RootType: "object", Writable: []string{"fenced_permissions"}}, {Name: "limit_filename_length", Value: "limit_filename_length", RootType: "object", Writable: []string{"max_length", "shorten"}, ValueTypes: map[string]string{"max_length": "integer", "shorten": "boolean"}}, {Name: "organize_files_into_subfolders", Value: "organize_files_into_subfolders", RootType: "object", Writable: []string{"subfolder_name_type", "regex", "strftime_format", "time_zone", "apply_behavior"}, WriteOnly: []string{"apply_behavior"}, ValueTypes: map[string]string{"apply_behavior": "boolean"}}, {Name: "teams_webhook", Value: "teams_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "google_pub_sub", Value: "google_pub_sub", RootType: "object", Writable: []string{"projects_topics", "triggers", "google_credentials", "body"}, WriteOnly: []string{"google_credentials.private_key"}, ValueTypes: map[string]string{"projects_topics": "list", "projects_topics[]": "object", "triggers": "list", "google_credentials": "object"}}, {Name: "archive_overwritten_or_deleted_files", Value: "archive_overwritten_or_deleted_files", RootType: "object", Writable: []string{"archive_path"}}, {Name: "auto_recrypt", Value: "auto_recrypt", RootType: "object", Writable: []string{"decrypt_gpg_key_ids", "encrypt_gpg_key_ids", "decrypt_gpg_key_partner_id", "encrypt_gpg_key_partner_id", "ignore_mdc_error", "signing_key_id", "armor"}, ValueTypes: map[string]string{"decrypt_gpg_key_ids": "list", "decrypt_gpg_key_ids[]": "integer", "encrypt_gpg_key_ids": "list", "encrypt_gpg_key_ids[]": "integer", "decrypt_gpg_key_partner_id": "integer", "encrypt_gpg_key_partner_id": "integer", "ignore_mdc_error": "boolean", "signing_key_id": "integer", "armor": "boolean"}}, {Name: "metadata_category", Value: "metadata_category", RootType: "object", Writable: []string{"metadata_category_id"}, ValueTypes: map[string]string{"metadata_category_id": "integer"}}, {Name: "auto_unzip", Value: "auto_unzip", RootType: "object", Writable: []string{"destination_path", "path_time_zone"}}, {Name: "remote_server_metadata_index", Value: "remote_server_metadata_index", RootType: "object", Writable: []string{"interval_minutes"}, ValueTypes: map[string]string{"interval_minutes": "integer"}}, {Name: "malware_scanning", Value: "malware_scanning", RootType: "object"}})
	resp.Diagnostics.Append(diags...)
	paramsBehaviorCreate.Value = createValue
	if !plan.DisableParentFolderBehavior.IsNull() && !plan.DisableParentFolderBehavior.IsUnknown() {
		paramsBehaviorCreate.DisableParentFolderBehavior = plan.DisableParentFolderBehavior.ValueBoolPointer()
	}
	if !plan.Recursive.IsNull() && !plan.Recursive.IsUnknown() {
		paramsBehaviorCreate.Recursive = plan.Recursive.ValueBoolPointer()
	}
	paramsBehaviorCreate.Name = plan.Name.ValueString()
	paramsBehaviorCreate.Description = plan.Description.ValueString()
	paramsBehaviorCreate.Path = plan.Path.ValueString()
	paramsBehaviorCreate.Behavior = plan.Behavior.ValueString()

	if resp.Diagnostics.HasError() {
		return
	}

	behavior, err := r.client.Create(paramsBehaviorCreate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Files Behavior",
			"Could not create behavior, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, behavior, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *behaviorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state behaviorResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsBehaviorFind := files_sdk.BehaviorFindParams{}
	paramsBehaviorFind.Id = state.Id.ValueInt64()

	behavior, err := r.client.Find(paramsBehaviorFind, files_sdk.WithContext(ctx))
	if err != nil {
		if files_sdk.IsNotExist(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading Files Behavior",
			"Could not read behavior id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, behavior, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *behaviorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan behaviorResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config behaviorResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state behaviorResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsBehaviorUpdate := map[string]interface{}{}
	if !plan.Id.IsNull() && !plan.Id.IsUnknown() {
		paramsBehaviorUpdate["id"] = plan.Id.ValueInt64()
	}
	if !config.Value.IsNull() && !config.Value.IsUnknown() {
		updateValue, diags := lib.DynamicSiblingDiscriminatorUpdateToAPI(ctx, path.Root("value"), config.Value, state.Value, config.Behavior.ValueString(), []lib.JSONSchemaVariant{{Name: "webhook", Value: "webhook", RootType: "object", Writable: []string{"urls", "method", "triggers", "triggering_filenames", "exclude_filenames", "encoding", "headers", "body", "verification_token", "file_form_field", "file_as_body", "use_dedicated_ips"}, LegacyProperty: "urls", LegacyList: true, ValueTypes: map[string]string{"urls": "list", "triggers": "list", "triggering_filenames": "list", "exclude_filenames": "list", "file_as_body": "boolean", "use_dedicated_ips": "boolean"}}, {Name: "file_expiration", Value: "file_expiration", RootType: "object", Writable: []string{"days_to_retain", "delete_empty_folders"}, LegacyProperty: "days_to_retain", ValueTypes: map[string]string{"days_to_retain": "integer", "delete_empty_folders": "boolean"}}, {Name: "auto_encrypt", Value: "auto_encrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "signing_key_id", "suffix", "armor", "gpg_key_partner_id"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "signing_key_id": "integer", "armor": "boolean", "gpg_key_partner_id": "integer"}}, {Name: "lock_subfolders", Value: "lock_subfolders", RootType: "object", Writable: []string{"level"}}, {Name: "storage_region", Value: "storage_region", RootType: "string"}, {Name: "serve_publicly", Value: "serve_publicly", RootType: "object", Writable: []string{"key", "show_index", "force_download", "sandbox_html", "custom_domain_only", "username", "password", "cors_enabled", "cors_allowed_origins", "require_site_authentication"}, WriteOnly: []string{"password"}, ValueTypes: map[string]string{"show_index": "boolean", "force_download": "boolean", "sandbox_html": "boolean", "custom_domain_only": "boolean", "cors_enabled": "boolean", "cors_allowed_origins": "list", "require_site_authentication": "boolean"}}, {Name: "create_user_folders", Value: "create_user_folders", RootType: "object", Writable: []string{"permission", "additional_permission", "existing_users", "group_id", "new_folder_name", "subfolders"}, ValueTypes: map[string]string{"existing_users": "boolean", "group_id": "integer", "subfolders": "list"}}, {Name: "inbox", Value: "inbox", RootType: "object", Writable: []string{"key", "dont_separate_submissions_by_folder", "dont_separate_submissions_by_folder_for_inbound_email", "dont_allow_folders_in_uploads", "require_inbox_recipient", "show_on_login_page", "clickwrap_id", "form_field_set_id", "title", "description", "help_text", "require_registration", "password", "path_template", "path_template_time_zone", "enable_inbound_email_address", "notify_senders_on_successful_uploads_via_email", "notify_senders_on_successful_uploads_via_web", "allow_whitelisting", "whitelist", "disable_web_upload", "capture_email_body_filename", "capture_email_body_html_filename", "capture_email_raw_filename", "requested_upload_slots"}, WriteOnly: []string{"password", "enable_inbound_email_address"}, ValueTypes: map[string]string{"dont_separate_submissions_by_folder": "boolean", "dont_separate_submissions_by_folder_for_inbound_email": "boolean", "dont_allow_folders_in_uploads": "boolean", "require_inbox_recipient": "boolean", "show_on_login_page": "boolean", "clickwrap_id": "integer", "form_field_set_id": "integer", "require_registration": "boolean", "enable_inbound_email_address": "boolean", "notify_senders_on_successful_uploads_via_email": "boolean", "notify_senders_on_successful_uploads_via_web": "boolean", "allow_whitelisting": "boolean", "disable_web_upload": "boolean", "requested_upload_slots": "list", "requested_upload_slots[]": "object"}}, {Name: "limit_file_extensions", Value: "limit_file_extensions", RootType: "object", Writable: []string{"extensions", "mode"}, ValueTypes: map[string]string{"extensions": "list"}}, {Name: "limit_file_regex", Value: "limit_file_regex", RootType: "array", ValueTypes: map[string]string{"": "list"}}, {Name: "amazon_sns", Value: "amazon_sns", RootType: "object", Writable: []string{"arns", "triggers", "aws_credentials", "body"}, WriteOnly: []string{"aws_credentials.secret_access_key"}, ValueTypes: map[string]string{"arns": "list", "triggers": "list", "aws_credentials": "object"}}, {Name: "watermark", Value: "watermark", RootType: "object", Writable: []string{"gravity", "max_height_or_width", "transparency", "dynamic_text"}, ValueTypes: map[string]string{"max_height_or_width": "integer", "transparency": "integer"}}, {Name: "remote_server_mount", Value: "remote_server_mount", RootType: "object", Writable: []string{"remote_server_id", "remote_path"}, ValueTypes: map[string]string{"remote_server_id": "integer"}}, {Name: "slack_webhook", Value: "slack_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "username", "channel", "icon_emoji", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "auto_decrypt", Value: "auto_decrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "suffix", "suffixes", "ignore_mdc_error", "gpg_key_partner_id", "use_all_private_keys"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "suffixes": "list", "ignore_mdc_error": "boolean", "gpg_key_partner_id": "integer", "use_all_private_keys": "boolean"}}, {Name: "override_upload_filename", Value: "override_upload_filename", RootType: "object", Writable: []string{"filename_override_pattern", "filename_replace_from", "filename_replace_to", "filename_regex_replace_from", "filename_regex_replace_to", "time_zone"}}, {Name: "permission_fence", Value: "permission_fence", RootType: "object", Writable: []string{"fenced_permissions"}}, {Name: "limit_filename_length", Value: "limit_filename_length", RootType: "object", Writable: []string{"max_length", "shorten"}, ValueTypes: map[string]string{"max_length": "integer", "shorten": "boolean"}}, {Name: "organize_files_into_subfolders", Value: "organize_files_into_subfolders", RootType: "object", Writable: []string{"subfolder_name_type", "regex", "strftime_format", "time_zone", "apply_behavior"}, WriteOnly: []string{"apply_behavior"}, ValueTypes: map[string]string{"apply_behavior": "boolean"}}, {Name: "teams_webhook", Value: "teams_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "google_pub_sub", Value: "google_pub_sub", RootType: "object", Writable: []string{"projects_topics", "triggers", "google_credentials", "body"}, WriteOnly: []string{"google_credentials.private_key"}, ValueTypes: map[string]string{"projects_topics": "list", "projects_topics[]": "object", "triggers": "list", "google_credentials": "object"}}, {Name: "archive_overwritten_or_deleted_files", Value: "archive_overwritten_or_deleted_files", RootType: "object", Writable: []string{"archive_path"}}, {Name: "auto_recrypt", Value: "auto_recrypt", RootType: "object", Writable: []string{"decrypt_gpg_key_ids", "encrypt_gpg_key_ids", "decrypt_gpg_key_partner_id", "encrypt_gpg_key_partner_id", "ignore_mdc_error", "signing_key_id", "armor"}, ValueTypes: map[string]string{"decrypt_gpg_key_ids": "list", "decrypt_gpg_key_ids[]": "integer", "encrypt_gpg_key_ids": "list", "encrypt_gpg_key_ids[]": "integer", "decrypt_gpg_key_partner_id": "integer", "encrypt_gpg_key_partner_id": "integer", "ignore_mdc_error": "boolean", "signing_key_id": "integer", "armor": "boolean"}}, {Name: "metadata_category", Value: "metadata_category", RootType: "object", Writable: []string{"metadata_category_id"}, ValueTypes: map[string]string{"metadata_category_id": "integer"}}, {Name: "auto_unzip", Value: "auto_unzip", RootType: "object", Writable: []string{"destination_path", "path_time_zone"}}, {Name: "remote_server_metadata_index", Value: "remote_server_metadata_index", RootType: "object", Writable: []string{"interval_minutes"}, ValueTypes: map[string]string{"interval_minutes": "integer"}}, {Name: "malware_scanning", Value: "malware_scanning", RootType: "object"}})
		resp.Diagnostics.Append(diags...)
		paramsBehaviorUpdate["value"] = updateValue
	}
	if !config.DisableParentFolderBehavior.IsNull() && !config.DisableParentFolderBehavior.IsUnknown() {
		paramsBehaviorUpdate["disable_parent_folder_behavior"] = config.DisableParentFolderBehavior.ValueBool()
	}
	if !config.Recursive.IsNull() && !config.Recursive.IsUnknown() {
		paramsBehaviorUpdate["recursive"] = config.Recursive.ValueBool()
	}
	if !config.Name.IsNull() && !config.Name.IsUnknown() {
		paramsBehaviorUpdate["name"] = config.Name.ValueString()
	}
	if !config.Description.IsNull() && !config.Description.IsUnknown() {
		paramsBehaviorUpdate["description"] = config.Description.ValueString()
	}

	if resp.Diagnostics.HasError() {
		return
	}

	behavior, err := r.client.UpdateWithMap(paramsBehaviorUpdate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Files Behavior",
			"Could not update behavior, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, behavior, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *behaviorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state behaviorResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsBehaviorDelete := files_sdk.BehaviorDeleteParams{}
	paramsBehaviorDelete.Id = state.Id.ValueInt64()

	err := r.client.Delete(paramsBehaviorDelete, files_sdk.WithContext(ctx))
	if err != nil && !files_sdk.IsNotExist(err) {
		resp.Diagnostics.AddError(
			"Error Deleting Files Behavior",
			"Could not delete behavior id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
	}
}

func (r *behaviorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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

func (r *behaviorResource) populateResourceModel(ctx context.Context, behavior files_sdk.Behavior, state *behaviorResourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(behavior.Id)
	state.Path = types.StringValue(behavior.Path)
	state.AttachmentUrl = types.StringValue(behavior.AttachmentUrl)
	state.Behavior = types.StringValue(behavior.Behavior)
	state.Name = types.StringValue(behavior.Name)
	state.Description = types.StringValue(behavior.Description)
	state.Value, propDiags = lib.APIToDynamicSiblingDiscriminator(ctx, path.Root("value"), behavior.Value, behavior.Behavior, []lib.JSONSchemaVariant{{Name: "webhook", Value: "webhook", RootType: "object", Writable: []string{"urls", "method", "triggers", "triggering_filenames", "exclude_filenames", "encoding", "headers", "body", "verification_token", "file_form_field", "file_as_body", "use_dedicated_ips"}, LegacyProperty: "urls", LegacyList: true, ValueTypes: map[string]string{"urls": "list", "triggers": "list", "triggering_filenames": "list", "exclude_filenames": "list", "file_as_body": "boolean", "use_dedicated_ips": "boolean"}}, {Name: "file_expiration", Value: "file_expiration", RootType: "object", Writable: []string{"days_to_retain", "delete_empty_folders"}, LegacyProperty: "days_to_retain", ValueTypes: map[string]string{"days_to_retain": "integer", "delete_empty_folders": "boolean"}}, {Name: "auto_encrypt", Value: "auto_encrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "signing_key_id", "suffix", "armor", "gpg_key_partner_id"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "signing_key_id": "integer", "armor": "boolean", "gpg_key_partner_id": "integer"}}, {Name: "lock_subfolders", Value: "lock_subfolders", RootType: "object", Writable: []string{"level"}}, {Name: "storage_region", Value: "storage_region", RootType: "string"}, {Name: "serve_publicly", Value: "serve_publicly", RootType: "object", Writable: []string{"key", "show_index", "force_download", "sandbox_html", "custom_domain_only", "username", "password", "cors_enabled", "cors_allowed_origins", "require_site_authentication"}, WriteOnly: []string{"password"}, ValueTypes: map[string]string{"show_index": "boolean", "force_download": "boolean", "sandbox_html": "boolean", "custom_domain_only": "boolean", "cors_enabled": "boolean", "cors_allowed_origins": "list", "require_site_authentication": "boolean"}}, {Name: "create_user_folders", Value: "create_user_folders", RootType: "object", Writable: []string{"permission", "additional_permission", "existing_users", "group_id", "new_folder_name", "subfolders"}, ValueTypes: map[string]string{"existing_users": "boolean", "group_id": "integer", "subfolders": "list"}}, {Name: "inbox", Value: "inbox", RootType: "object", Writable: []string{"key", "dont_separate_submissions_by_folder", "dont_separate_submissions_by_folder_for_inbound_email", "dont_allow_folders_in_uploads", "require_inbox_recipient", "show_on_login_page", "clickwrap_id", "form_field_set_id", "title", "description", "help_text", "require_registration", "password", "path_template", "path_template_time_zone", "enable_inbound_email_address", "notify_senders_on_successful_uploads_via_email", "notify_senders_on_successful_uploads_via_web", "allow_whitelisting", "whitelist", "disable_web_upload", "capture_email_body_filename", "capture_email_body_html_filename", "capture_email_raw_filename", "requested_upload_slots"}, WriteOnly: []string{"password", "enable_inbound_email_address"}, ValueTypes: map[string]string{"dont_separate_submissions_by_folder": "boolean", "dont_separate_submissions_by_folder_for_inbound_email": "boolean", "dont_allow_folders_in_uploads": "boolean", "require_inbox_recipient": "boolean", "show_on_login_page": "boolean", "clickwrap_id": "integer", "form_field_set_id": "integer", "require_registration": "boolean", "enable_inbound_email_address": "boolean", "notify_senders_on_successful_uploads_via_email": "boolean", "notify_senders_on_successful_uploads_via_web": "boolean", "allow_whitelisting": "boolean", "disable_web_upload": "boolean", "requested_upload_slots": "list", "requested_upload_slots[]": "object"}}, {Name: "limit_file_extensions", Value: "limit_file_extensions", RootType: "object", Writable: []string{"extensions", "mode"}, ValueTypes: map[string]string{"extensions": "list"}}, {Name: "limit_file_regex", Value: "limit_file_regex", RootType: "array", ValueTypes: map[string]string{"": "list"}}, {Name: "amazon_sns", Value: "amazon_sns", RootType: "object", Writable: []string{"arns", "triggers", "aws_credentials", "body"}, WriteOnly: []string{"aws_credentials.secret_access_key"}, ValueTypes: map[string]string{"arns": "list", "triggers": "list", "aws_credentials": "object"}}, {Name: "watermark", Value: "watermark", RootType: "object", Writable: []string{"gravity", "max_height_or_width", "transparency", "dynamic_text"}, ValueTypes: map[string]string{"max_height_or_width": "integer", "transparency": "integer"}}, {Name: "remote_server_mount", Value: "remote_server_mount", RootType: "object", Writable: []string{"remote_server_id", "remote_path"}, ValueTypes: map[string]string{"remote_server_id": "integer"}}, {Name: "slack_webhook", Value: "slack_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "username", "channel", "icon_emoji", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "auto_decrypt", Value: "auto_decrypt", RootType: "object", Writable: []string{"gpg_key_id", "gpg_key_ids", "algorithm", "suffix", "suffixes", "ignore_mdc_error", "gpg_key_partner_id", "use_all_private_keys"}, ValueTypes: map[string]string{"gpg_key_id": "integer", "gpg_key_ids": "list", "gpg_key_ids[]": "integer", "suffixes": "list", "ignore_mdc_error": "boolean", "gpg_key_partner_id": "integer", "use_all_private_keys": "boolean"}}, {Name: "override_upload_filename", Value: "override_upload_filename", RootType: "object", Writable: []string{"filename_override_pattern", "filename_replace_from", "filename_replace_to", "filename_regex_replace_from", "filename_regex_replace_to", "time_zone"}}, {Name: "permission_fence", Value: "permission_fence", RootType: "object", Writable: []string{"fenced_permissions"}}, {Name: "limit_filename_length", Value: "limit_filename_length", RootType: "object", Writable: []string{"max_length", "shorten"}, ValueTypes: map[string]string{"max_length": "integer", "shorten": "boolean"}}, {Name: "organize_files_into_subfolders", Value: "organize_files_into_subfolders", RootType: "object", Writable: []string{"subfolder_name_type", "regex", "strftime_format", "time_zone", "apply_behavior"}, WriteOnly: []string{"apply_behavior"}, ValueTypes: map[string]string{"apply_behavior": "boolean"}}, {Name: "teams_webhook", Value: "teams_webhook", RootType: "object", Writable: []string{"delivery_mode", "summary_delay", "url", "triggers"}, ValueTypes: map[string]string{"summary_delay": "integer", "triggers": "list"}}, {Name: "google_pub_sub", Value: "google_pub_sub", RootType: "object", Writable: []string{"projects_topics", "triggers", "google_credentials", "body"}, WriteOnly: []string{"google_credentials.private_key"}, ValueTypes: map[string]string{"projects_topics": "list", "projects_topics[]": "object", "triggers": "list", "google_credentials": "object"}}, {Name: "archive_overwritten_or_deleted_files", Value: "archive_overwritten_or_deleted_files", RootType: "object", Writable: []string{"archive_path"}}, {Name: "auto_recrypt", Value: "auto_recrypt", RootType: "object", Writable: []string{"decrypt_gpg_key_ids", "encrypt_gpg_key_ids", "decrypt_gpg_key_partner_id", "encrypt_gpg_key_partner_id", "ignore_mdc_error", "signing_key_id", "armor"}, ValueTypes: map[string]string{"decrypt_gpg_key_ids": "list", "decrypt_gpg_key_ids[]": "integer", "encrypt_gpg_key_ids": "list", "encrypt_gpg_key_ids[]": "integer", "decrypt_gpg_key_partner_id": "integer", "encrypt_gpg_key_partner_id": "integer", "ignore_mdc_error": "boolean", "signing_key_id": "integer", "armor": "boolean"}}, {Name: "metadata_category", Value: "metadata_category", RootType: "object", Writable: []string{"metadata_category_id"}, ValueTypes: map[string]string{"metadata_category_id": "integer"}}, {Name: "auto_unzip", Value: "auto_unzip", RootType: "object", Writable: []string{"destination_path", "path_time_zone"}}, {Name: "remote_server_metadata_index", Value: "remote_server_metadata_index", RootType: "object", Writable: []string{"interval_minutes"}, ValueTypes: map[string]string{"interval_minutes": "integer"}}, {Name: "malware_scanning", Value: "malware_scanning", RootType: "object"}}, state.Value)
	diags.Append(propDiags...)
	state.PublicHostingUrl = types.StringValue(behavior.PublicHostingUrl)
	state.DisableParentFolderBehavior = types.BoolPointerValue(behavior.DisableParentFolderBehavior)
	state.Recursive = types.BoolPointerValue(behavior.Recursive)
	state.Inherited = types.BoolPointerValue(behavior.Inherited)
	state.Managed = types.BoolPointerValue(behavior.Managed)
	state.RootBehaviorSiteAdminOnly = types.BoolPointerValue(behavior.RootBehaviorSiteAdminOnly)

	return
}
