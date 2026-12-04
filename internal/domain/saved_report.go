package domain

type ReportFilter struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    any    `json:"value"`
}

type SavedReport struct {
	ID          string         `json:"id"`
	WorkspaceID string         `json:"workspace_id"`
	Name        string         `json:"name"`
	CreatedBy   string         `json:"created_by"`
	Filter      map[string]any `json:"filter"`
	Filters     []ReportFilter `json:"filters"`
	Format      string         `json:"format"`
	OutputName  string         `json:"output_name"`
	Schedule    string         `json:"schedule"`
	Status      string         `json:"status"`
	Version     int            `json:"version"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
}
