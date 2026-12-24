package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	files_sdk "github.com/Files-com/files-sdk-go/v3"
	automation "github.com/Files-com/files-sdk-go/v3/automation"
	"github.com/Files-com/terraform-provider-files/lib"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/dynamicplanmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/objectplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                 = &automationResource{}
	_ resource.ResourceWithConfigure    = &automationResource{}
	_ resource.ResourceWithImportState  = &automationResource{}
	_ resource.ResourceWithUpgradeState = &automationResource{}
	_ resource.ResourceWithModifyPlan   = &automationResource{}
)

func NewAutomationResource() resource.Resource {
	return &automationResource{}
}

type automationResource struct {
	client *automation.Client
}

type automationResourceModel struct {
	Automation                       types.String  `tfsdk:"automation"`
	WorkspaceId                      types.Int64   `tfsdk:"workspace_id"`
	AlwaysSerializeJobs              types.Bool    `tfsdk:"always_serialize_jobs"`
	AlwaysOverwriteSizeMatchingFiles types.Bool    `tfsdk:"always_overwrite_size_matching_files"`
	Description                      types.String  `tfsdk:"description"`
	Definition                       types.Object  `tfsdk:"definition"`
	DestinationReplaceFrom           types.String  `tfsdk:"destination_replace_from"`
	DestinationReplaceTo             types.String  `tfsdk:"destination_replace_to"`
	Destinations                     types.List    `tfsdk:"destinations"`
	Disabled                         types.Bool    `tfsdk:"disabled"`
	ExcludePattern                   types.String  `tfsdk:"exclude_pattern"`
	ImportUrls                       types.Dynamic `tfsdk:"import_urls"`
	FlattenDestinationStructure      types.Bool    `tfsdk:"flatten_destination_structure"`
	GroupIds                         types.List    `tfsdk:"group_ids"`
	IgnoreLockedFolders              types.Bool    `tfsdk:"ignore_locked_folders"`
	Interval                         types.String  `tfsdk:"interval"`
	LegacyFolderMatching             types.Bool    `tfsdk:"legacy_folder_matching"`
	Name                             types.String  `tfsdk:"name"`
	OverwriteFiles                   types.Bool    `tfsdk:"overwrite_files"`
	Path                             types.String  `tfsdk:"path"`
	PathTimeZone                     types.String  `tfsdk:"path_time_zone"`
	RecurringDay                     types.Int64   `tfsdk:"recurring_day"`
	RecurringDays                    types.List    `tfsdk:"recurring_days"`
	ScheduleId                       types.Int64   `tfsdk:"schedule_id"`
	RetryOnFailureIntervalInMinutes  types.Int64   `tfsdk:"retry_on_failure_interval_in_minutes"`
	RetryOnFailureNumberOfAttempts   types.Int64   `tfsdk:"retry_on_failure_number_of_attempts"`
	ScheduleDaysOfWeek               types.List    `tfsdk:"schedule_days_of_week"`
	ScheduleIntervalMinutes          types.Int64   `tfsdk:"schedule_interval_minutes"`
	ScheduleTimesOfDay               types.List    `tfsdk:"schedule_times_of_day"`
	ScheduleTimeZone                 types.String  `tfsdk:"schedule_time_zone"`
	Source                           types.String  `tfsdk:"source"`
	SharedTriggerUserIds             types.List    `tfsdk:"shared_trigger_user_ids"`
	SharedTriggerGroupIds            types.List    `tfsdk:"shared_trigger_group_ids"`
	SharedTriggerPartnerIds          types.List    `tfsdk:"shared_trigger_partner_ids"`
	SyncIds                          types.List    `tfsdk:"sync_ids"`
	TriggerActions                   types.List    `tfsdk:"trigger_actions"`
	Trigger                          types.String  `tfsdk:"trigger"`
	UserIds                          types.List    `tfsdk:"user_ids"`
	Value                            types.Dynamic `tfsdk:"value"`
	HolidayRegion                    types.String  `tfsdk:"holiday_region"`
	Id                               types.Int64   `tfsdk:"id"`
	ConvertedAutomationId            types.Int64   `tfsdk:"converted_automation_id"`
	Deleted                          types.Bool    `tfsdk:"deleted"`
	ApplicationActions               types.Dynamic `tfsdk:"application_actions"`
	InboundEmailAddress              types.String  `tfsdk:"inbound_email_address"`
	LastModifiedAt                   types.String  `tfsdk:"last_modified_at"`
	OriginalAutomationId             types.Int64   `tfsdk:"original_automation_id"`
	Version                          types.Int64   `tfsdk:"version"`
	Schedule                         types.Dynamic `tfsdk:"schedule"`
	HumanReadableSchedule            types.String  `tfsdk:"human_readable_schedule"`
	UserId                           types.Int64   `tfsdk:"user_id"`
	WebhookUrl                       types.String  `tfsdk:"webhook_url"`
}

func (r *automationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	r.client = &automation.Client{Config: sdk_config}
}

func (r *automationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_automation"
}

func (r *automationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = r.resourceSchema()
}

func (r *automationResource) resourceSchema() schema.Schema {
	return schema.Schema{
		Description: "An Automation is an automated process of controlling workflows on your Files.com site.\n\nAutomations are different from Behaviors because Behaviors are associated with a current folder, while Automations apply across your entire site.\n\nAutomations are never removed when folders are removed, while Behaviors are removed when the associated folder is removed.\n\n## Path Matching\n\nThe `path` attribute specifies which folders this automation applies to.\nIt gets combined with the `source` attribute to determine which files are actually affected by the automation.\nNote that the `path` attribute supports globs, and only refers to _folders_.\nIt's the `source` attribute, which also supports globs, combined with the `path` attribute that determines which files are affected, and automations only operate on the files themselves.\nAdditionally, paths in Automations can refer to folders which don't yet exist.\n\n### Path Globs\n\nAlthough Automations may have a `path` specified, it can be a glob (which includes wildcards), which affects multiple folders.\n\n`*` matches any folder at that level of the path, but not subfolders.  For example, `path/to/*` matches `path/to/folder1` and `path/to/folder2`, but not `path/to/folder1/subfolder`.\n\n`**` matches subfolders recursively.  For example, `path/to/**` matches `path/to/folder1`, `path/to/folder1/subfolder`, `path/to/folder2`, `path/to/folder2/subfolder`, etc.\n\n`?` matches any one character.\n\nUse square brackets `[]` to match any character from a set. This works like a regular expression, including negation using `^`.\n\nCurly brackets `{}` can be used to denote parts of a pattern which will accept a number of alternatives, separated by commas `,`.\nThese alternatives can either be literal text or include special characters including nested curly brackets.\nFor example `{Mon,Tue,Wed,Thu,Fri}` would match abbreviated weekdays, and `202{3-{0[7-9],1?},4-0[1-6]}-*` would match dates from `2023-07-01` through `2024-06-30`.\n\nTo match any of the special characters literally, precede it with a backslash and enclose that pair with square brackets. For example to match a literal `?`, use `[\\?]`.\n\nGlobs are supported on `path`, `source`, and `exclude_pattern` fields. Globs are not supported on remote paths of any kind or for any field.\n\nBy default, Copy and Move automations that use globs will implicitly replicate matched folder structures at the destination.  If you want to flatten the folder structure, set `flatten_destination_structure` to `true`.\n\n## Automation Triggers\n\nAutomations can be triggered in the following ways:\n\n* `custom_schedule` : The automation will run according to either the reusable Site-level Schedule selected by `schedule_id` or its own custom schedule fields for `days_of_week` (0-based) and `times_of_day`. A time zone may be specified via `time_zone` in Rails TimeZone name format.\n* `daily` : The automation will run in a picked `interval`. You can specify `recurring_day` or `recurring_days` to select one or more day numbers inside the interval.\n* `webhook` : the automation will run when a request is sent to the corresponding webhook URL.\n* `action` : The automation will run when a specific action happens, e.g. a file is created or downloaded.\n\nFuture enhancements will allow Automations to be triggered by an incoming email, or by other services.\n\nCurrently, all Automation types support all triggers, with the following exceptions: `Create Folder` and  `Run Remote Server Sync` are not supported by the `action` trigger.\n\nAutomations can be triggered manually if trigger is not set to `action`.\n\n## Destinations\n\nThe `destinations` parameter is a list of paths where files will be copied, moved, or created. It may include formatting parameters to dynamically determine the destination at runtime.\n\n### Relative vs. Absolute Paths\n\nIn order to specify a relative path, it must start with either `./` or `../`. All other paths are considered absolute. In general, leading slashes should never be used on Files.com paths, including here. Paths are interpreted as absolute in all contexts, even without a leading slash.\n\n### Files vs. Folders\n\nIf the destination path ends with a `/`, the filename from the source path will be preserved and put into the folder of this name.  If the destination path does not end with a `/`, it will be interpreted as a filename and will override the source file's filename entirely.\n\n### Formatting Parameters\n\n**Action-Triggered Automations**\n\n* `%tf` : The name of the file that triggered the automation.\n* `%tp` : The path of the file that triggered the automation.\n* `%td` : The directory of the file that triggered the automation.\n* `%tb` : The name of the file (without extension) that triggered the automation.\n* `%te` : The extension of the file that triggered the automation.\n\nFor example, if the triggering file is at `path/to/file.txt`, then the automation destination `path/to/dest/incoming-%tf` will result in the actual destination being `path/to/dest/incoming-file.txt`.\n\n**Parent Folders**\n\nTo reference the parent folder of a source file, use `%p1`, `%p2`, `%p3`, etc. for the first, second, third, etc. parent folder, respectively.\n\nTo reference path components from the root downward, use `%P1`, `%P2`, `%P3`, etc. for the first, second, third, etc. path component, respectively.\n\nFor example, if the source file is at `accounts/file.txt`, then the automation destination `path/to/dest/%p1/some_file_name.txt` will result in the actual destination being `path/to/dest/accounts/some_file_name.txt`.\n\nIf the source file is at `partner/app/team/inbound/file.txt`, then the automation destination `path/to/dest/%P1/%P3/%P4/file.txt` will result in the actual destination being `path/to/dest/partner/team/inbound/file.txt`.\n\n**Source File Name**\n\nTo reference the name of the source file being processed, use the following tokens:\n\n* `%Ff` : The name of the source file, with extension.\n* `%Fb` : The name of the source file, without extension.\n* `%Fe` : The extension of the source file.\n* `%Fl` : The name of the source file, with extension, converted to lowercase.\n* `%Fn` : The name of the source file, without non-alphanumeric characters, with extension.\n* `%Fp` : The name of the source file, with extension, spaces removed, lowercase, non-ASCII normalized.\n\nFor example, if the source file is `Daily Report.xlsx` and the destination is `archive/%Y-%m-%d/%Fb.xlsx`, the resolved destination will be `archive/2024-01-15/Daily Report.xlsx`.\n\n**Dates and Times**\n\n* `%Y`  : The current year (4 digits)\n* `%m`  : The current month (2 digits)\n* `%B`  : The current month (full name)\n* `%d`  : The current day (2 digits)\n* `%H`  : The current hour (2 digits, 24-hour clock)\n* `%M`  : The current minute (2 digits)\n* `%S`  : The current second (2 digits)\n* `%z`  : UTC Time Zone (e.g. -0900)\n\nFor example, if the current date is June 23, 2023 and the source file is named `daily_sales.csv`, then the following automation destination `path/to/dest/%Y/%m/%d/` will result in the actual destination being `path/to/dest/2023/06/23/daily_sales.csv`.\n\n### Replacing Text\n\nTo replace text in the source filename, use the `destination_replace_from` and `destination_replace_to` parameters. This will perform a simple text replacement on the source filename before inserting it into the destination path.\n\nFor example, if the `destination_replace_from` is `incoming` and the `destination_replace_to` is `outgoing`, then `path/to/incoming.txt` will translate to `path/to/outgoing.txt`.\n\n\n## Automation Types\n\nThere are several types of automations:  Create Folder, Copy File, Move File, Delete File and, Run Remote Server Sync.\n\n\n### Create Folder\n\nCreates the folder with named by `destinations` in the path named by `path`.\nDestination may include formatting parameters to insert the date/time into the destination name.\n\nExample Use case:  Our business files sales tax for each division in 11 states every quarter.\nI want to create the folders where those sales tax forms and data will be collected.\n\nI could create a Create Folder automation as follows:\n\n* Trigger: `daily`\n* Interval: `quarter_end`\n* Path: `AccountingAndTax/SalesTax/State/*/`\n* Destinations: `%Y/Quarter-ending-%m-%d`\n\nNote this assumes you have folders in `AccountingAndTax/SalesTax/State/` already created for each state, e.g. `AccountingAndTax/SalesTax/State/CA/`.\n\n\n### Delete File\n\nDeletes the file with path matching `source` (wildcards allowed) in the path named by `path`.\n\n\n### Copy File\n\nCopies files in the folder named by `path` to the path specified in `destinations`.\nThe automation will only fire on files matching the `source` (wildcards allowed). In the case of an action-triggered automation, it will only operate on the actual file that triggered the automation.\nIf the parameter `limit` exists, the automation will only copy the newest `limit` files in each matching folder.\n\n\n### Move File\n\nMoves files in the folder named by `path` to the path specified in `destinations`.\nThe automation will only fire on files matching the `source` (wildcards allowed). In the case of an action-triggered automation, it will only operate on the actual file that triggered the automation.\nIf the parameter `limit` exists, the automation will only move the newest `limit` files in each matching folder.\nNote that for a move with multiple destinations, all but one destination is treated as a copy.\n\n\n### Run Remote Server Sync\n\nThe Run Remote Server Sync automation runs the remote server syncs specified by the `sync_ids`.\n\nTypically when this automation is used, the remote server syncs in question are set to the manual\nscheduling mode (`manual` to `true` via the API) to disable the built in sync scheduler.\n\n\n### Import File\n\nRetrieves files from one or more URLs and saves the results under the path specified in `destinations`.\n\nThe URLs to retrieve are specified as a JSON array in the `import_urls` property.\n\n```json\n[\n  {\n    \"name\": \"response.json\",\n    \"url\": \"https://example.com/api\",\n    \"method\": \"post\",\n    \"headers\": {\n      \"Content-Type\": \"application/json\"\n    },\n    \"content\": { \"trigger-file\": \"%tp\" }\n  }\n]\n```\n\nThe recognized keys are:\n\n* `name`: The file name which will be used to save the returned content. Required. `%` tokens will be replaced as described under Formatting Parameters.\n* `url`: The URL which will be requested. Required.\n* `method`: The HTTP method to be used for the request. May be either `get` or `post` (case insensitive). Defaults to `get`.\n* `headers`: Optional headers to be included in the request. `%` tokens in the values will be replaced as described under Formatting Parameters.\n* `content`: Optional body to send for POST request. If supplied as a string, `%` tokens will be expanded. If supplied as a JSON Object, `%` tokens will be expanded for top-level values. Other JSON types will be sent as-is.\n\n\n### Help us build the future of Automations\n\nDo you have an idea for something that would work well as a Files.com Automation?  Let us know!\nWe are actively improving the types of automations offered on our platform.\n\n\n## Retrying Failures\n\nAutomations will automatically retry individual action steps up to 3 times, with pauses between retries that increase from 15 seconds to 1 minute.  If individual action steps fail after our 3rd attempt, that action will fail.  If every action step in an Automation Run fails, that automation run will move to a `failure` status.  If at least one step succeeds and one step fails, that automation run will move to a `partial_failure` status.\n\nAutomation Runs can be retried automatically when they enter a `failure` or `partial_failure` status as described above.  A retry will re-run the automation from scratch, including the \"planning\" phase, which expands globs (wildcards) and identifies which files to transfer or skip.\n\nRetrying of entire Automation Runs must be explicitly enabled by setting the `retry_on_failure_interval_in_minutes` and `retry_on_failure_number_of_attempts` values on the Automation.",
		Attributes: map[string]schema.Attribute{
			"automation": schema.StringAttribute{
				Description: "Automation type",
				Required:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("create_folder", "delete_file", "copy_file", "move_file", "as2_send", "run_sync", "import_file", "v2"),
				},
			},
			"workspace_id": schema.Int64Attribute{
				Description: "Workspace ID",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
					int64planmodifier.RequiresReplace(),
				},
			},
			"always_serialize_jobs": schema.BoolAttribute{
				Description: "Ordinarily, we will allow automation runs to run in parallel for non-scheduled automations. If this flag is `true` we will force automation runs to be serialized (run one at a time, one after another). This can resolve some issues with race conditions on remote systems at the cost of some performance.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"always_overwrite_size_matching_files": schema.BoolAttribute{
				Description: "Ordinarily, files with identical size in the source and destination will be skipped from copy operations to prevent wasted transfer.  If this flag is `true` we will overwrite the destination file always.  Note that this may cause large amounts of wasted transfer usage.  This setting has no effect unless `overwrite_files` is also set to `true`.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"description": schema.StringAttribute{
				Description: "Description for the this Automation.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"definition": schema.SingleNestedAttribute{
				Description: "Automation v2 graph definition.",
				Computed:    true,
				Optional:    true,
				Attributes: map[string]schema.Attribute{
					"schema_version": schema.Int64Attribute{
						Description: "Automation definition schema version.",
						Required:    true,
						Validators:  []validator.Int64{int64validator.OneOf(1)},
					},
					"nodes": schema.ListNestedAttribute{
						Description: "Flat list of nodes. Every node requires a unique id and a type, accepts the node-specific config fields documented below, and action or control-flow nodes may set return to true to include their output in the Automation result.",
						Required:    true,
						NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
							"trigger_scheduled": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"interval": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("week", "month", "quarter", "year", "day", "week_end", "month_end", "quarter_end", "year_end")},
											},
											"recurring_day": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.Between(1, 366)},
											},
											"recurring_days": schema.ListAttribute{
												Optional:    true,
												ElementType: types.Int64Type,
											},
											"schedule_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"schedule_days_of_week": schema.ListAttribute{
												Optional:    true,
												ElementType: types.Int64Type,
											},
											"schedule_interval_minutes": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.Between(1, 59)},
											},
											"schedule_times_of_day": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"schedule_time_zone": schema.StringAttribute{
												Optional: true,
											},
											"holiday_region": schema.StringAttribute{
												Optional: true,
											},
											"path": schema.StringAttribute{
												Optional: true,
											},
											"source": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"limit": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"path_time_zone": schema.StringAttribute{
												Optional: true,
											},
										},
									},
								},
							},
							"trigger_manual": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"path": schema.StringAttribute{
												Optional: true,
											},
											"source": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"limit": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"path_time_zone": schema.StringAttribute{
												Optional: true,
											},
										},
									},
								},
							},
							"trigger_shared": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"form_field_set_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
										},
									},
								},
							},
							"trigger_action": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"kind": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("file", "data")},
											},
											"trigger_actions": schema.ListAttribute{
												Required:    true,
												ElementType: types.StringType,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"path": schema.StringAttribute{
												Optional: true,
											},
											"source": schema.StringAttribute{
												Optional: true,
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"path_time_zone": schema.StringAttribute{
												Optional: true,
											},
										},
									},
								},
							},
							"trigger_folder_creation": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"path": schema.StringAttribute{
												Optional: true,
											},
											"source": schema.StringAttribute{
												Optional: true,
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"path_time_zone": schema.StringAttribute{
												Optional: true,
											},
										},
									},
								},
							},
							"trigger_webhook": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"path": schema.StringAttribute{
												Optional: true,
											},
											"source": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"limit": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"path_time_zone": schema.StringAttribute{
												Optional: true,
											},
											"upload_file": schema.BoolAttribute{
												Optional: true,
											},
											"destination": schema.StringAttribute{
												Optional: true,
											},
											"bearer_token_sha256": schema.StringAttribute{
												Optional: true,
											},
											"allowed_ips": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
										},
									},
								},
							},
							"trigger_email": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"allowed_senders": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"save_body": schema.BoolAttribute{
												Optional: true,
											},
											"save_html_body": schema.BoolAttribute{
												Optional: true,
											},
											"save_raw_message": schema.BoolAttribute{
												Optional: true,
											},
											"source": schema.StringAttribute{
												Optional: true,
											},
											"limit": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"path_time_zone": schema.StringAttribute{
												Optional: true,
											},
										},
									},
								},
							},
							"create_folder": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"destinations": schema.ListAttribute{
												Description: "One or more destination path templates.",
												Required:    true,
												ElementType: types.StringType,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"create_user": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"username": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"email": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"name": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"company": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"notes": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"create_group": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"name": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"notes": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"add_user_to_group": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"user_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"user_id_expression": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"group_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"group_id_expression": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"create_permission": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"folder_path": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"user_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"user_id_expression": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"group_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"group_id_expression": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"permission": schema.StringAttribute{
												Required:   true,
												Validators: []validator.String{stringvalidator.OneOf("readonly", "writeonly", "list", "history", "previewonly", "bundle", "full", "admin")},
											},
											"recursive": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"create_share_link": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"description": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"internal_name": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"note": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"permissions": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("read", "preview_only")},
											},
											"expires_at": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"expires_in_minutes": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.Between(1, 143998560)},
											},
											"start_access_on_date": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"max_uses": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"password_secret_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"clickwrap_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"require_registration": schema.BoolAttribute{
												Optional: true,
											},
											"require_share_recipient": schema.BoolAttribute{
												Optional: true,
											},
											"send_one_time_password_to_recipient_at_registration": schema.BoolAttribute{
												Optional: true,
											},
											"recipients": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"recipients_expression": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"recipient_note": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"copy_file": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"destinations": schema.ListAttribute{
												Description: "One or more destination path templates.",
												Optional:    true,
												ElementType: types.StringType,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"destination_replace_from": schema.StringAttribute{
												Optional: true,
											},
											"destination_replace_to": schema.StringAttribute{
												Optional: true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"always_overwrite_size_matching_files": schema.BoolAttribute{
												Optional: true,
											},
											"flatten_destination_structure": schema.BoolAttribute{
												Optional: true,
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"ignore_locked_folders": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"move_file": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"destinations": schema.ListAttribute{
												Description: "One or more destination path templates.",
												Optional:    true,
												ElementType: types.StringType,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"destination_replace_from": schema.StringAttribute{
												Optional: true,
											},
											"destination_replace_to": schema.StringAttribute{
												Optional: true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"rename_on_conflict": schema.BoolAttribute{
												Optional: true,
											},
											"flatten_destination_structure": schema.BoolAttribute{
												Optional: true,
											},
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"ignore_locked_folders": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"delete_file": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"exclude_pattern": schema.StringAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"import_file": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"url": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"destinations": schema.ListAttribute{
												Description: "One or more destination path templates.",
												Optional:    true,
												ElementType: types.StringType,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"method": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("get", "post")},
											},
											"headers": schema.MapAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"content": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"import_into_database": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"database_destination_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"rows": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"run_sync": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"sync_ids": schema.ListAttribute{
												Required:    true,
												ElementType: types.Int64Type,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"as2_send": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"as2_station_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"as2_partner_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"as2_subject": schema.StringAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"send_email": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"from": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"to": schema.ListAttribute{
												Required:    true,
												ElementType: types.StringType,
												Validators:  []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"cc": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"bcc": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"subject": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"body": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"attachments": schema.ListAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"send_chat_message": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"provider": schema.StringAttribute{
												Required:   true,
												Validators: []validator.String{stringvalidator.OneOf("slack", "teams")},
											},
											"webhook_url_secret_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"message": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"channel": schema.StringAttribute{
												Optional: true,
											},
											"username": schema.StringAttribute{
												Optional: true,
											},
											"icon_emoji": schema.StringAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"send_webhook": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"url": schema.StringAttribute{
												Optional: true,
											},
											"url_secret_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"headers_secret_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"signing_secret_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"payload": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"use_dedicated_ips": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"http_request": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"method": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("get", "post", "put", "patch", "delete", "head", "options")},
											},
											"url": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"query": schema.MapAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"headers": schema.MapAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"body": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"auth_secret_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"application_action": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"application_key": schema.StringAttribute{
												Required: true,
											},
											"action_key": schema.StringAttribute{
												Required: true,
											},
											"fingerprint": schema.StringAttribute{
												Required: true,
											},
											"connection_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"mappings": schema.MapNestedAttribute{
												Description: "Mappings keyed by field key from the application actions list.",
												Required:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"literal": schema.StringAttribute{
														Description: "Any JSON value, written with jsonencode().",
														CustomType:  lib.JSONTextType,
														Optional:    true,
													},
													"expression": schema.StringAttribute{
														Description: "A bare Files TransformScript expression, no braces.",
														Optional:    true,
													},
												},
													Validators: []validator.Object{lib.ExactlyOneOfAttributes("literal", "expression")},
												},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"publish_amazon_sns": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"arn": schema.StringAttribute{
												Required: true,
											},
											"message_group_id": schema.StringAttribute{
												Optional: true,
											},
											"aws_credentials_secret_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"payload": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"publish_amazon_sqs": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"arn": schema.StringAttribute{
												Required: true,
											},
											"message_group_id": schema.StringAttribute{
												Optional: true,
											},
											"aws_credentials_secret_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"payload": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"publish_google_pubsub": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"project_id": schema.StringAttribute{
												Required: true,
											},
											"topic_id": schema.StringAttribute{
												Required: true,
											},
											"google_credentials_secret_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"payload": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"publish_azure_service_bus": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"namespace": schema.StringAttribute{
												Required: true,
											},
											"entity_path": schema.StringAttribute{
												Required: true,
											},
											"azure_credentials_secret_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"payload": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"agent_compute": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"remote_server_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"command": schema.StringAttribute{
												Required: true,
											},
											"arguments": schema.MapAttribute{
												Optional:    true,
												ElementType: types.StringType,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"set_metadata": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"metadata": schema.MapAttribute{
												Required:    true,
												ElementType: types.StringType,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"extract": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"include_metadata": schema.BoolAttribute{
												Optional: true,
											},
											"include_content": schema.BoolAttribute{
												Optional: true,
											},
											"content_mode": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("main", "all")},
											},
											"max_chars": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"max_pages": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"ai": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"model": schema.StringAttribute{
												Required:   true,
												Validators: []validator.String{stringvalidator.OneOf("claude-opus-5-5", "gpt-6.1-sol")},
											},
											"input_script": schema.StringAttribute{
												Required: true,
											},
											"prompt": schema.StringAttribute{
												Required: true,
											},
											"output_schema": schema.SingleNestedAttribute{
												Description: "JSON Schema shared by all offered AI models. Use objects with all properties required and additionalProperties false, arrays, scalar types, nullable types, scalar enums, anyOf, and nonrecursive local $defs references. Other keywords are rejected when saving.",
												Required:    true,
												Attributes:  map[string]schema.Attribute{},
											},
											"output_script": schema.StringAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"form_filler": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"template_file": schema.StringAttribute{
												Required: true,
											},
											"mapping_script": schema.StringAttribute{
												Optional: true,
											},
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"flatten_pdf": schema.BoolAttribute{
												Optional: true,
											},
											"shrink_pdf_text": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"document_convert": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"target_format": schema.StringAttribute{
												Required:   true,
												Validators: []validator.String{stringvalidator.OneOf("docx", "pdf", "rtf", "txt", "csv", "xlsx", "pptx")},
											},
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"image_convert": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"target_format": schema.StringAttribute{
												Required:   true,
												Validators: []validator.String{stringvalidator.OneOf("jpg", "jpeg", "png", "webp", "gif", "tif", "tiff")},
											},
											"width": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"height": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"zip": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Required:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"archive_format": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("zip", "tar", "tar.gz", "tgz")},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"unzip": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"gpg_encrypt": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"gpg_key_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"gpg_decrypt": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"gpg_key_id": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"if": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"condition": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"switch": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"cases": schema.ListNestedAttribute{
												Description: "Switch cases. Each item contains a unique output name and the condition that sends items to it.",
												Required:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"name": schema.StringAttribute{
														Description: "Case-sensitive output name. Use 1-64 letters, numbers, underscores, or hyphens.",
														Required:    true,
													},
													"condition": schema.StringAttribute{
														Description: "A bare Files TransformScript expression, no braces.",
														Required:    true,
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"filter": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"kind": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("file", "data")},
											},
											"condition": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"for_each": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"list": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"join": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"join_type": schema.StringAttribute{
												Optional:   true,
												Validators: []validator.String{stringvalidator.OneOf("inner", "left", "outer")},
											},
											"left_key": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"right_key": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Required:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"aggregate": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"group_by": schema.StringAttribute{
												Description: "A bare Files TransformScript expression, no braces.",
												Optional:    true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"wait": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Optional:    true,
										Attributes: map[string]schema.Attribute{
											"delay_seconds": schema.Int64Attribute{
												Optional:   true,
												Validators: []validator.Int64{int64validator.Between(1, 300)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"transform": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"fts": schema.StringAttribute{
												Required: true,
											},
											"destination": schema.StringAttribute{
												Description: "A string value. Supports {{ fts }} interpolation, evaluated per item at execution time. In path fields, {{ fts }} supplies one file or folder name; {{{ fts }}} supplies a path fragment.",
												Optional:    true,
											},
											"overwrite_files": schema.BoolAttribute{
												Optional: true,
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
							"run_automation": schema.SingleNestedAttribute{
								Optional: true,
								Attributes: map[string]schema.Attribute{
									"id": schema.StringAttribute{
										Description: "Unique node ID within the graph.",
										Required:    true,
									},
									"config": schema.SingleNestedAttribute{
										Description: "Configuration fields for this node type.",
										Required:    true,
										Attributes: map[string]schema.Attribute{
											"automation_id": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"automation_version": schema.Int64Attribute{
												Required:   true,
												Validators: []validator.Int64{int64validator.AtLeast(1)},
											},
											"on_error": schema.ListNestedAttribute{
												Description: "Error handlers. Each item selects an error pattern and whether to continue or propagate it.",
												Optional:    true,
												NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
													"error": schema.StringAttribute{
														Description: "A typed error family (not-found, processing-failure, service-unavailable), family/specific-error, or * for all.",
														Required:    true,
													},
													"action": schema.StringAttribute{
														Required:   true,
														Validators: []validator.String{stringvalidator.OneOf("continue", "propagate")},
													},
												},
												},
												Validators: []validator.List{listvalidator.SizeAtLeast(1)},
											},
										},
									},
									"return": schema.BoolAttribute{
										Description: "Whether this node's output is included in the Automation result.",
										Optional:    true,
									},
								},
							},
						},
							Validators: []validator.Object{lib.ExactlyOneOfAttributes("trigger_scheduled", "trigger_manual", "trigger_shared", "trigger_action", "trigger_folder_creation", "trigger_webhook", "trigger_email", "create_folder", "create_user", "create_group", "add_user_to_group", "create_permission", "create_share_link", "copy_file", "move_file", "delete_file", "import_file", "import_into_database", "run_sync", "as2_send", "send_email", "send_chat_message", "send_webhook", "http_request", "application_action", "publish_amazon_sns", "publish_amazon_sqs", "publish_google_pubsub", "publish_azure_service_bus", "agent_compute", "set_metadata", "extract", "ai", "form_filler", "document_convert", "image_convert", "zip", "unzip", "gpg_encrypt", "gpg_decrypt", "if", "switch", "filter", "for_each", "join", "aggregate", "wait", "transform", "run_automation")},
						},
						Validators: []validator.List{listvalidator.SizeAtLeast(1), listvalidator.SizeAtMost(50)},
					},
					"edges": schema.ListNestedAttribute{
						Description: "Directed connections between nodes.",
						Required:    true,
						NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
							"from": schema.StringAttribute{
								Description: "Source node ID.",
								Required:    true,
							},
							"to": schema.StringAttribute{
								Description: "Destination node ID.",
								Required:    true,
							},
							"output": schema.StringAttribute{
								Description: "Named source output. Omit for the main output.",
								Optional:    true,
							},
							"input": schema.StringAttribute{
								Description: "Named destination input. Omit for the main input.",
								Optional:    true,
							},
						},
						},
					},
				},
				PlanModifiers: []planmodifier.Object{objectplanmodifier.UseStateForUnknown()},
			},
			"destination_replace_from": schema.StringAttribute{
				Description: "If set, this string in the destination path will be replaced with the value in `destination_replace_to`.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"destination_replace_to": schema.StringAttribute{
				Description: "If set, this string will replace the value `destination_replace_from` in the destination filename. You can use special patterns here.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"destinations": schema.ListAttribute{
				Description: "Destination Paths",
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"disabled": schema.BoolAttribute{
				Description: "If true, this automation will not run.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"exclude_pattern": schema.StringAttribute{
				Description: "If set, this glob pattern will exclude files from the automation. Supports globs, except on remote mounts.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"import_urls": schema.DynamicAttribute{
				Description: "List of URLs to be imported and names to be used.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Dynamic{
					lib.ValidJSONEncoding(),
				},
				PlanModifiers: []planmodifier.Dynamic{
					dynamicplanmodifier.UseStateForUnknown(),
				},
			},
			"flatten_destination_structure": schema.BoolAttribute{
				Description: "Normally copy and move automations that use globs will implicitly preserve the source folder structure in the destination.  If this flag is `true`, the source folder structure will be flattened in the destination.  This is useful for copying or moving files from multiple folders into a single destination folder.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"group_ids": schema.ListAttribute{
				Description: "IDs of Groups for the Automation (i.e. who to Request File from)",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"ignore_locked_folders": schema.BoolAttribute{
				Description: "If true, the Lock Folders behavior will be disregarded for automated actions.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"interval": schema.StringAttribute{
				Description: "If trigger is `daily`, this specifies how often to run this automation.  One of: `day`, `week`, `week_end`, `month`, `month_end`, `quarter`, `quarter_end`, `year`, `year_end`",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"legacy_folder_matching": schema.BoolAttribute{
				Description: "If `true`, use the legacy behavior for this automation, where it can operate on folders in addition to just files.  This behavior no longer works and should not be used.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Description: "Name for this automation.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"overwrite_files": schema.BoolAttribute{
				Description: "If true, existing files will be overwritten with new files on Move/Copy automations.  Note: by default files will not be overwritten on Copy automations if they appear to be the same file size as the newly incoming file.  Use the `always_overwrite_size_matching_files` option in conjunction with `overwrite_files` to override this behavior and overwrite files no matter what.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.UseStateForUnknown(),
				},
			},
			"path": schema.StringAttribute{
				Description: "Path on which this Automation runs.  Supports globs, except on remote mounts. This must be slash-delimited, but it must neither start nor end with a slash. Maximum of 5000 characters.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"path_time_zone": schema.StringAttribute{
				Description: "Timezone to use when rendering timestamps in paths.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"recurring_day": schema.Int64Attribute{
				Description: "If trigger type is `daily`, this specifies a day number to run in one of the supported intervals: `week`, `month`, `quarter`, `year`.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"recurring_days": schema.ListAttribute{
				Description: "If trigger type is `daily`, this specifies one or more day numbers to run in one of the supported intervals: `week`, `month`, `quarter`, `year`.",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"schedule_id": schema.Int64Attribute{
				Description: "If trigger is `custom_schedule`, the reusable Schedule used instead of the automation's schedule fields.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"retry_on_failure_interval_in_minutes": schema.Int64Attribute{
				Description: "If the Automation fails, retry at this interval (in minutes).  Acceptable values are 5 through 1440 (one day).  Set to null to disable.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"retry_on_failure_number_of_attempts": schema.Int64Attribute{
				Description: "If the Automation fails, retry at most this many times.  Maximum allowed value: 10.  Set to null to disable.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"schedule_days_of_week": schema.ListAttribute{
				Description: "If trigger is `custom_schedule`, Custom schedule description for when the automation should be run. 0 is Sunday, 1 is Monday, etc.",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"schedule_interval_minutes": schema.Int64Attribute{
				Description: "Run every N minutes (1–59, subject to the Site plan minimum). Use by itself with `custom_schedule`. For v2 Automations, set this field in the Scheduled trigger's definition.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"schedule_times_of_day": schema.ListAttribute{
				Description: "Times of day to run in HH:MM format (24-hour). For `custom_schedule`, run at these times on specified days of week. For `daily`, run at these times on the scheduled interval date.",
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"schedule_time_zone": schema.StringAttribute{
				Description: "Time zone for the schedule. If not set, times are interpreted as UTC.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"source": schema.StringAttribute{
				Description: "Source path/glob.  See Automation docs for exact description, but this is used to filter for files in the `path` to find files to operate on. Supports globs, except on remote mounts.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"shared_trigger_user_ids": schema.ListAttribute{
				Description: "Users who can start this Shared Workflow.",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"shared_trigger_group_ids": schema.ListAttribute{
				Description: "Groups whose members can start this Shared Workflow.",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"shared_trigger_partner_ids": schema.ListAttribute{
				Description: "Partners whose users can start this Shared Workflow.",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"sync_ids": schema.ListAttribute{
				Description: "IDs of Syncs to run by this Automation.",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"trigger_actions": schema.ListAttribute{
				Description: "If trigger is `action`, this is the list of action types on which to trigger the automation. Valid actions are create, copy, move, archived_delete, update, read, destroy",
				Computed:    true,
				Optional:    true,
				ElementType: types.StringType,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"trigger": schema.StringAttribute{
				Description: "How this automation is triggered to run.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.String{
					stringvalidator.OneOf("manual", "daily", "custom_schedule", "webhook", "email", "action", "shared"),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"user_ids": schema.ListAttribute{
				Description: "IDs of Users for the Automation (i.e. who to Request File from)",
				Computed:    true,
				Optional:    true,
				ElementType: types.Int64Type,
				PlanModifiers: []planmodifier.List{
					listplanmodifier.UseStateForUnknown(),
				},
			},
			"value": schema.DynamicAttribute{
				Description: "A Hash of attributes specific to the automation type.",
				Computed:    true,
				Optional:    true,
				Validators: []validator.Dynamic{
					lib.DeprecatedJSONEncoding("files_automation.value", "value = {\n  limit = \"1\"\n}", "March 1, 2027", nil, nil),
				},
				PlanModifiers: []planmodifier.Dynamic{
					dynamicplanmodifier.UseStateForUnknown(),
				},
			},
			"holiday_region": schema.StringAttribute{
				Description: "Skip the automation if there is a formal, observed holiday for this region.",
				Computed:    true,
				Optional:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"id": schema.Int64Attribute{
				Description: "Automation ID",
				Computed:    true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"converted_automation_id": schema.Int64Attribute{
				Description: "ID of this v1 Automation's converted v2 copy, when present.",
				Computed:    true,
			},
			"deleted": schema.BoolAttribute{
				Description: "Indicates if the automation has been deleted.",
				Computed:    true,
			},
			"application_actions": schema.DynamicAttribute{
				Description: "Normalized application action metadata keyed by pinned action fingerprint.",
				Computed:    true,
			},
			"inbound_email_address": schema.StringAttribute{
				Description: "If trigger is `email`, this is the address that triggers the Automation.",
				Computed:    true,
			},
			"last_modified_at": schema.StringAttribute{
				Description: "Time when automation was last modified. Does not change for name or description updates.",
				Computed:    true,
			},
			"original_automation_id": schema.Int64Attribute{
				Description: "ID of the retained v1 Automation for a converted Automation. Re-enable that v1 Automation to pause this copy and revert the conversion.",
				Computed:    true,
			},
			"version": schema.Int64Attribute{
				Description: "Current Automation v2 definition version.",
				Computed:    true,
			},
			"schedule": schema.DynamicAttribute{
				Description: "If trigger is `custom_schedule`, Custom schedule description for when the automation should be run in json format.",
				Computed:    true,
			},
			"human_readable_schedule": schema.StringAttribute{
				Description: "If trigger is `custom_schedule` or `daily` with times, Human readable schedule description for when the automation should be run.",
				Computed:    true,
			},
			"user_id": schema.Int64Attribute{
				Description: "User ID of the Automation's creator.",
				Computed:    true,
			},
			"webhook_url": schema.StringAttribute{
				Description: "If trigger is `webhook`, this is the URL to start the Automation. For a v2 webhook configured to upload a file, POST multipart form data with a single `file` part or send a raw body with the `X-Files-Filename` header. A JSON body is saved as `payload.json` when the header is omitted.",
				Computed:    true,
			},
		},
		Version: 1,
	}
}

func (r *automationResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if err := lib.SettleUnchangedPlan(req.Config, req.State, &resp.Plan); err != nil {
		resp.Diagnostics.AddError("Error Planning Files Automation", "Could not compare the plan with prior state: "+err.Error())
	}
}

func (r *automationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan automationResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config automationResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAutomationCreate := files_sdk.AutomationCreateParams{}
	paramsAutomationCreate.Source = plan.Source.ValueString()
	if !plan.Destinations.IsNull() && !plan.Destinations.IsUnknown() {
		diags = plan.Destinations.ElementsAs(ctx, &paramsAutomationCreate.Destinations, false)
		resp.Diagnostics.Append(diags...)
	}
	paramsAutomationCreate.DestinationReplaceFrom = plan.DestinationReplaceFrom.ValueString()
	paramsAutomationCreate.DestinationReplaceTo = plan.DestinationReplaceTo.ValueString()
	paramsAutomationCreate.Interval = plan.Interval.ValueString()
	paramsAutomationCreate.Path = plan.Path.ValueString()
	paramsAutomationCreate.SyncIds, diags = lib.ListValueToString(ctx, path.Root("sync_ids"), plan.SyncIds, ",")
	resp.Diagnostics.Append(diags...)
	paramsAutomationCreate.UserIds, diags = lib.ListValueToString(ctx, path.Root("user_ids"), plan.UserIds, ",")
	resp.Diagnostics.Append(diags...)
	paramsAutomationCreate.GroupIds, diags = lib.ListValueToString(ctx, path.Root("group_ids"), plan.GroupIds, ",")
	resp.Diagnostics.Append(diags...)
	paramsAutomationCreate.ScheduleId = plan.ScheduleId.ValueInt64()
	if !plan.SharedTriggerUserIds.IsNull() && !plan.SharedTriggerUserIds.IsUnknown() {
		diags = plan.SharedTriggerUserIds.ElementsAs(ctx, &paramsAutomationCreate.SharedTriggerUserIds, false)
		resp.Diagnostics.Append(diags...)
	}
	if !plan.SharedTriggerGroupIds.IsNull() && !plan.SharedTriggerGroupIds.IsUnknown() {
		diags = plan.SharedTriggerGroupIds.ElementsAs(ctx, &paramsAutomationCreate.SharedTriggerGroupIds, false)
		resp.Diagnostics.Append(diags...)
	}
	if !plan.SharedTriggerPartnerIds.IsNull() && !plan.SharedTriggerPartnerIds.IsUnknown() {
		diags = plan.SharedTriggerPartnerIds.ElementsAs(ctx, &paramsAutomationCreate.SharedTriggerPartnerIds, false)
		resp.Diagnostics.Append(diags...)
	}
	if !plan.ScheduleDaysOfWeek.IsNull() && !plan.ScheduleDaysOfWeek.IsUnknown() {
		diags = plan.ScheduleDaysOfWeek.ElementsAs(ctx, &paramsAutomationCreate.ScheduleDaysOfWeek, false)
		resp.Diagnostics.Append(diags...)
	}
	paramsAutomationCreate.ScheduleIntervalMinutes = plan.ScheduleIntervalMinutes.ValueInt64()
	if !plan.ScheduleTimesOfDay.IsNull() && !plan.ScheduleTimesOfDay.IsUnknown() {
		diags = plan.ScheduleTimesOfDay.ElementsAs(ctx, &paramsAutomationCreate.ScheduleTimesOfDay, false)
		resp.Diagnostics.Append(diags...)
	}
	paramsAutomationCreate.ScheduleTimeZone = plan.ScheduleTimeZone.ValueString()
	paramsAutomationCreate.HolidayRegion = plan.HolidayRegion.ValueString()
	if !plan.AlwaysOverwriteSizeMatchingFiles.IsNull() && !plan.AlwaysOverwriteSizeMatchingFiles.IsUnknown() {
		paramsAutomationCreate.AlwaysOverwriteSizeMatchingFiles = plan.AlwaysOverwriteSizeMatchingFiles.ValueBoolPointer()
	}
	if !plan.AlwaysSerializeJobs.IsNull() && !plan.AlwaysSerializeJobs.IsUnknown() {
		paramsAutomationCreate.AlwaysSerializeJobs = plan.AlwaysSerializeJobs.ValueBoolPointer()
	}
	paramsAutomationCreate.Description = plan.Description.ValueString()
	createDefinition, diags := lib.SchemaAttributeToInterface(ctx, path.Root("definition"), plan.Definition)
	resp.Diagnostics.Append(diags...)
	createDefinition, createDefinitionTransformDiags0 := lib.UnwrapDiscriminatedUnionAtPath(ctx, path.Root("definition"), createDefinition, []string{"nodes"}, "type", []lib.JSONSchemaVariant{{Name: "trigger_scheduled", Value: "trigger_scheduled"}, {Name: "trigger_manual", Value: "trigger_manual"}, {Name: "trigger_shared", Value: "trigger_shared"}, {Name: "trigger_action", Value: "trigger_action"}, {Name: "trigger_folder_creation", Value: "trigger_folder_creation"}, {Name: "trigger_webhook", Value: "trigger_webhook"}, {Name: "trigger_email", Value: "trigger_email"}, {Name: "create_folder", Value: "create_folder"}, {Name: "create_user", Value: "create_user"}, {Name: "create_group", Value: "create_group"}, {Name: "add_user_to_group", Value: "add_user_to_group"}, {Name: "create_permission", Value: "create_permission"}, {Name: "create_share_link", Value: "create_share_link"}, {Name: "copy_file", Value: "copy_file"}, {Name: "move_file", Value: "move_file"}, {Name: "delete_file", Value: "delete_file"}, {Name: "import_file", Value: "import_file"}, {Name: "import_into_database", Value: "import_into_database"}, {Name: "run_sync", Value: "run_sync"}, {Name: "as2_send", Value: "as2_send"}, {Name: "send_email", Value: "send_email"}, {Name: "send_chat_message", Value: "send_chat_message"}, {Name: "send_webhook", Value: "send_webhook"}, {Name: "http_request", Value: "http_request"}, {Name: "application_action", Value: "application_action"}, {Name: "publish_amazon_sns", Value: "publish_amazon_sns"}, {Name: "publish_amazon_sqs", Value: "publish_amazon_sqs"}, {Name: "publish_google_pubsub", Value: "publish_google_pubsub"}, {Name: "publish_azure_service_bus", Value: "publish_azure_service_bus"}, {Name: "agent_compute", Value: "agent_compute"}, {Name: "set_metadata", Value: "set_metadata"}, {Name: "extract", Value: "extract"}, {Name: "ai", Value: "ai"}, {Name: "form_filler", Value: "form_filler"}, {Name: "document_convert", Value: "document_convert"}, {Name: "image_convert", Value: "image_convert"}, {Name: "zip", Value: "zip"}, {Name: "unzip", Value: "unzip"}, {Name: "gpg_encrypt", Value: "gpg_encrypt"}, {Name: "gpg_decrypt", Value: "gpg_decrypt"}, {Name: "if", Value: "if"}, {Name: "switch", Value: "switch"}, {Name: "filter", Value: "filter"}, {Name: "for_each", Value: "for_each"}, {Name: "join", Value: "join"}, {Name: "aggregate", Value: "aggregate"}, {Name: "wait", Value: "wait"}, {Name: "transform", Value: "transform"}, {Name: "run_automation", Value: "run_automation"}})
	resp.Diagnostics.Append(createDefinitionTransformDiags0...)
	paramsAutomationCreate.Definition = createDefinition
	if !plan.Disabled.IsNull() && !plan.Disabled.IsUnknown() {
		paramsAutomationCreate.Disabled = plan.Disabled.ValueBoolPointer()
	}
	paramsAutomationCreate.ExcludePattern = plan.ExcludePattern.ValueString()
	createImportUrls, diags := lib.JSONValueToAPI(ctx, path.Root("import_urls"), config.ImportUrls)
	resp.Diagnostics.Append(diags...)
	paramsAutomationCreate.ImportUrls, diags = lib.JSONToStringMapSlice(path.Root("import_urls"), createImportUrls)
	resp.Diagnostics.Append(diags...)
	if !plan.FlattenDestinationStructure.IsNull() && !plan.FlattenDestinationStructure.IsUnknown() {
		paramsAutomationCreate.FlattenDestinationStructure = plan.FlattenDestinationStructure.ValueBoolPointer()
	}
	if !plan.IgnoreLockedFolders.IsNull() && !plan.IgnoreLockedFolders.IsUnknown() {
		paramsAutomationCreate.IgnoreLockedFolders = plan.IgnoreLockedFolders.ValueBoolPointer()
	}
	if !plan.LegacyFolderMatching.IsNull() && !plan.LegacyFolderMatching.IsUnknown() {
		paramsAutomationCreate.LegacyFolderMatching = plan.LegacyFolderMatching.ValueBoolPointer()
	}
	paramsAutomationCreate.Name = plan.Name.ValueString()
	if !plan.OverwriteFiles.IsNull() && !plan.OverwriteFiles.IsUnknown() {
		paramsAutomationCreate.OverwriteFiles = plan.OverwriteFiles.ValueBoolPointer()
	}
	paramsAutomationCreate.PathTimeZone = plan.PathTimeZone.ValueString()
	paramsAutomationCreate.RetryOnFailureIntervalInMinutes = plan.RetryOnFailureIntervalInMinutes.ValueInt64()
	paramsAutomationCreate.RetryOnFailureNumberOfAttempts = plan.RetryOnFailureNumberOfAttempts.ValueInt64()
	paramsAutomationCreate.Trigger = paramsAutomationCreate.Trigger.Enum()[plan.Trigger.ValueString()]
	if !plan.TriggerActions.IsNull() && !plan.TriggerActions.IsUnknown() {
		diags = plan.TriggerActions.ElementsAs(ctx, &paramsAutomationCreate.TriggerActions, false)
		resp.Diagnostics.Append(diags...)
	}
	createValue, diags := lib.JSONValueToAPI(ctx, path.Root("value"), config.Value)
	resp.Diagnostics.Append(diags...)
	paramsAutomationCreate.Value = createValue
	paramsAutomationCreate.RecurringDay = plan.RecurringDay.ValueInt64()
	if !plan.RecurringDays.IsNull() && !plan.RecurringDays.IsUnknown() {
		diags = plan.RecurringDays.ElementsAs(ctx, &paramsAutomationCreate.RecurringDays, false)
		resp.Diagnostics.Append(diags...)
	}
	paramsAutomationCreate.Automation = paramsAutomationCreate.Automation.Enum()[plan.Automation.ValueString()]
	paramsAutomationCreate.WorkspaceId = plan.WorkspaceId.ValueInt64()

	if resp.Diagnostics.HasError() {
		return
	}

	automation, err := r.client.Create(paramsAutomationCreate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Creating Files Automation",
			"Could not create automation, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, automation, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *automationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state automationResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAutomationFind := files_sdk.AutomationFindParams{}
	paramsAutomationFind.Id = state.Id.ValueInt64()

	automation, err := r.client.Find(paramsAutomationFind, files_sdk.WithContext(ctx))
	if err != nil {
		if files_sdk.IsNotExist(err) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError(
			"Error Reading Files Automation",
			"Could not read automation id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, automation, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

func (r *automationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan automationResourceModel
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var config automationResourceModel
	diags = req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	var state automationResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAutomationUpdate := map[string]interface{}{}
	if !plan.Id.IsNull() && !plan.Id.IsUnknown() {
		paramsAutomationUpdate["id"] = plan.Id.ValueInt64()
	}
	if !config.Source.IsNull() && !config.Source.IsUnknown() {
		paramsAutomationUpdate["source"] = config.Source.ValueString()
	}
	if !config.Destinations.IsNull() && !config.Destinations.IsUnknown() {
		var updateDestinations []string
		diags = config.Destinations.ElementsAs(ctx, &updateDestinations, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["destinations"] = updateDestinations
	}
	if !config.DestinationReplaceFrom.IsNull() && !config.DestinationReplaceFrom.IsUnknown() {
		paramsAutomationUpdate["destination_replace_from"] = config.DestinationReplaceFrom.ValueString()
	}
	if !config.DestinationReplaceTo.IsNull() && !config.DestinationReplaceTo.IsUnknown() {
		paramsAutomationUpdate["destination_replace_to"] = config.DestinationReplaceTo.ValueString()
	}
	if !config.Interval.IsNull() && !config.Interval.IsUnknown() {
		paramsAutomationUpdate["interval"] = config.Interval.ValueString()
	}
	if !config.Path.IsNull() && !config.Path.IsUnknown() {
		paramsAutomationUpdate["path"] = config.Path.ValueString()
	}
	if !config.SyncIds.IsNull() && !config.SyncIds.IsUnknown() {
		updateSyncIds, diags := lib.ListValueToString(ctx, path.Root("sync_ids"), config.SyncIds, ",")
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["sync_ids"] = updateSyncIds
	}
	if !config.UserIds.IsNull() && !config.UserIds.IsUnknown() {
		updateUserIds, diags := lib.ListValueToString(ctx, path.Root("user_ids"), config.UserIds, ",")
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["user_ids"] = updateUserIds
	}
	if !config.GroupIds.IsNull() && !config.GroupIds.IsUnknown() {
		updateGroupIds, diags := lib.ListValueToString(ctx, path.Root("group_ids"), config.GroupIds, ",")
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["group_ids"] = updateGroupIds
	}
	if !config.ScheduleId.IsNull() && !config.ScheduleId.IsUnknown() {
		paramsAutomationUpdate["schedule_id"] = config.ScheduleId.ValueInt64()
	}
	if !config.SharedTriggerUserIds.IsNull() && !config.SharedTriggerUserIds.IsUnknown() {
		var updateSharedTriggerUserIds []int64
		diags = config.SharedTriggerUserIds.ElementsAs(ctx, &updateSharedTriggerUserIds, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["shared_trigger_user_ids"] = updateSharedTriggerUserIds
	}
	if !config.SharedTriggerGroupIds.IsNull() && !config.SharedTriggerGroupIds.IsUnknown() {
		var updateSharedTriggerGroupIds []int64
		diags = config.SharedTriggerGroupIds.ElementsAs(ctx, &updateSharedTriggerGroupIds, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["shared_trigger_group_ids"] = updateSharedTriggerGroupIds
	}
	if !config.SharedTriggerPartnerIds.IsNull() && !config.SharedTriggerPartnerIds.IsUnknown() {
		var updateSharedTriggerPartnerIds []int64
		diags = config.SharedTriggerPartnerIds.ElementsAs(ctx, &updateSharedTriggerPartnerIds, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["shared_trigger_partner_ids"] = updateSharedTriggerPartnerIds
	}
	if !config.ScheduleDaysOfWeek.IsNull() && !config.ScheduleDaysOfWeek.IsUnknown() {
		var updateScheduleDaysOfWeek []int64
		diags = config.ScheduleDaysOfWeek.ElementsAs(ctx, &updateScheduleDaysOfWeek, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["schedule_days_of_week"] = updateScheduleDaysOfWeek
	}
	if !config.ScheduleIntervalMinutes.IsNull() && !config.ScheduleIntervalMinutes.IsUnknown() {
		paramsAutomationUpdate["schedule_interval_minutes"] = config.ScheduleIntervalMinutes.ValueInt64()
	}
	if !config.ScheduleTimesOfDay.IsNull() && !config.ScheduleTimesOfDay.IsUnknown() {
		var updateScheduleTimesOfDay []string
		diags = config.ScheduleTimesOfDay.ElementsAs(ctx, &updateScheduleTimesOfDay, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["schedule_times_of_day"] = updateScheduleTimesOfDay
	}
	if !config.ScheduleTimeZone.IsNull() && !config.ScheduleTimeZone.IsUnknown() {
		paramsAutomationUpdate["schedule_time_zone"] = config.ScheduleTimeZone.ValueString()
	}
	if !config.HolidayRegion.IsNull() && !config.HolidayRegion.IsUnknown() {
		paramsAutomationUpdate["holiday_region"] = config.HolidayRegion.ValueString()
	}
	if !config.AlwaysOverwriteSizeMatchingFiles.IsNull() && !config.AlwaysOverwriteSizeMatchingFiles.IsUnknown() {
		paramsAutomationUpdate["always_overwrite_size_matching_files"] = config.AlwaysOverwriteSizeMatchingFiles.ValueBool()
	}
	if !config.AlwaysSerializeJobs.IsNull() && !config.AlwaysSerializeJobs.IsUnknown() {
		paramsAutomationUpdate["always_serialize_jobs"] = config.AlwaysSerializeJobs.ValueBool()
	}
	if !config.Description.IsNull() && !config.Description.IsUnknown() {
		paramsAutomationUpdate["description"] = config.Description.ValueString()
	}
	if !config.Definition.IsNull() && !config.Definition.IsUnknown() {
		updateDefinition, diags := lib.SchemaAttributeToInterface(ctx, path.Root("definition"), config.Definition)
		resp.Diagnostics.Append(diags...)
		updateDefinition, updateDefinitionTransformDiags0 := lib.UnwrapDiscriminatedUnionAtPath(ctx, path.Root("definition"), updateDefinition, []string{"nodes"}, "type", []lib.JSONSchemaVariant{{Name: "trigger_scheduled", Value: "trigger_scheduled"}, {Name: "trigger_manual", Value: "trigger_manual"}, {Name: "trigger_shared", Value: "trigger_shared"}, {Name: "trigger_action", Value: "trigger_action"}, {Name: "trigger_folder_creation", Value: "trigger_folder_creation"}, {Name: "trigger_webhook", Value: "trigger_webhook"}, {Name: "trigger_email", Value: "trigger_email"}, {Name: "create_folder", Value: "create_folder"}, {Name: "create_user", Value: "create_user"}, {Name: "create_group", Value: "create_group"}, {Name: "add_user_to_group", Value: "add_user_to_group"}, {Name: "create_permission", Value: "create_permission"}, {Name: "create_share_link", Value: "create_share_link"}, {Name: "copy_file", Value: "copy_file"}, {Name: "move_file", Value: "move_file"}, {Name: "delete_file", Value: "delete_file"}, {Name: "import_file", Value: "import_file"}, {Name: "import_into_database", Value: "import_into_database"}, {Name: "run_sync", Value: "run_sync"}, {Name: "as2_send", Value: "as2_send"}, {Name: "send_email", Value: "send_email"}, {Name: "send_chat_message", Value: "send_chat_message"}, {Name: "send_webhook", Value: "send_webhook"}, {Name: "http_request", Value: "http_request"}, {Name: "application_action", Value: "application_action"}, {Name: "publish_amazon_sns", Value: "publish_amazon_sns"}, {Name: "publish_amazon_sqs", Value: "publish_amazon_sqs"}, {Name: "publish_google_pubsub", Value: "publish_google_pubsub"}, {Name: "publish_azure_service_bus", Value: "publish_azure_service_bus"}, {Name: "agent_compute", Value: "agent_compute"}, {Name: "set_metadata", Value: "set_metadata"}, {Name: "extract", Value: "extract"}, {Name: "ai", Value: "ai"}, {Name: "form_filler", Value: "form_filler"}, {Name: "document_convert", Value: "document_convert"}, {Name: "image_convert", Value: "image_convert"}, {Name: "zip", Value: "zip"}, {Name: "unzip", Value: "unzip"}, {Name: "gpg_encrypt", Value: "gpg_encrypt"}, {Name: "gpg_decrypt", Value: "gpg_decrypt"}, {Name: "if", Value: "if"}, {Name: "switch", Value: "switch"}, {Name: "filter", Value: "filter"}, {Name: "for_each", Value: "for_each"}, {Name: "join", Value: "join"}, {Name: "aggregate", Value: "aggregate"}, {Name: "wait", Value: "wait"}, {Name: "transform", Value: "transform"}, {Name: "run_automation", Value: "run_automation"}})
		resp.Diagnostics.Append(updateDefinitionTransformDiags0...)
		paramsAutomationUpdate["definition"] = updateDefinition
	}
	if !config.Disabled.IsNull() && !config.Disabled.IsUnknown() {
		paramsAutomationUpdate["disabled"] = config.Disabled.ValueBool()
	}
	if !config.ExcludePattern.IsNull() && !config.ExcludePattern.IsUnknown() {
		paramsAutomationUpdate["exclude_pattern"] = config.ExcludePattern.ValueString()
	}
	if !config.ImportUrls.IsNull() && !config.ImportUrls.IsUnknown() {
		updateImportUrls, diags := lib.JSONValueToAPI(ctx, path.Root("import_urls"), config.ImportUrls)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["import_urls"] = updateImportUrls
	}
	if !config.FlattenDestinationStructure.IsNull() && !config.FlattenDestinationStructure.IsUnknown() {
		paramsAutomationUpdate["flatten_destination_structure"] = config.FlattenDestinationStructure.ValueBool()
	}
	if !config.IgnoreLockedFolders.IsNull() && !config.IgnoreLockedFolders.IsUnknown() {
		paramsAutomationUpdate["ignore_locked_folders"] = config.IgnoreLockedFolders.ValueBool()
	}
	if !config.LegacyFolderMatching.IsNull() && !config.LegacyFolderMatching.IsUnknown() {
		paramsAutomationUpdate["legacy_folder_matching"] = config.LegacyFolderMatching.ValueBool()
	}
	if !config.Name.IsNull() && !config.Name.IsUnknown() {
		paramsAutomationUpdate["name"] = config.Name.ValueString()
	}
	if !config.OverwriteFiles.IsNull() && !config.OverwriteFiles.IsUnknown() {
		paramsAutomationUpdate["overwrite_files"] = config.OverwriteFiles.ValueBool()
	}
	if !config.PathTimeZone.IsNull() && !config.PathTimeZone.IsUnknown() {
		paramsAutomationUpdate["path_time_zone"] = config.PathTimeZone.ValueString()
	}
	if !config.RetryOnFailureIntervalInMinutes.IsNull() && !config.RetryOnFailureIntervalInMinutes.IsUnknown() {
		paramsAutomationUpdate["retry_on_failure_interval_in_minutes"] = config.RetryOnFailureIntervalInMinutes.ValueInt64()
	}
	if !config.RetryOnFailureNumberOfAttempts.IsNull() && !config.RetryOnFailureNumberOfAttempts.IsUnknown() {
		paramsAutomationUpdate["retry_on_failure_number_of_attempts"] = config.RetryOnFailureNumberOfAttempts.ValueInt64()
	}
	if !config.Trigger.IsNull() && !config.Trigger.IsUnknown() {
		paramsAutomationUpdate["trigger"] = config.Trigger.ValueString()
	}
	if !config.TriggerActions.IsNull() && !config.TriggerActions.IsUnknown() {
		var updateTriggerActions []string
		diags = config.TriggerActions.ElementsAs(ctx, &updateTriggerActions, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["trigger_actions"] = updateTriggerActions
	}
	if !config.Value.IsNull() && !config.Value.IsUnknown() {
		updateValue, diags := lib.JSONValueToAPI(ctx, path.Root("value"), config.Value)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["value"] = updateValue
	}
	if !config.RecurringDay.IsNull() && !config.RecurringDay.IsUnknown() {
		paramsAutomationUpdate["recurring_day"] = config.RecurringDay.ValueInt64()
	}
	if !config.RecurringDays.IsNull() && !config.RecurringDays.IsUnknown() {
		var updateRecurringDays []int64
		diags = config.RecurringDays.ElementsAs(ctx, &updateRecurringDays, false)
		resp.Diagnostics.Append(diags...)
		paramsAutomationUpdate["recurring_days"] = updateRecurringDays
	}
	if !config.Automation.IsNull() && !config.Automation.IsUnknown() {
		paramsAutomationUpdate["automation"] = config.Automation.ValueString()
	}

	if resp.Diagnostics.HasError() {
		return
	}

	automation, err := r.client.UpdateWithMap(paramsAutomationUpdate, files_sdk.WithContext(ctx))
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Updating Files Automation",
			"Could not update automation, unexpected error: "+err.Error(),
		)
		return
	}

	diags = r.populateResourceModel(ctx, automation, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	diags = resp.State.Set(ctx, plan)
	resp.Diagnostics.Append(diags...)
}

func (r *automationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state automationResourceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	paramsAutomationDelete := files_sdk.AutomationDeleteParams{}
	paramsAutomationDelete.Id = state.Id.ValueInt64()

	err := r.client.Delete(paramsAutomationDelete, files_sdk.WithContext(ctx))
	if err != nil && !files_sdk.IsNotExist(err) {
		resp.Diagnostics.AddError(
			"Error Deleting Files Automation",
			"Could not delete automation id "+fmt.Sprint(state.Id.ValueInt64())+": "+err.Error(),
		)
	}
}

func (r *automationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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

func (r *automationResource) populateResourceModel(ctx context.Context, automation files_sdk.Automation, state *automationResourceModel) (diags diag.Diagnostics) {
	var propDiags diag.Diagnostics

	state.Id = types.Int64Value(automation.Id)
	state.WorkspaceId = types.Int64Value(automation.WorkspaceId)
	state.AlwaysSerializeJobs = types.BoolPointerValue(automation.AlwaysSerializeJobs)
	state.AlwaysOverwriteSizeMatchingFiles = types.BoolPointerValue(automation.AlwaysOverwriteSizeMatchingFiles)
	state.Automation = types.StringValue(automation.Automation)
	state.ConvertedAutomationId = types.Int64Value(automation.ConvertedAutomationId)
	state.Deleted = types.BoolPointerValue(automation.Deleted)
	state.Description = types.StringValue(automation.Description)
	definitionValue := interface{}(automation.Definition)
	definitionValue, definitionValueTransformDiags0 := lib.WrapDiscriminatedUnionAtPath(ctx, path.Root("definition"), definitionValue, []string{"nodes"}, "type", []lib.JSONSchemaVariant{{Name: "trigger_scheduled", Value: "trigger_scheduled"}, {Name: "trigger_manual", Value: "trigger_manual"}, {Name: "trigger_shared", Value: "trigger_shared"}, {Name: "trigger_action", Value: "trigger_action"}, {Name: "trigger_folder_creation", Value: "trigger_folder_creation"}, {Name: "trigger_webhook", Value: "trigger_webhook"}, {Name: "trigger_email", Value: "trigger_email"}, {Name: "create_folder", Value: "create_folder"}, {Name: "create_user", Value: "create_user"}, {Name: "create_group", Value: "create_group"}, {Name: "add_user_to_group", Value: "add_user_to_group"}, {Name: "create_permission", Value: "create_permission"}, {Name: "create_share_link", Value: "create_share_link"}, {Name: "copy_file", Value: "copy_file"}, {Name: "move_file", Value: "move_file"}, {Name: "delete_file", Value: "delete_file"}, {Name: "import_file", Value: "import_file"}, {Name: "import_into_database", Value: "import_into_database"}, {Name: "run_sync", Value: "run_sync"}, {Name: "as2_send", Value: "as2_send"}, {Name: "send_email", Value: "send_email"}, {Name: "send_chat_message", Value: "send_chat_message"}, {Name: "send_webhook", Value: "send_webhook"}, {Name: "http_request", Value: "http_request"}, {Name: "application_action", Value: "application_action"}, {Name: "publish_amazon_sns", Value: "publish_amazon_sns"}, {Name: "publish_amazon_sqs", Value: "publish_amazon_sqs"}, {Name: "publish_google_pubsub", Value: "publish_google_pubsub"}, {Name: "publish_azure_service_bus", Value: "publish_azure_service_bus"}, {Name: "agent_compute", Value: "agent_compute"}, {Name: "set_metadata", Value: "set_metadata"}, {Name: "extract", Value: "extract"}, {Name: "ai", Value: "ai"}, {Name: "form_filler", Value: "form_filler"}, {Name: "document_convert", Value: "document_convert"}, {Name: "image_convert", Value: "image_convert"}, {Name: "zip", Value: "zip"}, {Name: "unzip", Value: "unzip"}, {Name: "gpg_encrypt", Value: "gpg_encrypt"}, {Name: "gpg_decrypt", Value: "gpg_decrypt"}, {Name: "if", Value: "if"}, {Name: "switch", Value: "switch"}, {Name: "filter", Value: "filter"}, {Name: "for_each", Value: "for_each"}, {Name: "join", Value: "join"}, {Name: "aggregate", Value: "aggregate"}, {Name: "wait", Value: "wait"}, {Name: "transform", Value: "transform"}, {Name: "run_automation", Value: "run_automation"}})
	diags.Append(definitionValueTransformDiags0...)
	state.Definition, propDiags = lib.ToObject(ctx, path.Root("definition"), definitionValue, state.Definition)
	diags.Append(propDiags...)
	state.ApplicationActions, propDiags = lib.ToDynamic(ctx, path.Root("application_actions"), automation.ApplicationActions, state.ApplicationActions.UnderlyingValue())
	diags.Append(propDiags...)
	state.DestinationReplaceFrom = types.StringValue(automation.DestinationReplaceFrom)
	state.DestinationReplaceTo = types.StringValue(automation.DestinationReplaceTo)
	state.Destinations, propDiags = types.ListValueFrom(ctx, types.StringType, automation.Destinations)
	diags.Append(propDiags...)
	state.Disabled = types.BoolPointerValue(automation.Disabled)
	state.ExcludePattern = types.StringValue(automation.ExcludePattern)
	state.ImportUrls, propDiags = lib.APIToDynamicJSON(ctx, path.Root("import_urls"), automation.ImportUrls, state.ImportUrls, []string{"*"}, []string{}, "")
	diags.Append(propDiags...)
	state.InboundEmailAddress = types.StringValue(automation.InboundEmailAddress)
	state.FlattenDestinationStructure = types.BoolPointerValue(automation.FlattenDestinationStructure)
	state.GroupIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.GroupIds)
	diags.Append(propDiags...)
	state.IgnoreLockedFolders = types.BoolPointerValue(automation.IgnoreLockedFolders)
	state.Interval = types.StringValue(automation.Interval)
	if err := lib.TimeToStringType(ctx, path.Root("last_modified_at"), automation.LastModifiedAt, &state.LastModifiedAt); err != nil {
		diags.AddError(
			"Error Creating Files Automation",
			"Could not convert state last_modified_at to string: "+err.Error(),
		)
	}
	state.LegacyFolderMatching = types.BoolPointerValue(automation.LegacyFolderMatching)
	state.Name = types.StringValue(automation.Name)
	state.OriginalAutomationId = types.Int64Value(automation.OriginalAutomationId)
	state.OverwriteFiles = types.BoolPointerValue(automation.OverwriteFiles)
	state.Path = types.StringValue(automation.Path)
	state.PathTimeZone = types.StringValue(automation.PathTimeZone)
	state.Version = types.Int64Value(automation.Version)
	state.RecurringDay = types.Int64Value(automation.RecurringDay)
	state.RecurringDays, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.RecurringDays)
	diags.Append(propDiags...)
	state.ScheduleId = types.Int64Value(automation.ScheduleId)
	state.RetryOnFailureIntervalInMinutes = types.Int64Value(automation.RetryOnFailureIntervalInMinutes)
	state.RetryOnFailureNumberOfAttempts = types.Int64Value(automation.RetryOnFailureNumberOfAttempts)
	state.Schedule, propDiags = lib.ToDynamic(ctx, path.Root("schedule"), automation.Schedule, state.Schedule.UnderlyingValue())
	diags.Append(propDiags...)
	state.HumanReadableSchedule = types.StringValue(automation.HumanReadableSchedule)
	state.ScheduleDaysOfWeek, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.ScheduleDaysOfWeek)
	diags.Append(propDiags...)
	state.ScheduleIntervalMinutes = types.Int64Value(automation.ScheduleIntervalMinutes)
	state.ScheduleTimesOfDay, propDiags = types.ListValueFrom(ctx, types.StringType, automation.ScheduleTimesOfDay)
	diags.Append(propDiags...)
	state.ScheduleTimeZone = types.StringValue(automation.ScheduleTimeZone)
	state.Source = types.StringValue(automation.Source)
	state.SharedTriggerUserIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.SharedTriggerUserIds)
	diags.Append(propDiags...)
	state.SharedTriggerGroupIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.SharedTriggerGroupIds)
	diags.Append(propDiags...)
	state.SharedTriggerPartnerIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.SharedTriggerPartnerIds)
	diags.Append(propDiags...)
	state.SyncIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.SyncIds)
	diags.Append(propDiags...)
	state.TriggerActions, propDiags = types.ListValueFrom(ctx, types.StringType, automation.TriggerActions)
	diags.Append(propDiags...)
	state.Trigger = types.StringValue(automation.Trigger)
	state.UserId = types.Int64Value(automation.UserId)
	state.UserIds, propDiags = types.ListValueFrom(ctx, types.Int64Type, automation.UserIds)
	diags.Append(propDiags...)
	state.Value, propDiags = lib.APIToDynamicJSON(ctx, path.Root("value"), automation.Value, state.Value, []string{""}, []string{}, "")
	diags.Append(propDiags...)
	state.WebhookUrl = types.StringValue(automation.WebhookUrl)
	state.HolidayRegion = types.StringValue(automation.HolidayRegion)

	return
}
