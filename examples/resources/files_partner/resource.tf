resource "files_partner" "example_partner" {
  ai_assistant_personality_id    = 1
  allowed_ips                    = "10.0.0.0/8\n127.0.0.1"
  allow_bypassing_2fa_policies   = false
  allow_credential_changes       = false
  allow_providing_gpg_keys       = false
  allow_user_creation            = false
  cc_emails_to_responsible_party = false
  notes                          = "This is a note about the partner."
  partner_channel_template_id    = 1
  partner_channel_template_ids   = [1, 2]
  responsible_group_id           = 1
  responsible_user_id            = 1
  show_partner_channel_home_page = false
  tags                           = "example"
  name                           = "Acme Corp"
  root_folder                    = "/AcmeCorp"
  workspace_id                   = 1
}

