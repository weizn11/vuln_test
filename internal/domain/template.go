package domain

type Template struct {
	ID            string `json:"id"`
	WorkspaceID   string `json:"workspace_id"`
	Name          string `json:"name"`
	Engine        string `json:"engine"`
	Entrypoint    string `json:"entrypoint"`
	PartialRef    string `json:"partial_ref"`
	Content       string `json:"content"`
	PreviewSource string `json:"preview_source"`
	CreatedBy     string `json:"created_by"`
	Kind          string `json:"kind"`
	ParentID      string `json:"parent_id,omitempty"`
	Status        string `json:"status"`
	Version       int    `json:"version"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}
