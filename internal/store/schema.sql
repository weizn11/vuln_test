create table if not exists workspaces (
  id text primary key,
  slug text not null unique,
  name text not null,
  status text not null,
  created_at text not null
);

create table if not exists users (
  id text primary key,
  email text not null unique,
  password_hash text not null,
  display_name text not null,
  status text not null
);

create table if not exists memberships (
  id text primary key,
  workspace_id text not null,
  user_id text not null,
  role text not null,
  role_version integer not null default 1,
  profile_json text not null default '{}',
  status text not null,
  title text not null default '',
  preferences_json text not null default '{}'
);

create table if not exists sessions (
  id text primary key,
  user_id text not null,
  workspace_id text not null,
  created_at text not null,
  expires_at text not null,
  status text not null
);

create table if not exists documents (
  id text primary key,
  workspace_id text not null,
  slug text not null,
  title text not null,
  body_source text not null,
  template_id text not null default '',
  owner_membership_id text not null,
  visibility text not null,
  status text not null,
  version integer not null default 1,
  created_at text not null default '',
  updated_at text not null default ''
);

create table if not exists attachments (
  id text primary key,
  workspace_id text not null,
  document_id text not null default '',
  original_name text not null,
  content_type text not null,
  storage_key text not null,
  size_bytes integer not null,
  checksum text not null,
  source_kind text not null,
  created_at text not null default ''
);

create table if not exists templates (
  id text primary key,
  workspace_id text not null,
  name text not null,
  engine text not null,
  entrypoint text not null,
  partial_ref text not null,
  content text not null default '',
  preview_source text not null,
  created_by text not null,
  kind text not null default 'document',
  parent_id text not null default '',
  status text not null default 'active',
  version integer not null default 1,
  created_at text not null default '',
  updated_at text not null default ''
);

create table if not exists import_batches (
  id text primary key,
  workspace_id text not null,
  archive_name text not null,
  submitted_by text not null,
  import_kind text not null,
  staging_key text not null,
  manifest_json text not null default '{}',
  status text not null,
  created_at text not null,
  finished_at text not null default '',
  error_message text not null default ''
);

create table if not exists export_jobs (
  id text primary key,
  workspace_id text not null,
  document_id text not null default '',
  requested_by text not null,
  format text not null,
  profile_name text not null,
  profile_id text not null default '',
  output_name text not null default '',
  source_job_id text not null default '',
  share_grant_id text not null default '',
  parameter_blob text not null default '{}',
  status text not null,
  result_key text not null default '',
  created_at text not null,
  updated_at text not null default '',
  finished_at text not null default '',
  error_message text not null default ''
);

create table if not exists export_artifacts (
  id text primary key,
  job_id text not null,
  workspace_id text not null,
  storage_key text not null,
  download_token text not null,
  content_type text not null,
  created_at text not null
);

create table if not exists integrations (
  id text primary key,
  workspace_id text not null,
  kind text not null,
  display_name text not null,
  target_url text not null,
  allow_origin text not null default '',
  secret_ref text not null default '',
  shared_secret text not null default '',
  probe_mode text not null default 'summary',
  schedule_json text not null default '{}',
  status text not null,
  created_at text not null default '',
  updated_at text not null default ''
);

create table if not exists probe_runs (
  id text primary key,
  integration_id text not null,
  job_id text not null default '',
  workspace_id text not null,
  requested_by text not null default '',
  probe_mode text not null,
  target_url text not null,
  result_summary text not null,
  evidence_key text not null,
  status text not null,
  response_status integer not null default 0,
  created_at text not null default '',
  started_at text not null default '',
  finished_at text not null default ''
);

create table if not exists processing_jobs (
  id text primary key,
  workspace_id text not null,
  requested_by text not null default '',
  kind text not null,
  payload_json text not null default '{}',
  status text not null,
  result_key text not null default '',
  result_json text not null default '{}',
  error_code text not null default '',
  error_message text not null default '',
  attempts integer not null default 0,
  available_at text not null default '',
  claimed_by text not null default '',
  claimed_at text not null default '',
  created_at text not null,
  started_at text not null default '',
  finished_at text not null default '',
  updated_at text not null default ''
);

create table if not exists processing_outbox (
  id text primary key,
  job_id text not null unique,
  status text not null,
  available_at text not null default '',
  claimed_at text not null default '',
  created_at text not null
);

create table if not exists artifacts (
  id text primary key,
  job_id text not null,
  workspace_id text not null,
  name text not null,
  kind text not null default '',
  storage_key text not null,
  content_type text not null,
  size_bytes integer not null default 0,
  checksum text not null default '',
  created_at text not null
);

create table if not exists saved_reports (
  id text primary key,
  workspace_id text not null,
  name text not null,
  created_by text not null,
  filter_json text not null default '{}',
  format text not null default 'csv',
  output_name text not null default '',
  schedule text not null default '',
  status text not null,
  version integer not null default 1,
  created_at text not null,
  updated_at text not null default ''
);

create table if not exists export_profiles (
  id text primary key,
  workspace_id text not null,
  name text not null,
  format text not null,
  parent_id text not null default '',
  command_template text not null default '',
  settings_json text not null default '{}',
  status text not null,
  created_at text not null,
  updated_at text not null default ''
);

create table if not exists template_assets (
  id text primary key,
  workspace_id text not null,
  template_id text not null,
  alias text not null,
  source_ref text not null,
  asset_kind text not null default 'partial',
  version integer not null default 1,
  created_by text not null default '',
  created_at text not null,
  updated_at text not null default ''
);

create table if not exists template_packages (
  id text primary key,
  workspace_id text not null,
  name text not null,
  manifest_json text not null default '{}',
  storage_key text not null default '',
  status text not null,
  created_by text not null,
  created_at text not null,
  updated_at text not null default '',
  published_at text not null default ''
);

create table if not exists invitations (
  id text primary key,
  token text not null unique,
  email text not null,
  workspace_id text not null,
  role text not null,
  status text not null,
  invited_by text not null,
  created_at text not null,
  expires_at text not null default '',
  accepted_by text not null default '',
  accepted_at text not null default ''
);

create table if not exists share_grants (
  id text primary key,
  token text not null unique,
  source_job_id text not null,
  workspace_id text not null,
  status text not null,
  allow_clone integer not null default 0,
  created_by text not null,
  created_at text not null,
  expires_at text not null default '',
  revoked_at text not null default ''
);

create table if not exists audit_events (
  id text primary key,
  workspace_id text not null,
  actor_membership_id text not null default '',
  action text not null,
  resource_id text not null default '',
  detail text not null default '',
  created_at text not null
);

create table if not exists release_requests (
  id text primary key,
  workspace_id text not null,
  document_id text not null,
  document_version integer not null,
  requested_by text not null,
  status text not null,
  submitted_at text not null default '',
  approved_by text not null default '',
  approved_at text not null default '',
  created_at text not null,
  updated_at text not null
);

create table if not exists publications (
  id text primary key,
  workspace_id text not null,
  document_id text not null,
  approval_id text not null,
  kind text not null,
  source_version integer not null,
  published_by text not null,
  created_at text not null
);

create table if not exists callback_events (
  id text primary key,
  workspace_id text not null,
  document_id text not null,
  kind text not null,
  reference text not null,
  status text not null,
  created_at text not null
);

create table if not exists document_labels (
  document_id text not null,
  name text not null,
  value text not null default '',
  category text not null default 'delivery',
  updated_by text not null default '',
  updated_at text not null,
  primary key (document_id, name, category)
);

create table if not exists automation_policies (
  workspace_id text primary key,
  driver text not null,
  use_sandbox integer not null default 1,
  settings_json text not null default '{}',
  updated_at text not null
);

create table if not exists workspace_quotas (
  workspace_id text primary key,
  task_limit integer not null,
  task_used integer not null default 0,
  updated_at text not null
);

create table if not exists quota_reservations (
  id text primary key,
  workspace_id text not null,
  amount integer not null,
  status text not null,
  created_by text not null,
  created_at text not null,
  confirmed_at text not null default ''
);

create table if not exists signing_keys (
  id text primary key,
  workspace_id text not null,
  key_name text not null,
  key_material text not null,
  active integer not null default 1,
  created_at text not null
);

create table if not exists manifest_verifications (
  id text primary key,
  workspace_id text not null,
  key_id text not null,
  reference text not null,
  status text not null,
  created_at text not null
);

create table if not exists usage_records (
  id text primary key,
  workspace_id text not null,
  report_id text not null,
  quantity integer not null,
  reference text not null,
  created_at text not null
);

create table if not exists capacity_leases (
  id text primary key,
  workspace_id text not null,
  resource text not null,
  status text not null,
  created_at text not null,
  completed_at text not null default ''
);

create table if not exists folders (
  id text primary key,
  workspace_id text not null,
  parent_id text not null default '',
  name text not null,
  slug text not null,
  created_by text not null,
  created_at text not null
);

create table if not exists document_versions (
  id text primary key,
  workspace_id text not null,
  document_id text not null,
  version integer not null,
  title text not null,
  body_source text not null,
  visibility text not null,
  created_by text not null,
  created_at text not null
);

create table if not exists comments (
  id text primary key,
  workspace_id text not null,
  document_id text not null,
  parent_id text not null default '',
  author_membership_id text not null,
  body text not null,
  status text not null default 'open',
  created_at text not null
);

create unique index if not exists memberships_workspace_user_idx on memberships(workspace_id, user_id);
create unique index if not exists documents_workspace_slug_idx on documents(workspace_id, slug);
create index if not exists attachments_workspace_idx on attachments(workspace_id, id);
create index if not exists attachments_document_idx on attachments(document_id);
create index if not exists templates_workspace_idx on templates(workspace_id, status);
create index if not exists export_jobs_workspace_idx on export_jobs(workspace_id, created_at);
create index if not exists export_jobs_source_idx on export_jobs(source_job_id);
create index if not exists export_jobs_share_idx on export_jobs(share_grant_id);
create index if not exists export_artifacts_job_idx on export_artifacts(job_id, created_at);
create index if not exists integrations_workspace_idx on integrations(workspace_id, status);
create index if not exists probe_runs_workspace_idx on probe_runs(workspace_id, integration_id);
create index if not exists processing_jobs_queue_idx on processing_jobs(status, available_at, created_at);
create index if not exists processing_jobs_workspace_idx on processing_jobs(workspace_id, created_at);
create index if not exists processing_outbox_queue_idx on processing_outbox(status, available_at, created_at);
create index if not exists artifacts_job_idx on artifacts(job_id, created_at);
create index if not exists artifacts_workspace_idx on artifacts(workspace_id, id);
create index if not exists saved_reports_workspace_idx on saved_reports(workspace_id, status);
create index if not exists export_profiles_workspace_idx on export_profiles(workspace_id, status);
create unique index if not exists template_assets_template_alias_idx on template_assets(template_id, alias);
create index if not exists template_assets_workspace_idx on template_assets(workspace_id, template_id);
create index if not exists template_packages_workspace_idx on template_packages(workspace_id, status);
create index if not exists invitations_workspace_idx on invitations(workspace_id, status);
create index if not exists invitations_email_idx on invitations(email, status);
create index if not exists share_grants_source_idx on share_grants(source_job_id, status);
create index if not exists share_grants_workspace_idx on share_grants(workspace_id, status);
create index if not exists audit_events_workspace_idx on audit_events(workspace_id, created_at, id);
create index if not exists release_requests_workspace_idx on release_requests(workspace_id, status, created_at);
create index if not exists release_requests_document_idx on release_requests(document_id, document_version, status);
create index if not exists publications_workspace_idx on publications(workspace_id, created_at, id);
create index if not exists publications_document_idx on publications(document_id, created_at, id);
create index if not exists callback_events_workspace_idx on callback_events(workspace_id, created_at, id);
create index if not exists document_labels_workspace_idx on document_labels(document_id, category, name);
create index if not exists quota_reservations_workspace_idx on quota_reservations(workspace_id, status, created_at);
create unique index if not exists signing_keys_workspace_name_idx on signing_keys(workspace_id, key_name);
create index if not exists manifest_verifications_workspace_idx on manifest_verifications(workspace_id, created_at, id);
create index if not exists usage_records_workspace_report_idx on usage_records(workspace_id, report_id, created_at);
create index if not exists capacity_leases_workspace_idx on capacity_leases(workspace_id, created_at, id);
create unique index if not exists folders_workspace_parent_slug_idx on folders(workspace_id, parent_id, slug);
create unique index if not exists document_versions_document_version_idx on document_versions(document_id, version);
create index if not exists document_versions_workspace_idx on document_versions(workspace_id, document_id, version);
create index if not exists comments_document_idx on comments(workspace_id, document_id, created_at, id);
