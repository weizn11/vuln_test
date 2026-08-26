package runtime

import (
	"io"
	"os"
	"path/filepath"
)

func SaveUploadedFile(baseDir, fileName string, src io.Reader) (string, int64, error) {
	target := filepath.Join(baseDir, fileName)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", 0, err
	}
	f, err := os.Create(target)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	n, err := io.Copy(f, src)
	return target, n, err
}
