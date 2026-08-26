package domain

type Template struct {
	ID            string `json:"id"`
	WorkspaceID   string `json:"workspace_id"`
	Name          string `json:"name"`
	Engine        string `json:"engine"`
	Entrypoint    string `json:"entrypoint"`
	PartialRef    string `json:"partial_ref"`
	PreviewSource string `json:"preview_source"`
	CreatedBy     string `json:"created_by"`
}
