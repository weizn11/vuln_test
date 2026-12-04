package templates

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	maxTemplateSourceBytes = 1 << 20
	maxTemplateNameBytes   = 200
	maxReferenceBytes      = 4096
	maxTemplateParents     = 32
)

var assetAliasPattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)

// CreateTemplate validates and stores a template in the selected workspace.
func CreateTemplate(db *sql.DB, workspaceSlug, createdBy string, item domain.Template) (domain.Template, error) {
	workspace, err := store.WorkspaceBySlug(db, workspaceSlug)
	if err != nil {
		return domain.Template{}, err
	}
	item.ID = "tpl-" + uuid.NewString()
	item.WorkspaceID = workspace.ID
	item.CreatedBy = createdBy
	item.Version = 1
	item.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	item.UpdatedAt = item.CreatedAt
	setTemplateDefaults(&item)
	if err := validateTemplate(db, item); err != nil {
		return domain.Template{}, err
	}
	if err := store.CreateTemplate(db, item); err != nil {
		return domain.Template{}, err
	}
	return item, nil
}

// UpdateTemplate replaces the editable definition while preserving its identity.
func UpdateTemplate(db *sql.DB, workspaceSlug, templateID string, item domain.Template) (domain.Template, error) {
	current, err := store.GetTemplate(db, workspaceSlug, templateID)
	if err != nil {
		return domain.Template{}, err
	}
	item.ID = current.ID
	item.WorkspaceID = current.WorkspaceID
	item.CreatedBy = current.CreatedBy
	item.CreatedAt = current.CreatedAt
	item.Version = current.Version + 1
	item.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	setTemplateDefaults(&item)
	if err := validateTemplate(db, item); err != nil {
		return domain.Template{}, err
	}
	if err := store.UpdateTemplate(db, item); err != nil {
		return domain.Template{}, err
	}
	return item, nil
}

// SaveAsset creates or updates a named resource on a workspace template.
func SaveAsset(db *sql.DB, workspaceSlug, templateID, alias, createdBy, sourceRef string) (domain.TemplateAsset, error) {
	tpl, err := store.GetTemplate(db, workspaceSlug, templateID)
	if err != nil {
		return domain.TemplateAsset{}, err
	}
	alias = strings.TrimSpace(alias)
	sourceRef = strings.TrimSpace(sourceRef)
	if !assetAliasPattern.MatchString(alias) {
		return domain.TemplateAsset{}, fmt.Errorf("invalid asset alias")
	}
	if sourceRef == "" || len(sourceRef) > maxReferenceBytes {
		return domain.TemplateAsset{}, fmt.Errorf("invalid asset source reference")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	asset, err := store.GetTemplateAsset(db, tpl.ID, alias)
	switch {
	case err == nil:
		asset.SourceRef = sourceRef
		asset.Version++
		asset.UpdatedAt = now
		if asset.AssetKind == "" {
			asset.AssetKind = "partial"
		}
		if err := store.UpdateTemplateAsset(db, asset); err != nil {
			return domain.TemplateAsset{}, err
		}
		return asset, nil
	case !errors.Is(err, sql.ErrNoRows):
		return domain.TemplateAsset{}, err
	}
	asset = domain.TemplateAsset{
		ID:          "asset-" + uuid.NewString(),
		WorkspaceID: tpl.WorkspaceID,
		TemplateID:  tpl.ID,
		Alias:       alias,
		SourceRef:   sourceRef,
		AssetKind:   "partial",
		Version:     1,
		CreatedBy:   createdBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := store.CreateTemplateAsset(db, asset); err != nil {
		return domain.TemplateAsset{}, err
	}
	return asset, nil
}

// PutAsset is a compatibility wrapper for resource-oriented callers.
func PutAsset(db *sql.DB, workspaceSlug, templateID, alias, createdBy, sourceRef string) (domain.TemplateAsset, error) {
	return SaveAsset(db, workspaceSlug, templateID, alias, createdBy, sourceRef)
}

// Preview renders a saved template against a document and optional sample inputs.
func Preview(db *sql.DB, cfg config.Config, workspaceSlug, templateID, documentID string, sample map[string]string) (string, []string, error) {
	tpl, err := store.GetTemplate(db, workspaceSlug, templateID)
	if err != nil {
		return "", nil, err
	}
	doc, err := store.GetDocument(db, workspaceSlug, documentID)
	if err != nil {
		return "", nil, err
	}
	resolved, err := resolveTemplate(db, tpl)
	if err != nil {
		return "", nil, err
	}
	assets, err := store.ListTemplateAssets(db, tpl.ID)
	if err != nil {
		return "", nil, err
	}
	return renderPreview(db, cfg, resolved, doc, assets, sample)
}

func setTemplateDefaults(item *domain.Template) {
	item.Name = strings.TrimSpace(item.Name)
	item.Engine = strings.TrimSpace(item.Engine)
	item.Kind = strings.TrimSpace(strings.ToLower(item.Kind))
	item.Status = strings.TrimSpace(strings.ToLower(item.Status))
	if item.Engine == "" {
		item.Engine = "text-template"
	}
	if item.Kind == "" {
		item.Kind = "document"
	}
	if item.Status == "" {
		item.Status = "active"
	}
	if item.Entrypoint == "" {
		item.Entrypoint = "builtin/layout.tmpl"
	}
}

func validateTemplate(db *sql.DB, item domain.Template) error {
	if item.Name == "" || len(item.Name) > maxTemplateNameBytes {
		return fmt.Errorf("invalid template name")
	}
	if item.Engine != "text-template" {
		return fmt.Errorf("unsupported template engine")
	}
	if item.Kind != "document" && item.Kind != "delivery" {
		return fmt.Errorf("unsupported template kind")
	}
	if len(item.Content) > maxTemplateSourceBytes || len(item.PreviewSource) > maxTemplateSourceBytes {
		return fmt.Errorf("template source exceeds the size limit")
	}
	if len(item.PartialRef) > maxReferenceBytes {
		return fmt.Errorf("partial reference exceeds the size limit")
	}
	if item.ParentID != "" {
		if item.ParentID == item.ID {
			return fmt.Errorf("template parent cycle")
		}
		if _, err := store.GetTemplateForWorkspace(db, item.WorkspaceID, item.ParentID); err != nil {
			return fmt.Errorf("load parent template: %w", err)
		}
		seen := map[string]bool{item.ID: true}
		parentID := item.ParentID
		for depth := 0; parentID != ""; depth++ {
			if depth >= maxTemplateParents || seen[parentID] {
				return fmt.Errorf("template inheritance is too deep or cyclic")
			}
			seen[parentID] = true
			parent, err := store.GetTemplateForWorkspace(db, item.WorkspaceID, parentID)
			if err != nil {
				return fmt.Errorf("load parent template: %w", err)
			}
			parentID = parent.ParentID
		}
	}
	if err := validateSource(item.Content); err != nil {
		return err
	}
	return validateSource(item.PreviewSource)
}

type resolvedTemplate struct {
	template       domain.Template
	sources        []string
	partialRef     string
	deliveryHelper bool
}

func resolveTemplate(db *sql.DB, leaf domain.Template) (resolvedTemplate, error) {
	chain := make([]domain.Template, 0, 4)
	seen := make(map[string]bool)
	current := leaf
	deliveryHelper := false
	for depth := 0; ; depth++ {
		if depth >= maxTemplateParents || seen[current.ID] {
			return resolvedTemplate{}, fmt.Errorf("template inheritance is too deep or cyclic")
		}
		seen[current.ID] = true
		chain = append(chain, current)
		if strings.EqualFold(current.Kind, "delivery") {
			deliveryHelper = true
		}
		if current.ParentID == "" {
			break
		}
		parent, err := store.GetTemplateForWorkspace(db, leaf.WorkspaceID, current.ParentID)
		if err != nil {
			return resolvedTemplate{}, fmt.Errorf("load parent template: %w", err)
		}
		current = parent
	}
	resolved := resolvedTemplate{template: leaf, deliveryHelper: deliveryHelper}
	for _, item := range chain {
		if resolved.partialRef == "" {
			resolved.partialRef = item.PartialRef
		}
	}
	for i := len(chain) - 1; i >= 0; i-- {
		item := chain[i]
		source := item.Content
		if source == "" {
			source = item.PreviewSource
		}
		if source != "" {
			resolved.sources = append(resolved.sources, source)
		}
	}
	if len(resolved.sources) == 0 {
		resolved.sources = []string{"{{.Title}}\n{{.Body}}\n{{template \"footer\" .}}"}
	}
	return resolved, nil
}
