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

create index if not exists audit_events_workspace_idx on audit_events(workspace_id, created_at, id);
create index if not exists release_requests_workspace_idx on release_requests(workspace_id, status, created_at);
create index if not exists release_requests_document_idx on release_requests(document_id, document_version, status);
create index if not exists publications_workspace_idx on publications(workspace_id, created_at, id);
create index if not exists publications_document_idx on publications(document_id, created_at, id);
create index if not exists callback_events_workspace_idx on callback_events(workspace_id, created_at, id);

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

create index if not exists document_labels_workspace_idx on document_labels(document_id, category, name);
create index if not exists quota_reservations_workspace_idx on quota_reservations(workspace_id, status, created_at);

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

create unique index if not exists signing_keys_workspace_name_idx on signing_keys(workspace_id, key_name);
create index if not exists manifest_verifications_workspace_idx on manifest_verifications(workspace_id, created_at, id);
create index if not exists usage_records_workspace_report_idx on usage_records(workspace_id, report_id, created_at);
create index if not exists capacity_leases_workspace_idx on capacity_leases(workspace_id, created_at, id);
create unique index if not exists folders_workspace_parent_slug_idx on folders(workspace_id, parent_id, slug);
create unique index if not exists document_versions_document_version_idx on document_versions(document_id, version);
create index if not exists document_versions_workspace_idx on document_versions(workspace_id, document_id, version);
create index if not exists comments_document_idx on comments(workspace_id, document_id, created_at, id);
