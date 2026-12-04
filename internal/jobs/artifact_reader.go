package jobs

import (
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
)

func ReadArtifact(cfg config.Config, artifactKey string) ([]byte, error) {
	target := filepath.Join(cfg.DataRoot, artifactKey)
	return runtime.ReadFile(target)
}
