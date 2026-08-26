package jobs

import (
	"os"
	"path/filepath"

	"github.com/wayne/vuln_test/internal/config"
)

func ReadArtifact(cfg config.Config, artifactKey string) ([]byte, error) {
	target := filepath.Join(cfg.DataRoot, artifactKey)
	return os.ReadFile(target)
}
