package jobs

import (
	"os"
	"path/filepath"
	"time"

	"github.com/wayne/vuln_test/internal/domain"
)

func osWriteFile(target string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	return os.WriteFile(target, data, 0o644)
}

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
