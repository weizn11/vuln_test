package imports

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/domain"
)

func UnpackArchive(cfg config.Config, batch domain.ImportBatch) ([]string, error) {
	reader, err := zip.OpenReader(filepath.Join(cfg.DataRoot, batch.StagingKey))
	if err != nil {
		return nil, err
	}
	defer reader.Close()

	destRoot := filepath.Join(cfg.UploadsDir, batch.ID)
	var written []string
	for _, file := range reader.File {
		target := filepath.Join(destRoot, file.Name)
		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return nil, err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return nil, err
		}
		src, err := file.Open()
		if err != nil {
			return nil, err
		}
		dst, err := os.Create(target)
		if err != nil {
			src.Close()
			return nil, err
		}
		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			src.Close()
			return nil, err
		}
		dst.Close()
		src.Close()
		written = append(written, target)
	}
	return written, nil
}
