package runtime

import (
	"os"
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

func EnsureRuntimePaths(cfg config.Config) error {
	for _, dir := range []string{cfg.DataRoot, cfg.UploadsDir, cfg.StorageDir, cfg.ExportsDir, cfg.TmpDir} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func RuntimeSubpaths(cfg config.Config) []string {
	return []string{
		cfg.DBPath,
		filepath.Join(cfg.UploadsDir),
		filepath.Join(cfg.StorageDir),
		filepath.Join(cfg.ExportsDir),
		filepath.Join(cfg.TmpDir),
	}
}
