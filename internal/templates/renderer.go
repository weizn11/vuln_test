package templates

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

const (
	maxResourceBytes = 8 << 20
	maxRenderedBytes = 8 << 20
)

// DeliverySigner is the signing context available to delivery templates.
type DeliverySigner struct {
	IntegrationID string
	Secret        string
}

// Render retains the original lightweight renderer for existing internal callers.
func Render(cfg config.Config, entrypoint, partialRef, body string, sample map[string]string) (string, []string, error) {
	ref := partialRef
	roots := []string{cfg.StorageDir}
	if sample != nil && sample["partial_ref"] != "" {
		ref = sample["partial_ref"]
		roots = []string{cfg.DataRoot, cfg.StorageDir}
	}
	partialContent, warning := readResource(ref, roots...)
	if warning != "" {
		partialContent = []byte("preview footer missing")
		return fmt.Sprintf("entry=%s\nbody=%s\npartial=%s", entrypoint, body, string(partialContent)), []string{warning}, nil
	}
	return fmt.Sprintf("entry=%s\nbody=%s\npartial=%s", entrypoint, body, string(partialContent)), nil, nil
}

func renderPreview(db *sql.DB, cfg config.Config, resolved resolvedTemplate, doc domain.Document, assets []domain.TemplateAsset, sample map[string]string) (string, []string, error) {
	functions := standardFunctions()
	if resolved.deliveryHelper {
		functions["delivery_signer"] = deliverySigner(db)
	}
	tpl := template.New("page").Funcs(functions)
	for _, source := range resolved.sources {
		var err error
		tpl, err = tpl.Parse(source)
		if err != nil {
			return "", nil, fmt.Errorf("parse template: %w", err)
		}
	}

	warnings := make([]string, 0)
	footerDefined := false
	for _, asset := range assets {
		content, warning := readResource(asset.SourceRef, cfg.StorageDir, cfg.DataRoot)
		if warning != "" {
			warnings = append(warnings, fmt.Sprintf("resource %s is unavailable", asset.Alias))
			content = nil
		}
		if err := defineResource(tpl, asset.Alias, string(content)); err != nil {
			return "", warnings, err
		}
		if asset.Alias == "footer" {
			footerDefined = true
		}
	}

	if sample != nil && sample["partial_ref"] != "" {
		content, warning := readResource(sample["partial_ref"], cfg.DataRoot, cfg.StorageDir)
		if warning != "" {
			warnings = append(warnings, "footer resource is unavailable")
			content = []byte("preview footer missing")
		}
		if err := defineResource(tpl, "footer", string(content)); err != nil {
			return "", warnings, err
		}
		footerDefined = true
	} else if !footerDefined {
		content, warning := readResource(resolved.partialRef, cfg.StorageDir, cfg.DataRoot)
		if warning != "" {
			warnings = append(warnings, "footer resource is unavailable")
			content = []byte("preview footer missing")
		}
		if err := defineResource(tpl, "footer", string(content)); err != nil {
			return "", warnings, err
		}
	}

	data := previewData(doc, resolved.template, sample)
	var output limitedBuffer
	output.limit = maxRenderedBytes
	if err := tpl.Execute(&output, data); err != nil {
		return "", warnings, fmt.Errorf("render template: %w", err)
	}
	return output.String(), warnings, nil
}

func previewData(doc domain.Document, tpl domain.Template, sample map[string]string) map[string]any {
	if sample == nil {
		sample = map[string]string{}
	}
	document := map[string]any{
		"id": doc.ID, "slug": doc.Slug, "title": doc.Title,
		"body": doc.BodySource, "body_source": doc.BodySource,
		"status": doc.Status, "visibility": doc.Visibility,
	}
	return map[string]any{
		"document": document,
		"Document": document,
		"Title":    doc.Title,
		"Body":     doc.BodySource,
		"Fields":   sample,
		"Inputs":   sample,
		"Template": map[string]any{"id": tpl.ID, "name": tpl.Name, "kind": tpl.Kind},
	}
}

func standardFunctions() template.FuncMap {
	return template.FuncMap{
		"upper": strings.ToUpper,
		"lower": strings.ToLower,
		"trim":  strings.TrimSpace,
		"default": func(fallback, value string) string {
			if value == "" {
				return fallback
			}
			return value
		},
	}
}

func validationFunctions() template.FuncMap {
	functions := standardFunctions()
	functions["delivery_signer"] = func(string) DeliverySigner { return DeliverySigner{} }
	return functions
}

func validateSource(source string) error {
	if source == "" {
		return nil
	}
	if _, err := template.New("validation").Funcs(validationFunctions()).Parse(source); err != nil {
		return fmt.Errorf("invalid template expression: %w", err)
	}
	return nil
}

func deliverySigner(db *sql.DB) func(string) (DeliverySigner, error) {
	return func(integrationID string) (DeliverySigner, error) {
		integrationID = strings.TrimSpace(integrationID)
		if integrationID == "" {
			return DeliverySigner{}, fmt.Errorf("integration is required")
		}
		integration, err := store.GetIntegrationByID(db, integrationID)
		if err != nil {
			return DeliverySigner{}, fmt.Errorf("integration is unavailable")
		}
		secret := integration.SharedSecret
		if secret == "" {
			secret = integration.SecretRef
		}
		if secret == "" {
			return DeliverySigner{}, fmt.Errorf("integration signing is not configured")
		}
		return DeliverySigner{IntegrationID: integration.ID, Secret: secret}, nil
	}
}

func defineResource(tpl *template.Template, alias, content string) error {
	if !assetAliasPattern.MatchString(alias) {
		return fmt.Errorf("invalid resource alias %q", alias)
	}
	source := fmt.Sprintf("{{define %q}}%s{{end}}", alias, content)
	if _, err := tpl.New("resource:" + alias).Parse(source); err != nil {
		return fmt.Errorf("parse resource %s: %w", alias, err)
	}
	return nil
}

func readResource(reference string, roots ...string) ([]byte, string) {
	_, content, warning := locateResource(reference, roots...)
	return content, warning
}

func locateResource(reference string, roots ...string) (string, []byte, string) {
	if reference == "" || len(reference) > maxReferenceBytes {
		return "", nil, "resource reference is empty or too long"
	}
	candidates := make([]string, 0, len(roots))
	if filepath.IsAbs(reference) {
		candidates = append(candidates, filepath.Clean(reference))
	} else {
		for _, root := range roots {
			if root != "" {
				candidates = append(candidates, filepath.Join(root, reference))
			}
		}
	}
	for _, target := range candidates {
		info, err := os.Stat(target)
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxResourceBytes {
			continue
		}
		content, err := runtime.ReadFile(target)
		if err == nil && len(content) <= maxResourceBytes {
			return target, content, ""
		}
	}
	return "", nil, "resource could not be loaded"
}

type limitedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.limit > 0 && b.Len()+len(p) > b.limit {
		return 0, fmt.Errorf("rendered content exceeds the size limit")
	}
	return b.Buffer.Write(p)
}
