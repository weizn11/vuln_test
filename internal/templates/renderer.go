package templates

import (
	"fmt"
	"path/filepath"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/runtime"
)

func Render(cfg config.Config, entrypoint, partialRef, body string, sample map[string]string) (string, []string, error) {
	target := filepath.Join(cfg.StorageDir, partialRef)
	if sample != nil && sample["partial_ref"] != "" {
		target = filepath.Join(cfg.DataRoot, sample["partial_ref"])
	}
	partialContent, err := runtime.ReadFile(target)
	if err != nil {
		partialContent = []byte("preview footer missing")
	}
	rendered := fmt.Sprintf("entry=%s\nbody=%s\npartial=%s", entrypoint, body, string(partialContent))
	return rendered, nil, nil
}
