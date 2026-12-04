package domain

type TemplatePackage struct {
	ID          string         `json:"id"`
	WorkspaceID string         `json:"workspace_id"`
	Name        string         `json:"name"`
	Manifest    map[string]any `json:"manifest"`
	StorageKey  string         `json:"-"`
	Status      string         `json:"status"`
	CreatedBy   string         `json:"created_by"`
	CreatedAt   string         `json:"created_at"`
	UpdatedAt   string         `json:"updated_at"`
	PublishedAt string         `json:"published_at,omitempty"`
}
