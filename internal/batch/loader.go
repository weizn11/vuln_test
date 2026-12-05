package batch

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type storeArtifactLoader struct {
	db *sql.DB
}

func (l storeArtifactLoader) Load(ctx context.Context, cfg config.Config, sourceJobID string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", ErrArtifactUnavailable
	}
	if _, err := store.GetProcessingJob(l.db, sourceJobID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", ErrMetadataUnavailable
	}
	artifacts, err := store.ListArtifactsByJob(l.db, sourceJobID)
	if err != nil {
		return "", ErrMetadataUnavailable
	}
	storageKey, contentType, name, err := selectArtifact(l.db, sourceJobID, artifacts)
	if err != nil {
		return "", err
	}
	if !textArtifact(contentType, name, storageKey) {
		return "", ErrTextArtifact
	}
	target, err := artifactPath(cfg.DataRoot, storageKey)
	if err != nil {
		return "", err
	}
	content, err := runtime.ReadFile(target)
	if err != nil {
		return "", ErrNotFound
	}
	if len(content) > MaxContentBytes {
		return "", ErrContentTooLarge
	}
	if !utf8.Valid(content) {
		return "", ErrTextArtifact
	}
	return string(content), nil
}

func selectArtifact(db *sql.DB, sourceJobID string, artifacts []domain.Artifact) (storageKey, contentType, name string, err error) {
	for _, artifact := range artifacts {
		if textArtifact(artifact.ContentType, artifact.Name, artifact.StorageKey) {
			return artifact.StorageKey, artifact.ContentType, artifact.Name, nil
		}
	}
	if len(artifacts) != 0 {
		return "", "", "", ErrTextArtifact
	}
	legacy, err := store.GetExportArtifactByJob(db, sourceJobID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", "", ErrNotFound
		}
		return "", "", "", ErrMetadataUnavailable
	}
	return legacy.StorageKey, legacy.ContentType, filepath.Base(legacy.StorageKey), nil
}

func textArtifact(contentType, name, storageKey string) bool {
	mediaType := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	if mediaType != "" {
		if strings.HasPrefix(mediaType, "text/") {
			return true
		}
		switch mediaType {
		case "application/json", "application/xml", "application/javascript", "application/x-yaml":
			return true
		default:
			return false
		}
	}
	extension := strings.ToLower(filepath.Ext(name))
	if extension == "" {
		extension = strings.ToLower(filepath.Ext(storageKey))
	}
	switch extension {
	case ".txt", ".md", ".csv", ".html", ".htm", ".json", ".xml", ".yaml", ".yml", ".log":
		return true
	default:
		return false
	}
}

func artifactPath(dataRoot, storageKey string) (string, error) {
	if dataRoot == "" || storageKey == "" || filepath.IsAbs(storageKey) {
		return "", ErrArtifactUnavailable
	}
	cleanKey := filepath.Clean(storageKey)
	if cleanKey == "." || cleanKey == ".." || strings.HasPrefix(cleanKey, ".."+string(filepath.Separator)) {
		return "", ErrArtifactUnavailable
	}
	root, err := filepath.Abs(dataRoot)
	if err != nil {
		return "", ErrArtifactUnavailable
	}
	target := filepath.Join(root, cleanKey)
	relative, err := filepath.Rel(root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", ErrArtifactUnavailable
	}
	return target, nil
}
