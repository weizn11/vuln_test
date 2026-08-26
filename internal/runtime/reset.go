package runtime

import (
	"os"

	"github.com/wayne/vuln_test/internal/config"
)

func ResetDataRoot(cfg config.Config) error {
	if err := os.RemoveAll(cfg.DataRoot); err != nil {
		return err
	}
	return EnsureRuntimePaths(cfg)
}
