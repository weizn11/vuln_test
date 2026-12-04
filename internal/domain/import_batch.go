package domain

type ImportBatch struct {
	ID          string         `json:"id"`
	WorkspaceID string         `json:"workspace_id"`
	ArchiveName string         `json:"archive_name"`
	SubmittedBy string         `json:"submitted_by"`
	ImportKind  string         `json:"import_kind"`
	StagingKey  string         `json:"staging_key"`
	Manifest    map[string]any `json:"manifest"`
	Status      string         `json:"status"`
	CreatedAt   string         `json:"created_at"`
	FinishedAt  string         `json:"finished_at"`
	Error       string         `json:"error_message,omitempty"`
}
