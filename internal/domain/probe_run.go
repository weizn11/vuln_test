package domain

type ProbeRun struct {
	ID             string `json:"id"`
	IntegrationID  string `json:"integration_id"`
	JobID          string `json:"job_id,omitempty"`
	WorkspaceID    string `json:"workspace_id"`
	RequestedBy    string `json:"requested_by"`
	ProbeMode      string `json:"probe_mode"`
	TargetURL      string `json:"target_url"`
	ResultSummary  string `json:"result_summary"`
	EvidenceKey    string `json:"evidence_key"`
	Status         string `json:"status"`
	ResponseStatus int    `json:"response_status,omitempty"`
	CreatedAt      string `json:"created_at"`
	StartedAt      string `json:"started_at,omitempty"`
	FinishedAt     string `json:"finished_at,omitempty"`
}

type IntegrationEndpoint struct {
	ID           string         `json:"id"`
	WorkspaceID  string         `json:"workspace_id"`
	Kind         string         `json:"kind"`
	DisplayName  string         `json:"display_name"`
	TargetURL    string         `json:"target_url"`
	AllowOrigin  string         `json:"allow_origin"`
	SecretRef    string         `json:"-"`
	SharedSecret string         `json:"-"`
	ProbeMode    string         `json:"probe_mode"`
	Schedule     map[string]any `json:"schedule"`
	Status       string         `json:"status"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    string         `json:"updated_at"`
}
