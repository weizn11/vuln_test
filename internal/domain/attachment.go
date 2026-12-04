package domain

type Attachment struct {
	ID           string `json:"id"`
	WorkspaceID  string `json:"workspace_id"`
	DocumentID   string `json:"document_id"`
	OriginalName string `json:"original_name"`
	ContentType  string `json:"content_type"`
	StorageKey   string `json:"-"`
	SizeBytes    int64  `json:"size_bytes"`
	Checksum     string `json:"sha256"`
	SourceKind   string `json:"source_kind"`
	CreatedAt    string `json:"created_at"`
}
