package jobs

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type documentRenderValues struct {
	Title       string
	Body        string
	BodySource  string
	Slug        string
	DocumentID  string
	WorkspaceID string
	Format      string
	ProfileName string
	OutputName  string
	Document    domain.Document
}

func (p *Processor) processDocumentExport(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	var payload DocumentExportPayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("document_id", payload.DocumentID); err != nil {
		return jobOutput{}, err
	}
	doc, err := store.GetDocumentForWorkspace(p.db, job.WorkspaceID, payload.DocumentID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("load document: %w", err)
	}
	if payload.Format == "" {
		payload.Format = "txt"
	}
	if payload.OutputName == "" {
		payload.OutputName = doc.Slug + artifactExtension("", payload.Format)
	}
	content, err := p.renderDocument(ctx, job.WorkspaceID, doc, payload)
	if err != nil {
		return jobOutput{}, err
	}
	return jobOutput{
		resourceID:   doc.ID,
		summary:      "document export generated",
		exportResult: true,
		artifact: &artifactOutput{
			storageKey:  filepath.Join("exports", job.ID+artifactExtension(payload.OutputName, payload.Format)),
			name:        payload.OutputName,
			kind:        "export",
			contentType: contentTypeForFormat(payload.Format),
			content:     content,
		},
	}, nil
}

func (p *Processor) renderDocument(ctx context.Context, workspaceID string, doc domain.Document, payload DocumentExportPayload) ([]byte, error) {
	values := documentRenderValues{
		Title: doc.Title, Body: doc.BodySource, BodySource: doc.BodySource, Slug: doc.Slug,
		DocumentID: doc.ID, WorkspaceID: workspaceID, Format: payload.Format,
		ProfileName: payload.ProfileName, OutputName: payload.OutputName, Document: doc,
	}
	profile, found, err := resolveExportProfile(p.db, workspaceID, payload)
	if err != nil {
		return nil, err
	}
	if found && profile.CommandTemplate != "" {
		tmpl, err := template.New("export-profile").Option("missingkey=error").Parse(profile.CommandTemplate)
		if err != nil {
			return nil, fmt.Errorf("parse export profile: %w", err)
		}
		var rendered bytes.Buffer
		if err := tmpl.Execute(&rendered, values); err != nil {
			return nil, fmt.Errorf("render export profile: %w", err)
		}
		return runtime.RunCommand(ctx, p.cfg, rendered.String())
	}
	content := formatDocumentExport(doc.WorkspaceSlug, doc, payload.Format, payload.ProfileName)
	return runtime.RunProgram(ctx, p.cfg, "/usr/bin/printf", "%s", content)
}

func resolveExportProfile(db *sql.DB, workspaceID string, payload DocumentExportPayload) (domain.ExportProfile, bool, error) {
	if payload.ProfileID != "" {
		profile, err := store.GetExportProfileForWorkspace(db, workspaceID, payload.ProfileID)
		if err != nil {
			return domain.ExportProfile{}, false, fmt.Errorf("load export profile: %w", err)
		}
		return inheritProfileSettings(db, workspaceID, profile)
	}
	if payload.ProfileName == "" || payload.ProfileName == "portable" || payload.ProfileName == "default" {
		return domain.ExportProfile{}, false, nil
	}
	profiles, err := store.ListExportProfiles(db, workspaceID)
	if err != nil {
		return domain.ExportProfile{}, false, fmt.Errorf("list export profiles: %w", err)
	}
	for _, profile := range profiles {
		if profile.ID == payload.ProfileName || profile.Name == payload.ProfileName {
			resolved, found, err := inheritProfileSettings(db, workspaceID, profile)
			return resolved, found, err
		}
	}
	return domain.ExportProfile{}, false, errors.New("export profile not found")
}

func inheritProfileSettings(db *sql.DB, workspaceID string, profile domain.ExportProfile) (domain.ExportProfile, bool, error) {
	seen := map[string]bool{}
	for profile.ParentID != "" && profile.CommandTemplate == "" {
		if seen[profile.ID] {
			return domain.ExportProfile{}, false, errors.New("export profile inheritance is cyclic")
		}
		seen[profile.ID] = true
		parent, err := store.GetExportProfileForWorkspace(db, workspaceID, profile.ParentID)
		if err != nil {
			return domain.ExportProfile{}, false, fmt.Errorf("load parent export profile: %w", err)
		}
		if profile.Format == "" {
			profile.Format = parent.Format
		}
		profile.CommandTemplate = parent.CommandTemplate
		settings := map[string]any{}
		for key, value := range parent.Settings {
			settings[key] = value
		}
		for key, value := range profile.Settings {
			settings[key] = value
		}
		profile.Settings = settings
		profile.ParentID = parent.ParentID
	}
	return profile, true, nil
}

func formatDocumentExport(workspaceSlug string, doc domain.Document, format, profile string) string {
	if workspaceSlug == "" {
		workspaceSlug = doc.WorkspaceSlug
	}
	return strings.Join([]string{
		"workspace=" + workspaceSlug,
		"document=" + doc.Title,
		"slug=" + doc.Slug,
		"format=" + format,
		"profile=" + profile,
		"body=" + doc.BodySource,
	}, "\n")
}
