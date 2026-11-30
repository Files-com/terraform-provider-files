resource "files_application_connection" "example_application_connection" {
  name            = "example"
  secret_id       = 1
  application_key = "example"
  origin          = "example"
  workspace_id    = 1
}

