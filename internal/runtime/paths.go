package runtime

import (
	"os"
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

func EnsureRuntimePaths(cfg config.Config) error {
	dirs := []string{cfg.DataRoot, cfg.UploadsDir}
	if cfg.SharedLibraryDir != "" {
		dirs = append(dirs, cfg.SharedLibraryDir)
	}
	dirs = append(dirs, cfg.StorageDir, cfg.ExportsDir, cfg.TmpDir)
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func RuntimeSubpaths(cfg config.Config) []string {
	paths := []string{cfg.DBPath, filepath.Join(cfg.UploadsDir)}
	if cfg.SharedLibraryDir != "" {
		paths = append(paths, filepath.Join(cfg.SharedLibraryDir))
	}
	return append(paths, filepath.Join(cfg.StorageDir), filepath.Join(cfg.ExportsDir), filepath.Join(cfg.TmpDir))
}
