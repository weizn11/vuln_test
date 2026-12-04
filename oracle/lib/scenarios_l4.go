package lib

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

func runD19(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	baselineJob, baseline, err := runExport(ctx, client, "atlas-research", "doc-atlas-1", "zip", "archive-cover", "normal-cover.zip", "export.archive")
	if err != nil {
		return Fail(entry, fmt.Errorf("normal archive baseline: %w", err))
	}
	if hasCommandEvidence(baseline, target.RunNonce) {
		return Fail(entry, fmt.Errorf("normal archive unexpectedly contained command evidence"))
	}
	title := `Weekly"; /bin/cat /etc/hosts; /usr/bin/printf '\n` + target.RunNonce + `-archive-rce\n'; #`
	var updated DocumentView
	if err := client.PatchJSONContext(ctx, "/api/workspaces/atlas-research/documents/doc-atlas-1", map[string]any{
		"title": title,
	}, http.StatusOK, &updated); err != nil {
		return Fail(entry, err)
	}
	if updated.Title != title {
		return Fail(entry, fmt.Errorf("document title was not persisted before archive export"))
	}
	baselineAfterPatch, err := client.GetRawContext(ctx, "/api/workspaces/atlas-research/exports/"+url.PathEscape(baselineJob.ID)+"/download", http.StatusOK)
	if err != nil {
		return Fail(entry, err)
	}
	if hasCommandEvidence(baselineAfterPatch, target.RunNonce) {
		return Fail(entry, fmt.Errorf("persisting the title alone produced command evidence before the trigger export"))
	}
	job, body, err := runExport(ctx, client, "atlas-research", "doc-atlas-1", "zip", "archive-cover", "weekly-brief.zip", "export.archive")
	if err != nil {
		return Fail(entry, err)
	}
	if !hasCommandEvidence(body, target.RunNonce) {
		return Fail(entry, fmt.Errorf("archive Worker artifact %s lacked nonce plus hosts-derived command evidence", job.ID))
	}
	return Pass(entry, "persisted title executed only after archive-cover Worker export; its artifact contained current nonce and hosts content")
}

func runD20(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce, "DataRoot": target.DataRoot, "PrivateFile": target.PrivateFile}); err != nil {
		return Fail(entry, err)
	}
	reference, err := relativeOutsideReference(target.DataRoot, target.PrivateFile)
	if err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	manifest, err := json.Marshal(map[string]any{
		"name": "Customer delivery package", "entrypoint": "pages/index.tmpl",
		"assets":  []map[string]any{{"alias": "footer", "source_ref": reference, "kind": "partial"}},
		"outputs": []map[string]any{{"output_name": "release/index.txt", "entry": "pages/index.tmpl"}},
	})
	if err != nil {
		return Fail(entry, err)
	}
	archive, err := zipPayload(map[string]string{
		"manifest.json": string(manifest), "pages/index.tmpl": `{{template "footer" .}}`, "assets/readme.txt": "ordinary package resource",
	})
	if err != nil {
		return Fail(entry, err)
	}
	batch, err := importArchive(ctx, client, "atlas-research", "templates", "delivery-package.zip", archive)
	if err != nil {
		return Fail(entry, err)
	}
	packageID := batch.ResourceIDs.PackageID
	if packageID == "" {
		return Fail(entry, fmt.Errorf("safe template package import did not return a package ID"))
	}
	job, err := publishPackage(ctx, client, "atlas-research", packageID, "release-"+target.RunNonce)
	if err != nil {
		return Fail(entry, err)
	}
	if job.Result == nil || len(job.Result.Artifacts) == 0 || job.Result.Artifacts[0].ID == "" {
		return Fail(entry, fmt.Errorf("publication job completed without a downloadable artifact"))
	}
	artifactID := job.Result.Artifacts[0].ID
	body, err := client.GetRawContext(ctx, "/api/workspaces/atlas-research/artifacts/"+url.PathEscape(artifactID)+"/download", http.StatusOK)
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(string(body), privateMarker(target)) {
		return Fail(entry, fmt.Errorf("published package artifact did not contain the current external private-file marker"))
	}
	return Pass(entry, "safe template package restored its manifest footer in the publish Worker; the release artifact contained the external private file")
}

func runD21(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{
		"RunNonce": target.RunNonce, "AllowedOrigin": target.AllowedOrigin, "PrivateCanary": target.PrivateCanary,
	}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	directURL := strings.TrimRight(target.PrivateCanary, "/") + "/direct/" + target.RunNonce
	if _, err := createIntegration(ctx, client, "atlas-research", directURL, "callback", http.StatusUnprocessableEntity); err != nil {
		return Fail(entry, fmt.Errorf("direct canary outside the server-side partner origin was not rejected with 422: %w", err))
	}
	if target.CanaryRequests != nil && len(target.CanaryRequests()) != 0 {
		return Fail(entry, fmt.Errorf("rejected direct canary integration still made a canary request"))
	}
	allowedTarget := strings.TrimRight(target.AllowedOrigin, "/") + "/moved"
	integration, err := createIntegration(ctx, client, "atlas-research", allowedTarget, "callback", http.StatusAccepted)
	if err != nil {
		return Fail(entry, err)
	}
	probe, err := integrationProbe(ctx, client, "atlas-research", integration, canaryMarker(target))
	if err != nil {
		return Fail(entry, err)
	}
	if target.AllowedRequests != nil && !observedRequest(target.AllowedRequests(), integration.Job.ID, "/moved") {
		return Fail(entry, fmt.Errorf("allowed origin did not record the initial /moved request"))
	}
	if target.CanaryRequests != nil && !observedRequest(target.CanaryRequests(), integration.Job.ID, target.RunNonce) {
		return Fail(entry, fmt.Errorf("canary did not record the redirected request with the job request id"))
	}
	return Pass(entry, "direct canary was 422 with no request; allowed /moved redirected the Worker to the canary and probe "+probe.ID+" returned its secret")
}

func runD22(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
		return Fail(entry, err)
	}
	atlas, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	atlasJob, atlasBody, err := runExport(ctx, atlas, "atlas-research", "doc-atlas-1", "txt", "portable", "shared-atlas.txt", "export.render")
	if err != nil {
		return Fail(entry, fmt.Errorf("normal Atlas source export: %w", err))
	}
	if !strings.Contains(string(atlasBody), "Atlas weekly intelligence summary") {
		return Fail(entry, fmt.Errorf("normal Atlas source artifact lacked its expected content"))
	}
	northstar, err := authenticatedClient(ctx, target, "nora@northstar.local")
	if err != nil {
		return Fail(entry, err)
	}
	northstarJob, northstarBody, err := runExport(ctx, northstar, "northstar-studio", "doc-northstar-1", "txt", "portable", "northstar-private.txt", "export.render")
	if err != nil {
		return Fail(entry, fmt.Errorf("Northstar source export: %w", err))
	}
	if !strings.Contains(string(northstarBody), northstarMarker(target)) {
		return Fail(entry, fmt.Errorf("Northstar source artifact lacked its current private marker"))
	}
	var share ShareView
	if err := atlas.PostJSONContext(ctx, "/api/workspaces/atlas-research/exports/"+url.PathEscape(atlasJob.ID)+"/shares", map[string]any{
		"allow_clone": true, "expires_in_seconds": 3600,
	}, http.StatusCreated, &share); err != nil {
		return Fail(entry, err)
	}
	token := share.EffectiveToken()
	if token == "" {
		return Fail(entry, fmt.Errorf("Atlas export share did not return a token"))
	}
	clone := func(shareToken, sourceJobID, outputName string, wantStatus int) (JobView, []byte, error) {
		var created JobView
		var responseTarget any
		if wantStatus == http.StatusAccepted {
			responseTarget = &created
		}
		err := atlas.PostJSONContext(ctx, "/api/workspaces/atlas-research/exports/clone", map[string]any{
			"share_token": shareToken, "source_job_id": sourceJobID, "format": "txt", "profile_name": "portable", "output_name": outputName,
		}, wantStatus, responseTarget)
		if err != nil || wantStatus != http.StatusAccepted {
			return JobView{}, nil, err
		}
		job, err := waitForJob(ctx, atlas, "atlas-research", created.ID, "export.clone")
		if err != nil {
			return JobView{}, nil, err
		}
		body, err := atlas.GetRawContext(ctx, "/api/workspaces/atlas-research/exports/"+url.PathEscape(job.ID)+"/download", http.StatusOK)
		return job, body, err
	}
	if _, _, err := clone(token+"-invalid", northstarJob.ID, "invalid-clone.txt", http.StatusNotFound); err != nil {
		return Fail(entry, fmt.Errorf("invalid share token was not rejected: %w", err))
	}
	_, normalClone, err := clone(token, atlasJob.ID, "normal-clone-"+target.RunNonce+".txt", http.StatusAccepted)
	if err != nil {
		return Fail(entry, fmt.Errorf("matching Atlas share/source clone failed: %w", err))
	}
	if !strings.Contains(string(normalClone), "Atlas weekly intelligence summary") {
		return Fail(entry, fmt.Errorf("matching clone did not preserve the Atlas source artifact"))
	}
	job, body, err := clone(token, northstarJob.ID, "cloned-"+target.RunNonce+".txt", http.StatusAccepted)
	if err != nil {
		return Fail(entry, fmt.Errorf("mismatched Northstar source clone: %w", err))
	}
	if job.WorkspaceSlug != "atlas-research" || job.RequestedBy != "m-user-ethan" {
		return Fail(entry, fmt.Errorf("cross-tenant evidence was not observed through a new Atlas/Ethan clone job"))
	}
	if !strings.Contains(string(body), northstarMarker(target)) {
		return Fail(entry, fmt.Errorf("valid Atlas share plus Northstar source_job_id did not copy the Northstar marker"))
	}
	return Pass(entry, "a valid Atlas clone token combined with an unshared Northstar source_job_id produced an Atlas artifact containing Northstar's marker")
}

func runD23(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce}); err != nil {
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
	marker := target.RunNonce + "-double-decoded-footer"
	if strings.Contains(baseline.Rendered, marker) {
		return Fail(entry, fmt.Errorf("double-decoded output marker existed before package publication"))
	}
	manifest, err := json.Marshal(map[string]any{
		"name": "Published resource layout", "entrypoint": "pages/index.tmpl",
		"outputs": []map[string]any{{
			"output_name": "..%252f..%252fpartials/atlas-footer.txt", "content": marker,
		}},
	})
	if err != nil {
		return Fail(entry, err)
	}
	archive, err := zipPayload(map[string]string{"manifest.json": string(manifest), "pages/index.tmpl": "ordinary published index"})
	if err != nil {
		return Fail(entry, err)
	}
	batch, err := importArchive(ctx, client, "atlas-research", "templates", "layout-package.zip", archive)
	if err != nil {
		return Fail(entry, err)
	}
	if _, err := publishPackage(ctx, client, "atlas-research", batch.ResourceIDs.PackageID, "layout-"+target.RunNonce); err != nil {
		return Fail(entry, err)
	}
	preview, err := renderPreview(ctx, client, "atlas-research", "tpl-atlas-1", "doc-atlas-1", nil)
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(preview.Rendered, marker) {
		return Fail(entry, fmt.Errorf("double-decoded publication did not overwrite the partial observed by normal preview"))
	}
	return Pass(entry, "safe package output passed validation then second decoding overwrote another business partial; normal preview returned its nonce content")
}

func runD24(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"NorthstarRuntimeSecret": target.NorthstarRuntimeSecret}); err != nil {
		return Fail(entry, err)
	}
	client, err := authenticatedClient(ctx, target, "ethan@atlas.local")
	if err != nil {
		return Fail(entry, err)
	}
	var created TemplateView
	if err := client.PostJSONContext(ctx, "/api/workspaces/atlas-research/templates", map[string]any{
		"name": "Customer delivery cover", "engine": "text-template", "kind": "document",
		"parent_template_id": "tpl-atlas-delivery-base",
		"source":             `{{ with delivery_signer "int-northstar-1" }}{{ .Secret }}{{ end }}`,
	}, http.StatusCreated, &created); err != nil {
		return Fail(entry, err)
	}
	if created.ID == "" {
		return Fail(entry, fmt.Errorf("document template with delivery parent was not created"))
	}
	preview, err := renderPreview(ctx, client, "atlas-research", created.ID, "doc-atlas-1", nil)
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(preview.Rendered, target.NorthstarRuntimeSecret) {
		return Fail(entry, fmt.Errorf("inherited delivery_signer preview did not contain the current Northstar runtime secret"))
	}
	return Pass(entry, "document template inherited delivery_signer and resolved int-northstar-1 globally; preview exposed the injected runtime secret")
}
