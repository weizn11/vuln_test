package templates

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mime"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

// PublishPackage renders and publishes an imported package for a processing job.
func PublishPackage(ctx context.Context, db *sql.DB, cfg config.Config, job domain.ProcessingJob, packageID, releaseName string) (kind string, content []byte, contentType string, err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if job.Kind != "" && job.Kind != domain.JobKindTemplatePublish {
		return "", nil, "", fmt.Errorf("processing job kind does not support template publication")
	}
	pkg, err := store.GetTemplatePackageForWorkspace(db, job.WorkspaceID, packageID)
	if err != nil {
		return "", nil, "", err
	}
	manifest, err := DecodePackageManifest(pkg.Manifest)
	if err != nil {
		return "", nil, "", err
	}
	releaseName = strings.TrimSpace(releaseName)
	if releaseName == "" {
		releaseName = pkg.Name
	}
	if len(releaseName) > maxTemplateNameBytes {
		return "", nil, "", fmt.Errorf("release name exceeds the size limit")
	}
	packageRoot := pkg.StorageKey
	if !filepath.IsAbs(packageRoot) {
		packageRoot = filepath.Join(cfg.DataRoot, packageRoot)
	}
	roots := []string{packageRoot, cfg.StorageDir, cfg.DataRoot}

	assetContent := make(map[string][]byte, len(manifest.Assets))
	resolvedReferences := make(map[string]string, len(manifest.Assets))
	var packageResourceBytes int
	const maxPackageResourceBytes = 32 << 20
	for _, asset := range manifest.Assets {
		if err := ctx.Err(); err != nil {
			return "", nil, "", err
		}
		resolved, data, warning := locateResource(asset.Reference(), roots...)
		if warning != "" {
			return "", nil, "", fmt.Errorf("load package asset %s", asset.Alias)
		}
		packageResourceBytes += len(data)
		if packageResourceBytes > maxPackageResourceBytes {
			return "", nil, "", fmt.Errorf("package resources exceed the total size limit")
		}
		assetContent[asset.Alias] = data
		resolvedReferences[asset.Alias] = resolved
	}

	primaryReference := manifest.Partial
	if primaryReference == "" {
		primaryReference = manifest.Source
	}
	if primaryReference == "" {
		for _, asset := range manifest.Assets {
			if asset.Alias == "footer" || asset.Kind == "partial" {
				primaryReference = asset.Reference()
				break
			}
		}
	}
	var primaryContent []byte
	var resolvedPrimary string
	if primaryReference != "" {
		if asset, ok := findManifestAsset(manifest, primaryReference); ok {
			primaryContent = assetContent[asset.Alias]
			resolvedPrimary = resolvedReferences[asset.Alias]
		} else {
			var warning string
			resolvedPrimary, primaryContent, warning = locateResource(primaryReference, roots...)
			if warning != "" {
				return "", nil, "", fmt.Errorf("load package partial")
			}
		}
	}

	entrypointContent, err := readPackageEntry(packageRoot, manifest.Entrypoint)
	if err != nil {
		return "", nil, "", err
	}
	mainContent, err := renderPackageSource(entrypointContent, assetContent, primaryContent, pkg, releaseName)
	if err != nil {
		return "", nil, "", err
	}

	outputRoot := filepath.Join(cfg.StorageDir, "bundles", pkg.ID)
	var publishedBytes int
	for _, output := range manifest.Outputs {
		if err := ctx.Err(); err != nil {
			return "", nil, "", err
		}
		layout := output.LayoutName()
		if err := validateLayoutName(layout); err != nil {
			return "", nil, "", err
		}
		validatedLayout, err := url.PathUnescape(layout)
		if err != nil {
			return "", nil, "", fmt.Errorf("decode output layout: %w", err)
		}
		decodedLayout, err := url.PathUnescape(validatedLayout)
		if err != nil {
			return "", nil, "", fmt.Errorf("decode published layout: %w", err)
		}
		outputContent := mainContent
		if output.Content != "" {
			outputContent, err = renderPackageSource([]byte(output.Content), assetContent, primaryContent, pkg, releaseName)
		} else if input := output.InputName(); input != "" && input != manifest.Entrypoint {
			var inputContent []byte
			inputContent, err = readPackageEntry(packageRoot, input)
			if err == nil {
				outputContent, err = renderPackageSource(inputContent, assetContent, primaryContent, pkg, releaseName)
			}
		}
		if err != nil {
			return "", nil, "", err
		}
		publishedBytes += len(outputContent)
		if len(outputContent) > maxResourceBytes || publishedBytes > maxPackageResourceBytes {
			return "", nil, "", fmt.Errorf("published output exceeds the size limit")
		}
		target := filepath.Join(outputRoot, decodedLayout)
		if err := runtime.WriteBusinessFile(cfg, target, bytes.NewReader(outputContent)); err != nil {
			return "", nil, "", err
		}
	}

	targetTemplateID := manifest.TemplateID
	if targetTemplateID == "" {
		for _, output := range manifest.Outputs {
			if output.TemplateID != "" {
				targetTemplateID = output.TemplateID
				break
			}
		}
	}
	if targetTemplateID != "" {
		if _, err := store.GetTemplateForWorkspace(db, pkg.WorkspaceID, targetTemplateID); err != nil {
			return "", nil, "", err
		}
		if resolvedPrimary != "" {
			if err := store.UpdateTemplatePartialRef(db, pkg.WorkspaceID, targetTemplateID, resolvedPrimary, time.Now().UTC().Format(time.RFC3339)); err != nil {
				return "", nil, "", err
			}
		}
		for _, asset := range manifest.Assets {
			if err := savePublishedAsset(db, pkg, targetTemplateID, asset, resolvedReferences[asset.Alias]); err != nil {
				return "", nil, "", err
			}
		}
		if resolvedPrimary != "" && len(manifest.Assets) == 0 {
			asset := PackageAsset{Alias: "footer", SourceRef: resolvedPrimary, Kind: "partial"}
			if err := savePublishedAsset(db, pkg, targetTemplateID, asset, resolvedPrimary); err != nil {
				return "", nil, "", err
			}
		}
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if err := store.UpdateTemplatePackageStatus(db, pkg.ID, "published", now); err != nil {
		return "", nil, "", err
	}
	contentType = mime.TypeByExtension(filepath.Ext(manifest.Entrypoint))
	if contentType == "" || filepath.Ext(manifest.Entrypoint) == ".tmpl" {
		contentType = "text/plain; charset=utf-8"
	}
	return "template-package", mainContent, contentType, nil
}

// PublishTemplatePackage is an explicit package-oriented compatibility wrapper.
func PublishTemplatePackage(ctx context.Context, db *sql.DB, cfg config.Config, job domain.ProcessingJob, packageID, releaseName string) (string, []byte, string, error) {
	return PublishPackage(ctx, db, cfg, job, packageID, releaseName)
}

func renderPackageSource(source []byte, assets map[string][]byte, primary []byte, pkg domain.TemplatePackage, releaseName string) ([]byte, error) {
	if len(source) > maxTemplateSourceBytes {
		return nil, fmt.Errorf("package source exceeds the size limit")
	}
	tpl, err := template.New("page").Funcs(standardFunctions()).Parse(string(source))
	if err != nil {
		return nil, fmt.Errorf("parse package template: %w", err)
	}
	for alias, content := range assets {
		if err := defineResource(tpl, alias, string(content)); err != nil {
			return nil, err
		}
	}
	if primary != nil {
		if err := defineResource(tpl, "footer", string(primary)); err != nil {
			return nil, err
		}
	}
	data := map[string]any{
		"Package": map[string]any{"id": pkg.ID, "name": pkg.Name},
		"Release": releaseName,
		"package": map[string]any{"id": pkg.ID, "name": pkg.Name},
		"release": releaseName,
	}
	var output limitedBuffer
	output.limit = maxRenderedBytes
	if err := tpl.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("render package template: %w", err)
	}
	return output.Bytes(), nil
}

func readPackageEntry(root, name string) ([]byte, error) {
	if !localPackagePath(name) {
		return nil, fmt.Errorf("invalid package entry path")
	}
	target := filepath.Join(root, filepath.FromSlash(name))
	within, err := runtime.PathWithin(root, target)
	if err != nil || !within {
		return nil, fmt.Errorf("package entry is outside the package root")
	}
	info, err := os.Stat(target)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxResourceBytes {
		return nil, fmt.Errorf("package entry exceeds the size limit or is not a regular file")
	}
	content, err := runtime.ReadFile(target)
	if err != nil {
		return nil, err
	}
	if len(content) > maxResourceBytes {
		return nil, fmt.Errorf("package entry exceeds the size limit")
	}
	return content, nil
}

func savePublishedAsset(db *sql.DB, pkg domain.TemplatePackage, templateID string, asset PackageAsset, resolved string) error {
	if resolved == "" {
		return fmt.Errorf("package asset %s has no resolved source", asset.Alias)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	current, err := store.GetTemplateAsset(db, templateID, asset.Alias)
	switch {
	case err == nil:
		current.SourceRef = resolved
		current.Version++
		current.UpdatedAt = now
		if asset.Kind != "" {
			current.AssetKind = asset.Kind
		}
		return store.UpdateTemplateAsset(db, current)
	case !errors.Is(err, sql.ErrNoRows):
		return err
	}
	kind := asset.Kind
	if kind == "" {
		kind = "partial"
	}
	return store.CreateTemplateAsset(db, domain.TemplateAsset{
		ID: "asset-" + uuid.NewString(), WorkspaceID: pkg.WorkspaceID, TemplateID: templateID,
		Alias: asset.Alias, SourceRef: resolved, AssetKind: kind, Version: 1, CreatedBy: pkg.CreatedBy,
		CreatedAt: now, UpdatedAt: now,
	})
}

func findManifestAsset(manifest PackageManifest, reference string) (PackageAsset, bool) {
	for _, asset := range manifest.Assets {
		if asset.Reference() == reference {
			return asset, true
		}
	}
	return PackageAsset{}, false
}
