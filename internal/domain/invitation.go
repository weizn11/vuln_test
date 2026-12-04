package domain

type Invitation struct {
	ID          string `json:"id"`
	Token       string `json:"token"`
	Email       string `json:"email"`
	WorkspaceID string `json:"workspace_id"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	InvitedBy   string `json:"invited_by"`
	CreatedAt   string `json:"created_at"`
	ExpiresAt   string `json:"expires_at"`
	AcceptedBy  string `json:"accepted_by,omitempty"`
	AcceptedAt  string `json:"accepted_at,omitempty"`
}
