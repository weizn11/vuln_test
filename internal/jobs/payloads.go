package jobs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// DocumentExportPayload describes a document rendering request persisted with a job.
type DocumentExportPayload struct {
	DocumentID  string `json:"document_id"`
	Format      string `json:"format"`
	ProfileName string `json:"profile_name"`
	ProfileID   string `json:"profile_id,omitempty"`
	OutputName  string `json:"output_name"`
}

// ReportExportPayload identifies the saved definition used to produce a report.
type ReportExportPayload struct {
	ReportID    string `json:"report_id"`
	Format      string `json:"format"`
	ProfileName string `json:"profile_name"`
	OutputName  string `json:"output_name"`
}

// IntegrationProbePayload identifies a registered integration and its check mode.
type IntegrationProbePayload struct {
	IntegrationID string `json:"integration_id"`
	ProbeMode     string `json:"probe_mode"`
	Scheduled     bool   `json:"scheduled"`
}

// TemplatePublishPayload identifies a package release.
type TemplatePublishPayload struct {
	PackageID   string `json:"package_id"`
	ReleaseName string `json:"release_name"`
}

// ExportClonePayload describes the requested copy and its share reference.
type ExportClonePayload struct {
	ShareGrantID string `json:"share_grant_id"`
	SourceJobID  string `json:"source_job_id"`
	Format       string `json:"format"`
	ProfileName  string `json:"profile_name"`
	OutputName   string `json:"output_name"`
}

// ImportProcessPayload identifies a staged import batch.
type ImportProcessPayload struct {
	BatchID    string `json:"batch_id"`
	ImportKind string `json:"import_kind"`
	StagingKey string `json:"staging_key"`
}

// AutomationRenderPayload identifies the document label category to render.
type AutomationRenderPayload struct {
	DocumentID string `json:"document_id"`
	Category   string `json:"category"`
	Strict     bool   `json:"strict"`
}

// AutomationExportPayload retains the export-oriented name used by the worker.
type AutomationExportPayload = AutomationRenderPayload

func decodePayload(raw map[string]any, destination any) error {
	if raw == nil {
		return errors.New("job parameters are missing")
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return fmt.Errorf("encode job parameters: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return fmt.Errorf("decode job parameters: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("decode job parameters: multiple values")
	}
	return nil
}

func requireValue(name, value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", name)
	}
	return nil
}
