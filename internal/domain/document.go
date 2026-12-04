package domain

type Document struct {
	ID                string `json:"id"`
	WorkspaceID       string `json:"workspace_id"`
	WorkspaceSlug     string `json:"workspace_slug,omitempty"`
	Slug              string `json:"slug"`
	Title             string `json:"title"`
	BodySource        string `json:"body_source"`
	TemplateID        string `json:"template_id"`
	OwnerMembershipID string `json:"owner_membership_id"`
	Visibility        string `json:"visibility"`
	Status            string `json:"status"`
	Version           int    `json:"version"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}
