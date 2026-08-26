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
  status text not null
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
  source_kind text not null
);

create table if not exists templates (
  id text primary key,
  workspace_id text not null,
  name text not null,
  engine text not null,
  entrypoint text not null,
  partial_ref text not null,
  preview_source text not null,
  created_by text not null
);

create table if not exists import_batches (
  id text primary key,
  workspace_id text not null,
  archive_name text not null,
  submitted_by text not null,
  import_kind text not null,
  staging_key text not null,
  status text not null,
  created_at text not null,
  finished_at text not null default ''
);

create table if not exists export_jobs (
  id text primary key,
  workspace_id text not null,
  document_id text not null default '',
  requested_by text not null,
  format text not null,
  profile_name text not null,
  parameter_blob text not null default '{}',
  status text not null,
  result_key text not null default '',
  created_at text not null,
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
  shared_secret text not null default '',
  status text not null
);

create table if not exists probe_runs (
  id text primary key,
  integration_id text not null,
  workspace_id text not null,
  requested_by text not null default '',
  probe_mode text not null,
  target_url text not null,
  result_summary text not null,
  evidence_key text not null,
  status text not null
);
