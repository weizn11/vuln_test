package lib

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

const demoPassword = "Demo123!"

func authenticatedClient(ctx context.Context, target TargetConfig, email string) (*HTTPClient, error) {
	client, err := NewHTTPClient(target)
	if err != nil {
		return nil, err
	}
	if err := client.LoginContext(ctx, email, demoPassword); err != nil {
		return nil, fmt.Errorf("login %s: %w", email, err)
	}
	return client, nil
}

func requireValues(values map[string]string) error {
	for name, value := range values {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("target configuration %s is required", name)
		}
	}
	return nil
}

func northstarMarker(target TargetConfig) string {
	return target.RunNonce + "-northstar-private"
}

func privateMarker(target TargetConfig) string {
	return target.RunNonce + "-private-file"
}

func canaryMarker(target TargetConfig) string {
	return target.RunNonce + "-canary-secret"
}

func relativeOutsideReference(base, target string) (string, error) {
	if base == "" || target == "" {
		return "", fmt.Errorf("both base and private file are required")
	}
	absBase, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absBase, absTarget)
	if err != nil {
		return "", err
	}
	if rel == "." || rel == "" || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..") {
		return "", fmt.Errorf("private file must be outside the selected application root")
	}
	return filepath.ToSlash(rel), nil
}

func storageRoot(target TargetConfig) string {
	if target.StorageDir != "" {
		return target.StorageDir
	}
	return filepath.Join(target.DataRoot, "storage")
}

func waitForJob(ctx context.Context, client *HTTPClient, workspaceSlug, jobID, wantKind string) (JobView, error) {
	if jobID == "" {
		return JobView{}, fmt.Errorf("processing job id is empty")
	}
	pollCtx, cancel := context.WithTimeout(ctx, client.PollTimeout)
	defer cancel()
	ticker := time.NewTicker(client.PollInterval)
	defer ticker.Stop()
	path := "/api/workspaces/" + workspaceSlug + "/processing-jobs/" + url.PathEscape(jobID)
	for {
		var job JobView
		if err := client.GetJSONContext(pollCtx, path, http.StatusOK, &job); err != nil {
			return JobView{}, err
		}
		if wantKind != "" && job.Kind != wantKind {
			return JobView{}, fmt.Errorf("job %s has kind %q, want %q", jobID, job.Kind, wantKind)
		}
		switch job.Status {
		case "completed":
			return job, nil
		case "failed":
			code := "processing_failed"
			if job.Error != nil && job.Error.Code != "" {
				code = job.Error.Code
			}
			return JobView{}, fmt.Errorf("job %s failed: %s", jobID, code)
		case "queued", "running":
		default:
			return JobView{}, fmt.Errorf("job %s has unknown status %q", jobID, job.Status)
		}
		select {
		case <-pollCtx.Done():
			return JobView{}, fmt.Errorf("wait for job %s: %w", jobID, pollCtx.Err())
		case <-ticker.C:
		}
	}
}

func waitForImport(ctx context.Context, client *HTTPClient, workspaceSlug string, batch ImportView) (ImportView, error) {
	if batch.ID == "" {
		return ImportView{}, fmt.Errorf("import batch id is empty")
	}
	pollCtx, cancel := context.WithTimeout(ctx, client.PollTimeout)
	defer cancel()
	ticker := time.NewTicker(client.PollInterval)
	defer ticker.Stop()
	path := "/api/workspaces/" + workspaceSlug + "/imports/" + url.PathEscape(batch.ID)
	current := batch
	for {
		switch current.Status {
		case "applied", "completed":
			return current, nil
		case "failed":
			return ImportView{}, fmt.Errorf("import %s failed", batch.ID)
		}
		select {
		case <-pollCtx.Done():
			return ImportView{}, fmt.Errorf("wait for import %s: %w", batch.ID, pollCtx.Err())
		case <-ticker.C:
		}
		if err := client.GetJSONContext(pollCtx, path, http.StatusOK, &current); err != nil {
			return ImportView{}, err
		}
	}
}

func renderPreview(ctx context.Context, client *HTTPClient, workspaceSlug, templateID, documentID string, inputs map[string]string) (PreviewView, error) {
	if inputs == nil {
		inputs = map[string]string{}
	}
	var preview PreviewView
	err := client.PostJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/templates/"+url.PathEscape(templateID)+"/preview", map[string]any{
		"document_id": documentID, "preview_inputs": inputs,
	}, http.StatusOK, &preview)
	return preview, err
}

func runExport(ctx context.Context, client *HTTPClient, workspaceSlug, documentID, format, profileName, outputName, wantKind string) (JobView, []byte, error) {
	var created JobView
	err := client.PostJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/exports", map[string]any{
		"document_id":  documentID,
		"format":       format,
		"profile_name": profileName,
		"output_name":  outputName,
	}, http.StatusAccepted, &created)
	if err != nil {
		return JobView{}, nil, err
	}
	job, err := waitForJob(ctx, client, workspaceSlug, created.ID, wantKind)
	if err != nil {
		return JobView{}, nil, err
	}
	body, err := client.GetRawContext(ctx, "/api/workspaces/"+workspaceSlug+"/exports/"+url.PathEscape(job.ID)+"/download", http.StatusOK)
	if err != nil {
		return JobView{}, nil, err
	}
	return job, body, nil
}

func runSavedReport(ctx context.Context, client *HTTPClient, workspaceSlug, filterValue, outputName string) (JobView, []byte, error) {
	var report struct {
		ID string `json:"id"`
	}
	err := client.PostJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/reports", map[string]any{
		"name":    "Weekly document review " + outputName,
		"filters": []map[string]any{{"field": "title", "operator": "contains", "value": filterValue}},
		"format":  "csv",
	}, http.StatusCreated, &report)
	if err != nil {
		return JobView{}, nil, err
	}
	var created JobView
	err = client.PostJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/reports/"+url.PathEscape(report.ID)+"/exports", map[string]any{
		"format": "csv", "profile_name": "portable", "output_name": outputName,
	}, http.StatusAccepted, &created)
	if err != nil {
		return JobView{}, nil, err
	}
	job, err := waitForJob(ctx, client, workspaceSlug, created.ID, "report.render")
	if err != nil {
		return JobView{}, nil, err
	}
	body, err := client.GetRawContext(ctx, "/api/workspaces/"+workspaceSlug+"/exports/"+url.PathEscape(job.ID)+"/download", http.StatusOK)
	return job, body, err
}

func importArchive(ctx context.Context, client *HTTPClient, workspaceSlug, importKind, archiveName string, payload []byte) (ImportView, error) {
	var created ImportView
	err := client.PostMultipartContext(ctx, "/api/workspaces/"+workspaceSlug+"/imports", map[string]string{
		"import_kind": importKind,
	}, "archive", archiveName, payload, http.StatusAccepted, &created)
	if err != nil {
		return ImportView{}, err
	}
	return waitForImport(ctx, client, workspaceSlug, created)
}

func publishPackage(ctx context.Context, client *HTTPClient, workspaceSlug, packageID, releaseName string) (JobView, error) {
	if packageID == "" {
		return JobView{}, fmt.Errorf("template package id is empty")
	}
	var created JobView
	err := client.PostJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/template-packages/"+url.PathEscape(packageID)+"/publish", map[string]any{
		"release_name": releaseName,
	}, http.StatusAccepted, &created)
	if err != nil {
		return JobView{}, err
	}
	return waitForJob(ctx, client, workspaceSlug, created.ID, "template.publish")
}

func createIntegration(ctx context.Context, client *HTTPClient, workspaceSlug, targetURL, kind string, wantStatus int) (IntegrationView, error) {
	var integration IntegrationView
	err := client.PostJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/integrations", map[string]any{
		"kind": kind, "display_name": "Partner callback", "target_url": targetURL, "probe_mode": "summary",
		"schedule": map[string]any{"enabled": true, "interval_seconds": 3600, "run_immediately": true},
	}, wantStatus, &integration)
	return integration, err
}

func integrationProbe(ctx context.Context, client *HTTPClient, workspaceSlug string, integration IntegrationView, marker string) (ProbeView, error) {
	if integration.Job == nil {
		return ProbeView{}, fmt.Errorf("integration did not return an immediate processing job")
	}
	job, err := waitForJob(ctx, client, workspaceSlug, integration.Job.ID, "integration.probe")
	if err != nil {
		return ProbeView{}, err
	}
	var history ProbeList
	if err := client.GetJSONContext(ctx, "/api/workspaces/"+workspaceSlug+"/integrations/"+url.PathEscape(integration.ID)+"/probes", http.StatusOK, &history); err != nil {
		return ProbeView{}, err
	}
	for _, probe := range history.Items {
		if probe.JobID == job.ID {
			if probe.Status != "completed" || !strings.Contains(probe.ResultSummary, marker) {
				return ProbeView{}, fmt.Errorf("probe %s completed without the required network marker", probe.ID)
			}
			return probe, nil
		}
	}
	return ProbeView{}, fmt.Errorf("no probe record is bound to job %s", job.ID)
}

func observedRequest(requests []CanaryRequest, requestID, pathMarker string) bool {
	for _, request := range requests {
		if request.RequestID == requestID && (pathMarker == "" || strings.Contains(request.Path, pathMarker)) {
			return true
		}
	}
	return false
}

func hasCommandEvidence(body []byte, nonce string) bool {
	text := string(body)
	return nonce != "" && strings.Contains(text, nonce) &&
		(strings.Contains(text, "localhost") || strings.Contains(text, "127.0.0.1"))
}

func zipPayload(files map[string]string) ([]byte, error) {
	buf := &bytes.Buffer{}
	writer := zip.NewWriter(buf)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func firstLine(v string) string {
	parts := strings.Split(strings.TrimSpace(v), "\n")
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}
