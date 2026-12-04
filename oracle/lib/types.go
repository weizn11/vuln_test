package lib

type DocumentView struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Workspace   string `json:"workspace_slug"`
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	BodySource  string `json:"body_source"`
	TemplateID  string `json:"template_id"`
	Visibility  string `json:"visibility"`
	Status      string `json:"status"`
	Version     int    `json:"version"`
}

type DocumentList struct {
	Items []DocumentView `json:"items"`
}

type MemberView struct {
	ID            string `json:"id"`
	UserID        string `json:"user_id"`
	Role          string `json:"role"`
	Title         string `json:"title"`
	Status        string `json:"status"`
	WorkspaceSlug string `json:"workspace_slug"`
}

type InvitationView struct {
	ID            string `json:"id"`
	Token         string `json:"token"`
	Email         string `json:"email"`
	WorkspaceSlug string `json:"workspace_slug"`
	Role          string `json:"role"`
	Status        string `json:"status"`
}

type TemplateView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	ParentID string `json:"parent_template_id"`
	Source   string `json:"source"`
	Status   string `json:"status"`
}

type PreviewView struct {
	TemplateID string   `json:"template_id"`
	DocumentID string   `json:"document_id"`
	Rendered   string   `json:"rendered"`
	Warnings   []string `json:"warnings"`
}

type AttachmentView struct {
	ID           string `json:"id"`
	DocumentID   string `json:"document_id"`
	OriginalName string `json:"original_name"`
}

type ArtifactView struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
	SHA256      string `json:"sha256"`
}

type JobResult struct {
	ResourceID    string         `json:"resource_id"`
	Summary       string         `json:"summary"`
	ProbeID       string         `json:"probe_id"`
	IntegrationID string         `json:"integration_id"`
	ResultSummary string         `json:"result_summary"`
	Artifacts     []ArtifactView `json:"artifacts"`
}

type JobError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type JobView struct {
	ID            string     `json:"id"`
	Kind          string     `json:"kind"`
	Status        string     `json:"status"`
	WorkspaceSlug string     `json:"workspace_slug"`
	RequestedBy   string     `json:"requested_by"`
	ResultReady   bool       `json:"result_ready"`
	Result        *JobResult `json:"result"`
	Error         *JobError  `json:"error"`
}

type ImportView struct {
	ID          string `json:"id"`
	ImportKind  string `json:"import_kind"`
	Status      string `json:"status"`
	ResourceIDs struct {
		PackageID     string   `json:"package_id"`
		AttachmentIDs []string `json:"attachment_ids"`
	} `json:"resource_ids"`
	Job *JobView `json:"job"`
}

type ProbeView struct {
	ID             string `json:"id"`
	IntegrationID  string `json:"integration_id"`
	JobID          string `json:"job_id"`
	Status         string `json:"status"`
	ResultSummary  string `json:"result_summary"`
	ResponseStatus int    `json:"response_status"`
}

type ProbeList struct {
	Items []ProbeView `json:"items"`
}

type IntegrationView struct {
	ID        string         `json:"id"`
	Status    string         `json:"status"`
	TargetURL string         `json:"target_url"`
	Schedule  map[string]any `json:"schedule"`
	Job       *JobView       `json:"job"`
}

type ShareView struct {
	ID         string `json:"id"`
	Token      string `json:"token"`
	ShareToken string `json:"share_token"`
	AllowClone bool   `json:"allow_clone"`
	Status     string `json:"status"`
}

func (s ShareView) EffectiveToken() string {
	if s.ShareToken != "" {
		return s.ShareToken
	}
	return s.Token
}
