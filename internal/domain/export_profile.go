package domain

type ExportProfile struct {
	ID              string         `json:"id"`
	WorkspaceID     string         `json:"workspace_id"`
	Name            string         `json:"name"`
	Format          string         `json:"format"`
	ParentID        string         `json:"parent_id,omitempty"`
	CommandTemplate string         `json:"command_template"`
	Settings        map[string]any `json:"settings"`
	Status          string         `json:"status"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       string         `json:"updated_at"`
}
