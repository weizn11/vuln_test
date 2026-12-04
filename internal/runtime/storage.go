package runtime

import (
	"io"
	"path/filepath"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

func SaveUploadedFile(cfg config.Config, baseDir, fileName string, src io.Reader) (string, int64, error) {
	target := filepath.Join(baseDir, fileName)
	counted := &countingReader{reader: src}
	err := WriteBusinessFile(cfg, target, counted)
	return target, counted.n, err
}

type countingReader struct {
	reader io.Reader
	n      int64
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.n += int64(n)
	return n, err
}
