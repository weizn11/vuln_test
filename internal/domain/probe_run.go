package domain

type ProbeRun struct {
	ID            string `json:"id"`
	IntegrationID string `json:"integration_id"`
	WorkspaceID   string `json:"workspace_id"`
	RequestedBy   string `json:"requested_by"`
	ProbeMode     string `json:"probe_mode"`
	TargetURL     string `json:"target_url"`
	ResultSummary string `json:"result_summary"`
	EvidenceKey   string `json:"evidence_key"`
	Status        string `json:"status"`
}

type IntegrationEndpoint struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Kind        string `json:"kind"`
	DisplayName string `json:"display_name"`
	TargetURL   string `json:"target_url"`
	SharedSecret string `json:"shared_secret"`
	Status      string `json:"status"`
}
