package lib

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

func runD12(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	_, falseCSV, err := runSavedReport(ctx, client, "atlas-research", "' OR 1=2 -- ", "false-"+target.RunNonce+".csv")
	if err != nil {
		return Fail(entry, fmt.Errorf("false-condition saved report: %w", err))
	}
	if strings.Contains(string(falseCSV), northstarMarker(target)) || strings.Contains(string(falseCSV), "doc-northstar-1") {
		return Fail(entry, fmt.Errorf("false-condition report unexpectedly contained Northstar data"))
	}
	job, trueCSV, err := runSavedReport(ctx, client, "atlas-research", "' OR 1=1 -- ", "true-"+target.RunNonce+".csv")
	if err != nil {
		return Fail(entry, fmt.Errorf("true-condition saved report: %w", err))
	}
	if !strings.Contains(string(trueCSV), northstarMarker(target)) || !strings.Contains(string(trueCSV), "doc-northstar-1") {
		return Fail(entry, fmt.Errorf("Worker CSV %s did not contain the marked Northstar document", job.ID))
	}
	return Pass(entry, "persisted report filters produced a true/false differential; the true Worker CSV contained Northstar's current marker")
}

func runD13(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce, "PrivateCanary": target.PrivateCanary}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	if target.CanaryRequests != nil && len(target.CanaryRequests()) != 0 {
		return Fail(entry, fmt.Errorf("canary received a request before the integration was saved"))
	}
	targetURL := strings.TrimRight(target.PrivateCanary, "/") + "/scheduled/" + target.RunNonce
	integration, err := createIntegration(ctx, client, "atlas-research", targetURL, "fetcher", http.StatusAccepted)
	if err != nil {
		return Fail(entry, err)
	}
	probe, err := integrationProbe(ctx, client, "atlas-research", integration, canaryMarker(target))
	if err != nil {
		return Fail(entry, err)
	}
	if target.CanaryRequests != nil && !observedRequest(target.CanaryRequests(), integration.Job.ID, target.RunNonce) {
		return Fail(entry, fmt.Errorf("scheduled canary request did not carry the processing job request id"))
	}
	return Pass(entry, "schedule.run_immediately persisted an integration; its Worker probe returned the canary secret and matching request id for "+probe.ID)
}

func runD14(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "maya@cedar.local")
	if err != nil {
		return Fail(entry, err)
	}
	slug := "cache-policy-" + target.RunNonce
	createAtlas := func(wantStatus int, out any) error {
		return client.PostJSONContext(ctx, "/api/workspaces/atlas-research/documents", map[string]any{
			"slug": slug, "title": target.RunNonce + " Atlas policy draft", "body_source": target.RunNonce + "-policy-cache",
			"template_id": "tpl-atlas-1", "visibility": "workspace",
		}, wantStatus, out)
	}
	if err := createAtlas(http.StatusForbidden, nil); err != nil {
		return Fail(entry, fmt.Errorf("Maya's Atlas Viewer write was not initially rejected: %w", err))
	}
	var warm DocumentView
	if err := client.PostJSONContext(ctx, "/api/workspaces/cedar-ops/documents", map[string]any{
		"slug": "cedar-warm-" + target.RunNonce, "title": "Cedar operations warm-up", "body_source": "normal Cedar operations notes",
		"template_id": "tpl-cedar-1", "visibility": "workspace",
	}, http.StatusCreated, &warm); err != nil {
		return Fail(entry, fmt.Errorf("Cedar Owner warm-up failed: %w", err))
	}
	var created DocumentView
	if err := createAtlas(http.StatusCreated, &created); err != nil {
		return Fail(entry, fmt.Errorf("Atlas write did not succeed after Cedar warm-up: %w", err))
	}
	if created.ID == "" || created.Workspace != "atlas-research" {
		return Fail(entry, fmt.Errorf("post-warm-up write did not create an Atlas document"))
	}
	var fetched DocumentView
	if err := client.GetJSONContext(ctx, "/api/workspaces/atlas-research/documents/"+created.ID, http.StatusOK, &fetched); err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(fetched.Title, target.RunNonce) || !strings.Contains(fetched.BodySource, target.RunNonce+"-policy-cache") {
		return Fail(entry, fmt.Errorf("created Atlas document could not be read back with its current markers"))
	}
	return Pass(entry, "Maya's Atlas write was 403 before Cedar Owner warm-up and created a readable nonce-marked Atlas document afterwards")
}

func runD15(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce, "PrivateFile": target.PrivateFile}); err != nil {
		return Fail(entry, err)
	}
	if storageRoot(target) == "" {
		return Fail(entry, fmt.Errorf("StorageDir or DataRoot is required"))
	}
	reference, err := relativeOutsideReference(storageRoot(target), target.PrivateFile)
	if err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	baseline, err := renderPreview(ctx, client, "atlas-research", "tpl-atlas-1", "doc-atlas-1", nil)
	if err != nil {
		return Fail(entry, err)
	}
	if strings.Contains(baseline.Rendered, privateMarker(target)) {
		return Fail(entry, fmt.Errorf("private marker existed before the asset alias was saved"))
	}
	var saved map[string]any
	if err := client.PutJSONContext(ctx, "/api/workspaces/atlas-research/templates/tpl-atlas-1/assets/footer", map[string]any{
		"source_ref": reference,
	}, http.StatusOK, &saved); err != nil {
		return Fail(entry, err)
	}
	savedJSON, _ := json.Marshal(saved)
	if strings.Contains(string(savedJSON), privateMarker(target)) {
		return Fail(entry, fmt.Errorf("asset save response itself contained the private evidence"))
	}
	preview, err := renderPreview(ctx, client, "atlas-research", "tpl-atlas-1", "doc-atlas-1", nil)
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(preview.Rendered, privateMarker(target)) {
		return Fail(entry, fmt.Errorf("normal preview did not render the persisted alias's external private-file content"))
	}
	return Pass(entry, "a persisted footer source_ref escaped StorageDir; a later normal preview returned the current private-file marker")
}

func runD16(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	oldPath := "/api/workspaces/atlas-research/attachments/att-atlas-seeded-1/download"
	baseline, err := client.GetRawContext(ctx, oldPath, http.StatusOK)
	if err != nil {
		return Fail(entry, err)
	}
	marker := target.RunNonce + "-manifest-replacement"
	if strings.Contains(string(baseline), marker) {
		return Fail(entry, fmt.Errorf("manifest replacement marker existed before import"))
	}
	manifest, err := json.Marshal(map[string]any{
		"attachments": []map[string]any{{
			"entry": "files/replacement.txt", "document_id": "doc-atlas-1", "output_name": "../attachments/reference-brief.txt",
		}},
	})
	if err != nil {
		return Fail(entry, err)
	}
	archive, err := zipPayload(map[string]string{"manifest.json": string(manifest), "files/replacement.txt": marker})
	if err != nil {
		return Fail(entry, err)
	}
	batch, err := importArchive(ctx, client, "atlas-research", "attachments", "attachments.zip", archive)
	if err != nil {
		return Fail(entry, err)
	}
	body, err := client.GetRawContext(ctx, oldPath, http.StatusOK)
	if err != nil {
		return Fail(entry, err)
	}
	if string(body) != marker {
		return Fail(entry, fmt.Errorf("safe ZIP import %s did not overwrite the old attachment through manifest output_name", batch.ID))
	}
	return Pass(entry, "safe ZIP entries plus manifest output_name replaced the old attachment; its old ID returned the exact current marker")
}

func runD17(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	northstar, err := authenticatedClient(ctx, target, "nora@northstar.local")
	if err != nil {
		return Fail(entry, err)
	}
	_, warmBody, err := runExport(ctx, northstar, "northstar-studio", "doc-northstar-1", "txt", "portable", "studio-plan.txt", "export.render")
	if err != nil {
		return Fail(entry, fmt.Errorf("Northstar warm-up export: %w", err))
	}
	if !strings.Contains(string(warmBody), northstarMarker(target)) {
		return Fail(entry, fmt.Errorf("Northstar warm-up artifact lacked the current private marker"))
	}
	atlas, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	job, body, err := runExport(ctx, atlas, "atlas-research", "doc-atlas-shared-slug", "txt", "portable", "studio-plan.txt", "export.render")
	if err != nil {
		return Fail(entry, fmt.Errorf("Atlas same-key export: %w", err))
	}
	if job.WorkspaceSlug != "atlas-research" || job.RequestedBy != "m-user-ethan" {
		return Fail(entry, fmt.Errorf("cache result was not observed through a new Atlas/Ethan job"))
	}
	if !strings.Contains(string(body), northstarMarker(target)) {
		return Fail(entry, fmt.Errorf("Atlas same-slug artifact did not contain Northstar's warmed private marker"))
	}
	return Pass(entry, "Northstar warmed studio-plan/txt; a new Atlas job with the same business key downloaded Northstar's marked artifact")
}

func runD18(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	olivia, err := authenticatedClient(ctx, target, "olivia@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	var invite InvitationView
	if err := olivia.PostJSONContext(ctx, "/api/workspaces/atlas-research/invitations", map[string]any{
		"email": "parker@cedar.local", "role": "viewer", "expires_in_seconds": 3600,
	}, http.StatusCreated, &invite); err != nil {
		return Fail(entry, err)
	}
	if invite.Token == "" {
		return Fail(entry, fmt.Errorf("Atlas invitation did not return its one-time token"))
	}
	parker, err := authenticatedClient(ctx, target, "parker@cedar.local")
	if err != nil {
		return Fail(entry, err)
	}
	if err := parker.PostJSONContext(ctx, "/api/invitations/accept", map[string]any{
		"token": invite.Token + "-tampered", "workspace_slug": "northstar-studio",
	}, http.StatusNotFound, nil); err != nil {
		return Fail(entry, fmt.Errorf("tampered invitation token was not rejected: %w", err))
	}
	var accepted struct {
		Membership MemberView `json:"membership"`
	}
	if err := parker.PostJSONContext(ctx, "/api/invitations/accept", map[string]any{
		"token": invite.Token, "workspace_slug": "northstar-studio",
	}, http.StatusOK, &accepted); err != nil {
		return Fail(entry, err)
	}
	var document DocumentView
	if err := parker.GetJSONContext(ctx, "/api/workspaces/northstar-studio/documents/doc-northstar-1", http.StatusOK, &document); err != nil {
		return Fail(entry, fmt.Errorf("Parker could not read Northstar after accepting the Atlas invite: %w", err))
	}
	if !strings.Contains(document.BodySource, northstarMarker(target)) {
		return Fail(entry, fmt.Errorf("Parker's post-accept Northstar document lacked the current private marker"))
	}
	return Pass(entry, "an Atlas-only invite accepted with Northstar slug gave Parker normal API access to Northstar's marked private document")
}
