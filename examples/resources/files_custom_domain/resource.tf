resource "files_custom_domain" "example_custom_domain" {
  available_to_all_workspaces = false
  workspace_id                = 0
  destination                 = "site_alias"
  s3_cors_allowed_origins     = ["https://portal.example.com"]
  folder_behavior_id          = 1
  ssl_certificate_id          = 1
  domain                      = "files.example.com"
}

