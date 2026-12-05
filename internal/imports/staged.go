package imports

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

// Stage stores and expands an attachment archive without creating attachments.
func Stage(db *sql.DB, cfg config.Config, workspaceSlug, memberID, fileName string, archive []byte, importKind string) (domain.ImportBatch, error) {
	workspace, err := store.WorkspaceBySlug(db, workspaceSlug)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if importKind != "attachments" {
		return domain.ImportBatch{}, fmt.Errorf("staged imports require the attachments import kind")
	}
	reader, err := openArchive(archive)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	manifest, found, err := decodeArchiveManifest(reader)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if !found || !hasManifestField(manifest, "attachments") {
		return domain.ImportBatch{}, fmt.Errorf("attachment manifest is required")
	}
	attachments, err := decodeAttachmentManifest(manifest)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if err := validateStagedEntries(db, workspace.ID, attachments); err != nil {
		return domain.ImportBatch{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	archiveName := cleanArchiveName(fileName)
	batchID := "imp-" + uuid.NewString()
	batch := domain.ImportBatch{
		ID:          batchID,
		WorkspaceID: workspace.ID,
		ArchiveName: archiveName,
		SubmittedBy: memberID,
		ImportKind:  importKind,
		StagingKey:  filepath.Join("uploads", "imports", workspaceSlug, batchID, archiveName),
		Manifest:    manifest,
		Status:      "staged",
		CreatedAt:   now,
	}
	archivePath := filepath.Join(cfg.DataRoot, batch.StagingKey)
	if err := runtime.WriteBusinessFile(cfg, archivePath, bytes.NewReader(archive)); err != nil {
		return domain.ImportBatch{}, err
	}
	destRoot := filepath.Join(cfg.UploadsDir, batch.ID)
	if _, err := extractArchive(cfg, reader, destRoot, true); err != nil {
		return domain.ImportBatch{}, err
	}
	for _, entry := range attachments.Attachments {
		source := filepath.Join(destRoot, filepath.FromSlash(entry.Entry))
		info, err := os.Lstat(source)
		if err != nil {
			return domain.ImportBatch{}, err
		}
		if !info.Mode().IsRegular() {
			return domain.ImportBatch{}, fmt.Errorf("attachment entry is not a regular file")
		}
	}
	if err := store.CreateImportBatch(db, batch); err != nil {
		return domain.ImportBatch{}, err
	}
	return batch, nil
}

// LinkStagedResource replaces an extracted regular file with a shared-library reference.
func LinkStagedResource(db *sql.DB, cfg config.Config, batchID, entry, target string) error {
	batch, err := stagedAttachmentBatch(db, batchID)
	if err != nil {
		return err
	}
	if !localArchiveName(entry) {
		return fmt.Errorf("staged entry must use a local relative path")
	}
	targetPath, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	withinLibrary, err := runtime.PathWithin(cfg.SharedLibraryDir, targetPath)
	if err != nil {
		return err
	}
	if !withinLibrary {
		return fmt.Errorf("shared resource must be within the shared library")
	}
	targetInfo, err := os.Stat(targetPath)
	if err != nil {
		return err
	}
	if !targetInfo.Mode().IsRegular() {
		return fmt.Errorf("shared resource is not a regular file")
	}

	stagedRoot := filepath.Join(cfg.UploadsDir, batch.ID)
	stagedEntry := filepath.Join(stagedRoot, filepath.FromSlash(entry))
	withinBatch, err := runtime.PathWithin(stagedRoot, stagedEntry)
	if err != nil {
		return err
	}
	if !withinBatch {
		return fmt.Errorf("staged entry must remain within its import batch")
	}
	info, err := os.Lstat(stagedEntry)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("staged entry is not a regular file")
	}
	if err := os.Remove(stagedEntry); err != nil {
		return err
	}
	return os.Symlink(targetPath, stagedEntry)
}

// FinalizeStaged materializes the attachments in a staged batch.
func FinalizeStaged(db *sql.DB, cfg config.Config, batchID string) ([]string, error) {
	batch, err := stagedAttachmentBatch(db, batchID)
	if err != nil {
		return nil, err
	}
	workspaceSlug, err := workspaceSlugByID(db, batch.WorkspaceID)
	if err != nil {
		return nil, err
	}
	ids, err := finalizeAttachments(db, cfg, batch, workspaceSlug, filepath.Join(cfg.UploadsDir, batch.ID))
	if err != nil {
		return nil, err
	}
	if err := completeStagedBatch(db, batch, ids); err != nil {
		return nil, err
	}
	return ids, nil
}

// FinalizeStagedVersion materializes a staged batch using regular-file handles.
func FinalizeStagedVersion(db *sql.DB, cfg config.Config, batchID string) ([]string, error) {
	batch, err := stagedAttachmentBatch(db, batchID)
	if err != nil {
		return nil, err
	}
	workspaceSlug, err := workspaceSlugByID(db, batch.WorkspaceID)
	if err != nil {
		return nil, err
	}
	manifest, err := decodeAttachmentManifest(batch.Manifest)
	if err != nil {
		return nil, err
	}
	if err := validateStagedEntries(db, batch.WorkspaceID, manifest); err != nil {
		return nil, err
	}

	stagedRoot := filepath.Join(cfg.UploadsDir, batch.ID)
	ids := make([]string, 0, len(manifest.Attachments))
	for _, entry := range manifest.Attachments {
		content, err := readStagedRegularFile(stagedRoot, entry.Entry)
		if err != nil {
			return nil, err
		}
		attachmentID, err := createStagedAttachment(db, cfg, batch, workspaceSlug, entry, content)
		if err != nil {
			return nil, err
		}
		ids = append(ids, attachmentID)
	}
	if err := completeStagedBatch(db, batch, ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func stagedAttachmentBatch(db *sql.DB, batchID string) (domain.ImportBatch, error) {
	batch, err := store.GetImportBatch(db, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if batch.Status != "staged" {
		return domain.ImportBatch{}, fmt.Errorf("import batch is not staged")
	}
	if batch.ImportKind != "attachments" {
		return domain.ImportBatch{}, fmt.Errorf("import batch is not an attachment import")
	}
	return batch, nil
}

func decodeAttachmentManifest(value map[string]any) (AttachmentManifest, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return AttachmentManifest{}, err
	}
	var manifest AttachmentManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return AttachmentManifest{}, fmt.Errorf("decode attachment manifest: %w", err)
	}
	if len(manifest.Attachments) == 0 || len(manifest.Attachments) > MaxArchiveEntries {
		return AttachmentManifest{}, fmt.Errorf("attachment manifest is empty or has too many entries")
	}
	return manifest, nil
}

func validateStagedEntries(db *sql.DB, workspaceID string, manifest AttachmentManifest) error {
	for _, entry := range manifest.Attachments {
		if !localArchiveName(entry.Entry) {
			return fmt.Errorf("attachment entry must use a local relative path")
		}
		if _, err := store.GetDocumentForWorkspace(db, workspaceID, entry.DocumentID); err != nil {
			return err
		}
		outputName := entry.OutputName
		if outputName == "" {
			outputName = filepath.Base(entry.Entry)
		}
		if len(outputName) > 4096 {
			return fmt.Errorf("output name exceeds the size limit")
		}
	}
	return nil
}

func completeStagedBatch(db *sql.DB, batch domain.ImportBatch, attachmentIDs []string) error {
	if batch.Manifest == nil {
		batch.Manifest = map[string]any{}
	}
	batch.Manifest["resource_ids"] = map[string]any{"attachment_ids": attachmentIDs}
	if err := saveBatchManifest(db, batch.ID, batch.Manifest); err != nil {
		return err
	}
	finishedAt := time.Now().UTC().Format(time.RFC3339)
	return store.UpdateImportBatchStatus(db, batch.ID, "completed", finishedAt)
}

func readStagedRegularFile(root, entry string) ([]byte, error) {
	file, err := runtime.OpenRegularWithin(root, filepath.FromSlash(entry))
	if err != nil {
		return nil, err
	}
	info, statErr := file.Stat()
	if statErr != nil {
		_ = file.Close()
		return nil, statErr
	}
	if info.Size() > MaxEntryBytes {
		_ = file.Close()
		return nil, fmt.Errorf("attachment exceeds the size limit")
	}
	content, readErr := io.ReadAll(io.LimitReader(file, MaxEntryBytes+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if int64(len(content)) > MaxEntryBytes {
		return nil, fmt.Errorf("attachment exceeds the size limit")
	}
	return content, nil
}

func createStagedAttachment(db *sql.DB, cfg config.Config, batch domain.ImportBatch, workspaceSlug string, entry AttachmentImport, content []byte) (string, error) {
	outputName := entry.OutputName
	if outputName == "" {
		outputName = filepath.Base(entry.Entry)
	}
	if len(outputName) > 4096 {
		return "", fmt.Errorf("output name exceeds the size limit")
	}
	target := filepath.Join(cfg.StorageDir, workspaceSlug, "attachments", outputName)
	if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(content)); err != nil {
		return "", err
	}
	storageKey, err := filepath.Rel(cfg.DataRoot, target)
	if err != nil {
		return "", err
	}
	displayName := entry.Name
	if displayName == "" {
		displayName = filepath.Base(outputName)
	}
	contentType := entry.ContentType
	if contentType == "" {
		contentType = http.DetectContentType(content)
	}
	checksum := sha256.Sum256(content)
	attachmentID := "att-" + uuid.NewString()
	if err := store.CreateAttachment(db, domain.Attachment{
		ID: attachmentID, WorkspaceID: batch.WorkspaceID, DocumentID: entry.DocumentID,
		OriginalName: displayName, ContentType: contentType, StorageKey: storageKey,
		SizeBytes: int64(len(content)), Checksum: hex.EncodeToString(checksum[:]), SourceKind: "import",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return "", err
	}
	return attachmentID, nil
}
