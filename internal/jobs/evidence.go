package jobs

import (
	"fmt"
	"path/filepath"
)

func ExportResultKey(jobID string) string {
	return filepath.Join("exports", fmt.Sprintf("%s.txt", jobID))
}
