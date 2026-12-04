package domain

type ShareGrant struct {
	ID          string `json:"id"`
	Token       string `json:"token"`
	SourceJobID string `json:"source_job_id"`
	WorkspaceID string `json:"workspace_id"`
	Status      string `json:"status"`
	AllowClone  bool   `json:"allow_clone"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
	ExpiresAt   string `json:"expires_at"`
	RevokedAt   string `json:"revoked_at,omitempty"`
}
