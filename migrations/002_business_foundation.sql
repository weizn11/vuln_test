alter table memberships add column role_version integer not null default 1;

alter table documents add column version integer not null default 1;
alter table documents add column created_at text not null default '';
alter table documents add column updated_at text not null default '';

alter table attachments add column created_at text not null default '';

alter table templates add column kind text not null default 'document';
alter table templates add column parent_id text not null default '';
alter table templates add column content text not null default '';
alter table templates add column status text not null default 'active';
alter table templates add column version integer not null default 1;
alter table templates add column created_at text not null default '';
alter table templates add column updated_at text not null default '';

alter table import_batches add column manifest_json text not null default '{}';
alter table import_batches add column error_message text not null default '';

alter table export_jobs add column profile_id text not null default '';
alter table export_jobs add column output_name text not null default '';
alter table export_jobs add column source_job_id text not null default '';
alter table export_jobs add column share_grant_id text not null default '';
alter table export_jobs add column updated_at text not null default '';

alter table integrations add column allow_origin text not null default '';
alter table integrations add column secret_ref text not null default '';
alter table integrations add column probe_mode text not null default 'summary';
alter table integrations add column schedule_json text not null default '{}';
alter table integrations add column created_at text not null default '';
alter table integrations add column updated_at text not null default '';

alter table probe_runs add column job_id text not null default '';
alter table probe_runs add column response_status integer not null default 0;
alter table probe_runs add column created_at text not null default '';
alter table probe_runs add column started_at text not null default '';
alter table probe_runs add column finished_at text not null default '';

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
