package jobs

import (
	"path/filepath"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/runtime"
)

func ReadArtifact(cfg config.Config, artifactKey string) ([]byte, error) {
	target := filepath.Join(cfg.DataRoot, artifactKey)
	return runtime.ReadFile(target)
}
