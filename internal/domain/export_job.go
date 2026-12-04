package domain

type ExportJob struct {
	ID           string         `json:"id"`
	WorkspaceID  string         `json:"workspace_id"`
	DocumentID   string         `json:"document_id"`
	RequestedBy  string         `json:"requested_by"`
	Format       string         `json:"format"`
	ProfileName  string         `json:"profile_name"`
	ProfileID    string         `json:"profile_id,omitempty"`
	OutputName   string         `json:"output_name,omitempty"`
	SourceJobID  string         `json:"source_job_id,omitempty"`
	ShareGrantID string         `json:"share_grant_id,omitempty"`
	Parameters   map[string]any `json:"parameters"`
	Status       string         `json:"status"`
	ResultKey    string         `json:"result_key"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    string         `json:"updated_at"`
	FinishedAt   string         `json:"finished_at"`
	Error        string         `json:"error_message"`
}

type ExportArtifact struct {
	ID            string `json:"id"`
	JobID         string `json:"job_id"`
	WorkspaceID   string `json:"workspace_id"`
	StorageKey    string `json:"storage_key"`
	DownloadToken string `json:"-"`
	ContentType   string `json:"content_type"`
	CreatedAt     string `json:"created_at"`
}
