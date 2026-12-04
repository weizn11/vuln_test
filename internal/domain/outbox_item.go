package domain

type OutboxItem struct {
	ID          string `json:"id"`
	JobID       string `json:"job_id"`
	Status      string `json:"status"`
	AvailableAt string `json:"available_at"`
	ClaimedAt   string `json:"claimed_at,omitempty"`
	CreatedAt   string `json:"created_at"`
}
