package jobs

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/domain"
)

func NewExportJob(workspaceID, documentID, requestedBy, format, profile string, parameters map[string]any) domain.ExportJob {
	if parameters == nil {
		parameters = map[string]any{}
	}
	outputName, _ := parameters["output_name"].(string)
	return domain.ExportJob{
		ID:          "job-" + uuid.NewString(),
		WorkspaceID: workspaceID,
		DocumentID:  documentID,
		RequestedBy: requestedBy,
		Format:      format,
		ProfileName: profile,
		OutputName:  outputName,
		Parameters:  parameters,
		Status:      "queued",
		CreatedAt:   storeNow(),
	}
}

func EnsureJob(db *sql.DB, item domain.ExportJob, create func(domain.ExportJob) error) (domain.ExportJob, error) {
	return item, create(item)
}
