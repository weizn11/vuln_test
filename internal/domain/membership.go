package domain

type Membership struct {
	ID              string         `json:"id"`
	WorkspaceID     string         `json:"workspace_id"`
	UserID          string         `json:"user_id"`
	Role            string         `json:"role"`
	Profile         map[string]any `json:"profile"`
	Status          string         `json:"status"`
	Title           string         `json:"title"`
	Preferences     map[string]any `json:"preferences"`
	WorkspaceSlug   string         `json:"workspace_slug,omitempty"`
	WorkspaceName   string         `json:"workspace_name,omitempty"`
	UserEmail       string         `json:"user_email,omitempty"`
	UserDisplayName string         `json:"user_display_name,omitempty"`
}
