package templates

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	pathpkg "path"
	"strings"
)

const (
	maxPackageManifestBytes = 1 << 20
	maxPackageAssets        = 256
	maxPackageOutputs       = 256
)

// PackageManifest describes a portable template package.
type PackageManifest struct {
	Name       string          `json:"name"`
	Entrypoint string          `json:"entrypoint"`
	TemplateID string          `json:"template_id,omitempty"`
	Partial    string          `json:"partial,omitempty"`
	Source     string          `json:"source,omitempty"`
	Assets     []PackageAsset  `json:"assets,omitempty"`
	Outputs    []PackageOutput `json:"outputs,omitempty"`
}

// PackageAsset associates a template alias with a package or legacy source.
type PackageAsset struct {
	Alias     string `json:"alias"`
	SourceRef string `json:"source_ref,omitempty"`
	Source    string `json:"source,omitempty"`
	Kind      string `json:"kind,omitempty"`
}

// Reference returns the configured source reference for an asset.
func (a PackageAsset) Reference() string {
	if a.SourceRef != "" {
		return a.SourceRef
	}
	return a.Source
}

// PackageOutput describes one file in the published resource layout.
type PackageOutput struct {
	OutputName string `json:"output_name,omitempty"`
	Name       string `json:"name,omitempty"`
	Entry      string `json:"entry,omitempty"`
	Source     string `json:"source,omitempty"`
	Content    string `json:"content,omitempty"`
	TemplateID string `json:"template_id,omitempty"`
}

// LayoutName returns the manifest name used for the published file.
func (o PackageOutput) LayoutName() string {
	if o.OutputName != "" {
		return o.OutputName
	}
	return o.Name
}

// InputName returns the package file used to render this output.
func (o PackageOutput) InputName() string {
	if o.Entry != "" {
		return o.Entry
	}
	return o.Source
}

// ParsePackageManifest decodes and validates a manifest while retaining its
// original JSON object for package storage.
func ParsePackageManifest(data []byte) (PackageManifest, map[string]any, error) {
	var manifest PackageManifest
	var raw map[string]any
	if len(data) == 0 || len(data) > maxPackageManifestBytes {
		return manifest, nil, fmt.Errorf("manifest exceeds the size limit or is empty")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&raw); err != nil {
		return manifest, nil, fmt.Errorf("decode manifest: %w", err)
	}
	if err := ensureJSONEnd(decoder); err != nil {
		return manifest, nil, err
	}
	decoder = json.NewDecoder(bytes.NewReader(data))
	if err := decoder.Decode(&manifest); err != nil {
		return manifest, nil, fmt.Errorf("decode manifest fields: %w", err)
	}
	if err := ensureJSONEnd(decoder); err != nil {
		return manifest, nil, err
	}
	if err := ValidatePackageManifest(manifest); err != nil {
		return manifest, nil, err
	}
	return manifest, raw, nil
}

// DecodePackageManifest restores a manifest from its persisted JSON object.
func DecodePackageManifest(raw map[string]any) (PackageManifest, error) {
	data, err := json.Marshal(raw)
	if err != nil {
		return PackageManifest{}, fmt.Errorf("encode stored manifest: %w", err)
	}
	manifest, _, err := ParsePackageManifest(data)
	return manifest, err
}

// ValidatePackageManifest checks package entry files and the encoded layout
// representation accepted by the package importer.
func ValidatePackageManifest(manifest PackageManifest) error {
	manifest.Name = strings.TrimSpace(manifest.Name)
	if manifest.Name == "" || len(manifest.Name) > maxTemplateNameBytes {
		return fmt.Errorf("invalid package name")
	}
	if manifest.Entrypoint == "" || !localPackagePath(manifest.Entrypoint) {
		return fmt.Errorf("invalid package entrypoint")
	}
	if len(manifest.TemplateID) > 256 || len(manifest.Partial) > maxReferenceBytes || len(manifest.Source) > maxReferenceBytes {
		return fmt.Errorf("package reference exceeds the size limit")
	}
	if len(manifest.Assets) > maxPackageAssets || len(manifest.Outputs) > maxPackageOutputs {
		return fmt.Errorf("package has too many resources")
	}
	aliases := make(map[string]bool)
	for _, asset := range manifest.Assets {
		if !assetAliasPattern.MatchString(asset.Alias) {
			return fmt.Errorf("invalid package asset alias")
		}
		if aliases[asset.Alias] {
			return fmt.Errorf("duplicate package asset alias")
		}
		aliases[asset.Alias] = true
		if asset.Reference() == "" || len(asset.Reference()) > maxReferenceBytes {
			return fmt.Errorf("invalid package asset source")
		}
	}
	outputs := make(map[string]bool)
	for _, output := range manifest.Outputs {
		layout := output.LayoutName()
		if layout == "" || len(layout) > maxReferenceBytes {
			return fmt.Errorf("invalid package output name")
		}
		if outputs[layout] {
			return fmt.Errorf("duplicate package output")
		}
		outputs[layout] = true
		if input := output.InputName(); input != "" && !localPackagePath(input) {
			return fmt.Errorf("invalid package output source")
		}
		if len(output.Content) > maxResourceBytes || len(output.TemplateID) > 256 {
			return fmt.Errorf("package output exceeds the size limit")
		}
		if err := validateLayoutName(layout); err != nil {
			return err
		}
	}
	return nil
}

func validateLayoutName(value string) error {
	decoded, err := url.PathUnescape(value)
	if err != nil {
		return fmt.Errorf("invalid output layout encoding")
	}
	if decoded == "" || strings.Contains(decoded, "\\") || strings.HasPrefix(decoded, "/") {
		return fmt.Errorf("output layout must be a local relative path")
	}
	clean := pathpkg.Clean(decoded)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("output layout must be a local relative path")
	}
	return nil
}

func localPackagePath(value string) bool {
	if value == "" || len(value) > maxReferenceBytes || strings.Contains(value, "\\") || strings.HasPrefix(value, "/") {
		return false
	}
	clean := pathpkg.Clean(value)
	return clean != "." && clean != ".." && !strings.HasPrefix(clean, "../") && clean == value
}

func ensureJSONEnd(decoder *json.Decoder) error {
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return fmt.Errorf("manifest contains multiple JSON values")
		}
		return fmt.Errorf("decode manifest trailer: %w", err)
	}
	return nil
}
