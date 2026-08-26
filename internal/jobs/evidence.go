package jobs

import (
	"fmt"
	"path/filepath"
)

func ExportResultKey(jobID string) string {
	return filepath.Join("exports", fmt.Sprintf("%s.txt", jobID))
}

func EvidenceKey(scope, fileName string) string {
	return filepath.Join("tmp", "evidence", scope, fileName)
}
