package runtime

import (
	"os"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

func ResetDataRoot(cfg config.Config) error {
	if err := os.RemoveAll(cfg.DataRoot); err != nil {
		return err
	}
	return EnsureRuntimePaths(cfg)
}
