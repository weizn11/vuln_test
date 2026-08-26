package jobs

import (
	"database/sql"
	"time"

	"github.com/wayne/vuln_test/internal/domain"
)

func NewExportJob(workspaceID, documentID, requestedBy, format, profile string, parameters map[string]any) domain.ExportJob {
	return domain.ExportJob{
		ID:          "job-" + time.Now().UTC().Format("20060102150405.000000000"),
		WorkspaceID: workspaceID,
		DocumentID:  documentID,
		RequestedBy: requestedBy,
		Format:      format,
		ProfileName: profile,
		Parameters:  parameters,
		Status:      "queued",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
}

func EnsureJob(db *sql.DB, item domain.ExportJob, create func(domain.ExportJob) error) (domain.ExportJob, error) {
	return item, create(item)
}
