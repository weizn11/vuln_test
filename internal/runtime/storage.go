package runtime

import (
	"bytes"
	"io"
	"path/filepath"

	"github.com/wayne/vuln_test/internal/config"
)

func SaveUploadedFile(cfg config.Config, baseDir, fileName string, src io.Reader) (string, int64, error) {
	target := filepath.Join(baseDir, fileName)
	data, err := io.ReadAll(src)
	if err != nil {
		return "", 0, err
	}
	err = WriteBusinessFile(cfg, target, bytes.NewReader(data))
	return target, int64(len(data)), err
}
