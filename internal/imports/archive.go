package imports

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	pathpkg "path"
	"path/filepath"
	"strings"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
)

const (
	MaxArchiveBytes   int64 = 32 << 20
	MaxEntryBytes     int64 = 8 << 20
	MaxExpandedBytes  int64 = 32 << 20
	MaxArchiveEntries       = 256
)

// UnpackArchive expands a stored upload into its incoming batch directory.
func UnpackArchive(cfg config.Config, batch domain.ImportBatch) ([]string, error) {
	reader, err := openStoredArchive(cfg, batch)
	if err != nil {
		return nil, err
	}
	return extractArchive(cfg, reader, filepath.Join(cfg.UploadsDir, batch.ID), false)
}

func openStoredArchive(cfg config.Config, batch domain.ImportBatch) (*zip.Reader, error) {
	target := filepath.Join(cfg.DataRoot, batch.StagingKey)
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > MaxArchiveBytes {
		return nil, fmt.Errorf("archive exceeds the size limit or is empty")
	}
	data, err := runtime.ReadFile(target)
	if err != nil {
		return nil, err
	}
	return openArchive(data)
}

func openArchive(data []byte) (*zip.Reader, error) {
	if len(data) == 0 || int64(len(data)) > MaxArchiveBytes {
		return nil, fmt.Errorf("archive exceeds the size limit or is empty")
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("read zip archive: %w", err)
	}
	if len(reader.File) == 0 || len(reader.File) > MaxArchiveEntries {
		return nil, fmt.Errorf("archive has too many entries or is empty")
	}
	return reader, nil
}

func extractArchive(cfg config.Config, reader *zip.Reader, destRoot string, localOnly bool) ([]string, error) {
	var written []string
	var expanded int64
	for _, file := range reader.File {
		if localOnly && !localArchiveName(file.Name) {
			return written, fmt.Errorf("archive entry must use a local relative path")
		}
		target := filepath.Join(destRoot, filepath.FromSlash(file.Name))
		if file.FileInfo().IsDir() {
			if err := runtime.MkdirBusinessDir(cfg, target); err != nil {
				return written, err
			}
			continue
		}
		if !file.Mode().IsRegular() || file.Mode()&os.ModeSymlink != 0 {
			return written, fmt.Errorf("archive entry is not a regular file")
		}
		if file.UncompressedSize64 > uint64(MaxEntryBytes) || file.UncompressedSize64 > uint64(MaxExpandedBytes) {
			return written, fmt.Errorf("archive entry exceeds the size limit")
		}
		src, err := file.Open()
		if err != nil {
			return written, err
		}
		remaining := MaxExpandedBytes - expanded
		limit := MaxEntryBytes
		if remaining < limit {
			limit = remaining
		}
		content, readErr := io.ReadAll(io.LimitReader(src, limit+1))
		closeErr := src.Close()
		if readErr != nil {
			return written, readErr
		}
		if closeErr != nil {
			return written, closeErr
		}
		if int64(len(content)) > limit || int64(len(content)) > MaxEntryBytes {
			return written, fmt.Errorf("archive contents exceed the expanded size limit")
		}
		expanded += int64(len(content))
		if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(content)); err != nil {
			return written, err
		}
		written = append(written, target)
	}
	return written, nil
}

func localArchiveName(name string) bool {
	if name == "" || strings.Contains(name, "\\") || strings.HasPrefix(name, "/") {
		return false
	}
	clean := pathpkg.Clean(name)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../")
}

func readManifestEntry(reader *zip.Reader) ([]byte, bool, error) {
	for _, file := range reader.File {
		if file.Name != "manifest.json" || file.FileInfo().IsDir() {
			continue
		}
		if !file.Mode().IsRegular() || file.UncompressedSize64 > uint64(MaxManifestBytes) {
			return nil, true, fmt.Errorf("manifest exceeds the size limit or is not a regular file")
		}
		src, err := file.Open()
		if err != nil {
			return nil, true, err
		}
		data, readErr := io.ReadAll(io.LimitReader(src, MaxManifestBytes+1))
		closeErr := src.Close()
		if readErr != nil {
			return nil, true, readErr
		}
		if closeErr != nil {
			return nil, true, closeErr
		}
		if len(data) == 0 || int64(len(data)) > MaxManifestBytes {
			return nil, true, fmt.Errorf("manifest exceeds the size limit or is empty")
		}
		return data, true, nil
	}
	return nil, false, nil
}
