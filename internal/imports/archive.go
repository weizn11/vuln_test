package imports

import (
	"archive/zip"
	"bytes"
	"path/filepath"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/runtime"
)

func UnpackArchive(cfg config.Config, batch domain.ImportBatch) ([]string, error) {
	data, err := runtime.ReadFile(filepath.Join(cfg.DataRoot, batch.StagingKey))
	if err != nil {
		return nil, err
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}

	destRoot := filepath.Join(cfg.UploadsDir, batch.ID)
	var written []string
	for _, file := range reader.File {
		target := filepath.Join(destRoot, file.Name)
		if file.FileInfo().IsDir() {
			if err := runtime.MkdirBusinessDir(cfg, target); err != nil {
				return nil, err
			}
			continue
		}
		src, err := file.Open()
		if err != nil {
			return nil, err
		}
		if err := runtime.WriteBusinessFile(cfg, target, src); err != nil {
			src.Close()
			return nil, err
		}
		src.Close()
		written = append(written, target)
	}
	return written, nil
}
