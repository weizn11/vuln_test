package jobs

import (
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

func storeNow() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func storeExportArtifact(jobID, workspaceID, key string) domain.ExportArtifact {
	return domain.ExportArtifact{
		ID:            "artifact-" + jobID,
		JobID:         jobID,
		WorkspaceID:   workspaceID,
		StorageKey:    key,
		DownloadToken: "dl-" + jobID,
		ContentType:   "text/plain; charset=utf-8",
		CreatedAt:     storeNow(),
	}
}
