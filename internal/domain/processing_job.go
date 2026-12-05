package domain

const (
	JobKindImportProcess    = "import.process"
	JobKindExportRender     = "export.render"
	JobKindExportArchive    = "export.archive"
	JobKindExportClone      = "export.clone"
	JobKindReportRender     = "report.render"
	JobKindTemplatePublish  = "template.publish"
	JobKindIntegrationProbe = "integration.probe"
	JobKindAutomationRender = "automation.render"

	JobKindDocumentExport = JobKindExportRender
	JobKindReportExport   = JobKindReportRender
)

type ProcessingJob struct {
	ID          string         `json:"id"`
	WorkspaceID string         `json:"workspace_id"`
	RequestedBy string         `json:"requested_by"`
	Kind        string         `json:"kind"`
	Payload     map[string]any `json:"-"`
	Status      string         `json:"status"`
	ResultKey   string         `json:"result_key,omitempty"`
	Result      map[string]any `json:"result,omitempty"`
	ErrorCode   string         `json:"error_code,omitempty"`
	Error       string         `json:"error_message,omitempty"`
	Attempts    int            `json:"attempts"`
	AvailableAt string         `json:"available_at,omitempty"`
	ClaimedBy   string         `json:"claimed_by,omitempty"`
	ClaimedAt   string         `json:"claimed_at,omitempty"`
	CreatedAt   string         `json:"created_at"`
	StartedAt   string         `json:"started_at,omitempty"`
	FinishedAt  string         `json:"finished_at,omitempty"`
	UpdatedAt   string         `json:"updated_at"`
}
