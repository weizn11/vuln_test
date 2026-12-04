package domain

type TemplateAsset struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	TemplateID  string `json:"template_id"`
	Alias       string `json:"alias"`
	SourceRef   string `json:"source_ref"`
	AssetKind   string `json:"asset_kind"`
	Version     int    `json:"version"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}
