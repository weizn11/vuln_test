package domain

type Artifact struct {
	ID          string `json:"id"`
	JobID       string `json:"job_id"`
	WorkspaceID string `json:"workspace_id"`
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	StorageKey  string `json:"-"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	Checksum    string `json:"checksum"`
	CreatedAt   string `json:"created_at"`
}
