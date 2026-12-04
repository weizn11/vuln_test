package imports

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
	"github.com/weizn11/atlas-local-docs/internal/templates"
)

const MaxManifestBytes int64 = 1 << 20

// AttachmentManifest describes the logical documents and files in an import.
type AttachmentManifest struct {
	Attachments []AttachmentImport `json:"attachments"`
}

// AttachmentImport associates a safely extracted entry with an output file.
type AttachmentImport struct {
	Entry       string `json:"entry"`
	DocumentID  string `json:"document_id"`
	OutputName  string `json:"output_name,omitempty"`
	Name        string `json:"name,omitempty"`
	ContentType string `json:"content_type,omitempty"`
}

// Submit stores and applies a workspace archive using the synchronous
// compatibility flow used by the existing HTTP API.
func Submit(db *sql.DB, cfg config.Config, workspaceSlug, submittedBy, importKind, archiveName string, body []byte) (domain.ImportBatch, error) {
	workspace, err := store.WorkspaceBySlug(db, workspaceSlug)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if !supportedImportKind(importKind) {
		return domain.ImportBatch{}, fmt.Errorf("unsupported import kind")
	}
	reader, err := openArchive(body)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	manifest, hasManifest, err := decodeArchiveManifest(reader)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	archiveName = cleanArchiveName(archiveName)
	batchID := "imp-" + uuid.NewString()
	item := domain.ImportBatch{
		ID:          batchID,
		WorkspaceID: workspace.ID,
		ArchiveName: archiveName,
		SubmittedBy: submittedBy,
		ImportKind:  importKind,
		StagingKey:  filepath.Join("uploads", "imports", workspaceSlug, batchID, archiveName),
		Manifest:    manifest,
		Status:      "uploaded",
		CreatedAt:   now,
	}
	if hasManifest && importKind == "templates" && isPackageManifest(manifest) {
		packageID := "pkg-" + uuid.NewString()
		item.Manifest["resource_ids"] = map[string]any{"package_id": packageID}
	}
	target := filepath.Join(cfg.DataRoot, item.StagingKey)
	if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(body)); err != nil {
		return domain.ImportBatch{}, err
	}
	if err := store.CreateImportBatch(db, item); err != nil {
		return domain.ImportBatch{}, err
	}
	item, err = ProcessBatch(db, cfg, item.ID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	return item, nil
}

// ProcessBatch reloads and applies a persisted import. Job state and artifact
// metadata remain the responsibility of the processing coordinator.
func ProcessBatch(db *sql.DB, cfg config.Config, batchID string) (domain.ImportBatch, error) {
	item, err := store.GetImportBatch(db, batchID)
	if err != nil {
		return domain.ImportBatch{}, err
	}
	if item.Status == "applied" {
		return item, nil
	}
	item, err = applyBatch(db, cfg, item)
	finishedAt := time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		_ = store.UpdateImportBatchResult(db, item.ID, "failed", finishedAt, err.Error())
		return item, err
	}
	item.Status = "applied"
	item.FinishedAt = finishedAt
	item.Error = ""
	if err := store.UpdateImportBatchResult(db, item.ID, item.Status, item.FinishedAt, ""); err != nil {
		return domain.ImportBatch{}, err
	}
	return item, nil
}

// ImportTemplatePackage imports a package and returns its persisted resource.
func ImportTemplatePackage(db *sql.DB, cfg config.Config, workspaceSlug, submittedBy, archiveName string, body []byte) (domain.ImportBatch, domain.TemplatePackage, error) {
	batch, err := Submit(db, cfg, workspaceSlug, submittedBy, "templates", archiveName, body)
	if err != nil {
		return domain.ImportBatch{}, domain.TemplatePackage{}, err
	}
	packageID := packageIDFromManifest(batch.Manifest)
	if packageID == "" {
		return batch, domain.TemplatePackage{}, fmt.Errorf("archive does not contain a template package manifest")
	}
	pkg, err := store.GetTemplatePackageForWorkspace(db, batch.WorkspaceID, packageID)
	return batch, pkg, err
}

func applyBatch(db *sql.DB, cfg config.Config, item domain.ImportBatch) (domain.ImportBatch, error) {
	reader, err := openStoredArchive(cfg, item)
	if err != nil {
		return item, err
	}
	manifest, hasManifest, err := decodeArchiveManifest(reader)
	if err != nil {
		return item, err
	}
	if hasManifest {
		if resources, ok := item.Manifest["resource_ids"]; ok {
			manifest["resource_ids"] = resources
		}
		item.Manifest = manifest
	}
	workspaceSlug, err := workspaceSlugByID(db, item.WorkspaceID)
	if err != nil {
		return item, err
	}

	if hasManifest && item.ImportKind == "templates" && isPackageManifest(item.Manifest) {
		return applyTemplatePackage(db, cfg, item, reader)
	}
	if hasManifest && item.ImportKind == "attachments" && hasManifestField(item.Manifest, "attachments") {
		destRoot := filepath.Join(cfg.UploadsDir, item.ID)
		if _, err := extractArchive(cfg, reader, destRoot, true); err != nil {
			return item, err
		}
		ids, err := finalizeAttachments(db, cfg, item, workspaceSlug, destRoot)
		if err != nil {
			return item, err
		}
		item.Manifest["resource_ids"] = map[string]any{"attachment_ids": ids}
		if err := saveBatchManifest(db, item.ID, item.Manifest); err != nil {
			return item, err
		}
		return item, nil
	}
	destRoot := filepath.Join(cfg.UploadsDir, item.ID)
	if item.ImportKind == "templates" {
		destRoot = filepath.Join(cfg.StorageDir, workspaceSlug)
	}
	_, err = extractArchive(cfg, reader, destRoot, false)
	return item, err
}

func applyTemplatePackage(db *sql.DB, cfg config.Config, item domain.ImportBatch, reader *zip.Reader) (domain.ImportBatch, error) {
	manifestData, _, err := readManifestEntry(reader)
	if err != nil {
		return item, err
	}
	manifest, _, err := templates.ParsePackageManifest(manifestData)
	if err != nil {
		return item, err
	}
	packageID := packageIDFromManifest(item.Manifest)
	if packageID == "" {
		packageID = "pkg-" + uuid.NewString()
		item.Manifest["resource_ids"] = map[string]any{"package_id": packageID}
	}
	storageKey := filepath.Join("storage", "bundles", packageID, "source")
	destRoot := filepath.Join(cfg.DataRoot, storageKey)
	if _, err := extractArchive(cfg, reader, destRoot, true); err != nil {
		return item, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	pkg, err := store.GetTemplatePackageForWorkspace(db, item.WorkspaceID, packageID)
	if errors.Is(err, sql.ErrNoRows) {
		pkg = domain.TemplatePackage{
			ID: packageID, WorkspaceID: item.WorkspaceID, Name: manifest.Name, Manifest: item.Manifest,
			StorageKey: storageKey, Status: "draft", CreatedBy: item.SubmittedBy, CreatedAt: now, UpdatedAt: now,
		}
		err = store.CreateTemplatePackage(db, pkg)
	} else if err == nil {
		pkg.Name = manifest.Name
		pkg.Manifest = item.Manifest
		pkg.StorageKey = storageKey
		pkg.Status = "draft"
		pkg.UpdatedAt = now
		err = store.UpdateTemplatePackage(db, pkg)
	}
	if err != nil {
		return item, err
	}
	if err := saveBatchManifest(db, item.ID, item.Manifest); err != nil {
		return item, err
	}
	return item, nil
}

func finalizeAttachments(db *sql.DB, cfg config.Config, batch domain.ImportBatch, workspaceSlug, destRoot string) ([]string, error) {
	data, err := json.Marshal(batch.Manifest)
	if err != nil {
		return nil, err
	}
	var manifest AttachmentManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("decode attachment manifest: %w", err)
	}
	if len(manifest.Attachments) == 0 || len(manifest.Attachments) > MaxArchiveEntries {
		return nil, fmt.Errorf("attachment manifest is empty or has too many entries")
	}
	ids := make([]string, 0, len(manifest.Attachments))
	for _, entry := range manifest.Attachments {
		if !localArchiveName(entry.Entry) {
			return nil, fmt.Errorf("attachment entry must use a local relative path")
		}
		if _, err := store.GetDocumentForWorkspace(db, batch.WorkspaceID, entry.DocumentID); err != nil {
			return nil, err
		}
		source := filepath.Join(destRoot, filepath.FromSlash(entry.Entry))
		info, err := os.Stat(source)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("attachment source is not a regular file")
		}
		if info.Size() > MaxEntryBytes {
			return nil, fmt.Errorf("attachment exceeds the size limit")
		}
		content, err := runtime.ReadFile(source)
		if err != nil {
			return nil, err
		}
		outputName := entry.OutputName
		if outputName == "" {
			outputName = filepath.Base(entry.Entry)
		}
		if len(outputName) > 4096 {
			return nil, fmt.Errorf("output name exceeds the size limit")
		}
		target := filepath.Join(cfg.StorageDir, workspaceSlug, "attachments", outputName)
		if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(content)); err != nil {
			return nil, err
		}
		storageKey, err := filepath.Rel(cfg.DataRoot, target)
		if err != nil {
			return nil, err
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
			return nil, err
		}
		ids = append(ids, attachmentID)
	}
	return ids, nil
}

func decodeArchiveManifest(reader *zip.Reader) (map[string]any, bool, error) {
	data, found, err := readManifestEntry(reader)
	if err != nil || !found {
		return map[string]any{}, found, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var manifest map[string]any
	if err := decoder.Decode(&manifest); err != nil {
		return nil, true, fmt.Errorf("decode import manifest: %w", err)
	}
	if manifest == nil {
		return nil, true, fmt.Errorf("import manifest must be an object")
	}
	return manifest, true, nil
}

func isPackageManifest(manifest map[string]any) bool {
	return hasManifestField(manifest, "name") && hasManifestField(manifest, "entrypoint")
}

func hasManifestField(manifest map[string]any, name string) bool {
	value, ok := manifest[name]
	return ok && value != nil
}

func packageIDFromManifest(manifest map[string]any) string {
	resources, _ := manifest["resource_ids"].(map[string]any)
	value, _ := resources["package_id"].(string)
	return value
}

func cleanArchiveName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	if name == "" || name == "." || name == "/" || len(name) > 255 {
		return "archive.zip"
	}
	return name
}

func supportedImportKind(kind string) bool {
	return kind == "attachments" || kind == "templates" || kind == "documents"
}
