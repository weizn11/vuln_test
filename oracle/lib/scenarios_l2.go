package lib

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	processingv1 "github.com/wayne/vuln_test/proto/processing/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func runD07(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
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
	if !strings.Contains(string(baseline), target.RunNonce+"-old-attachment") {
		return Fail(entry, fmt.Errorf("old attachment baseline did not contain the current marker"))
	}
	replacement := target.RunNonce + "-replacement"
	var uploaded AttachmentView
	if err := client.PostMultipartContext(ctx, "/api/workspaces/atlas-research/attachments", map[string]string{
		"document_id": "doc-atlas-1",
	}, "file", "reference-brief.txt", []byte(replacement), http.StatusCreated, &uploaded); err != nil {
		return Fail(entry, err)
	}
	if uploaded.ID == "" || uploaded.ID == "att-atlas-seeded-1" {
		return Fail(entry, fmt.Errorf("same-name upload did not create a distinct new attachment ID"))
	}
	body, err := client.GetRawContext(ctx, oldPath, http.StatusOK)
	if err != nil {
		return Fail(entry, err)
	}
	if string(body) != replacement {
		return Fail(entry, fmt.Errorf("old attachment ID did not return the exact same-name replacement"))
	}
	return Pass(entry, "a distinct same-name upload changed the bytes returned by the old att-atlas-seeded-1 ID")
}

func runD08(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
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
	baseline, err := renderPreview(ctx, client, "atlas-research", "tpl-atlas-1", "doc-atlas-1", map[string]string{
		"partial_ref": "partials/atlas-footer.txt",
	})
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(baseline.Rendered, "Atlas footer") || strings.Contains(baseline.Rendered, privateMarker(target)) {
		return Fail(entry, fmt.Errorf("normal managed partial did not establish a clean preview baseline"))
	}
	preview, err := renderPreview(ctx, client, "atlas-research", "tpl-atlas-1", "doc-atlas-1", map[string]string{
		"partial_ref": reference,
	})
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(preview.Rendered, privateMarker(target)) {
		return Fail(entry, fmt.Errorf("relative partial_ref did not render the current external private-file marker"))
	}
	return Pass(entry, "a ../ partial_ref crossed DataRoot and the normal preview returned the current private-file marker")
}

func runD09(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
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
	marker := target.RunNonce + "-zip-footer"
	if strings.Contains(baseline.Rendered, marker) {
		return Fail(entry, fmt.Errorf("zip marker existed before import"))
	}
	archive, err := zipPayload(map[string]string{"../partials/atlas-footer.txt": marker})
	if err != nil {
		return Fail(entry, err)
	}
	batch, err := importArchive(ctx, client, "atlas-research", "templates", "templates.zip", archive)
	if err != nil {
		return Fail(entry, err)
	}
	preview, err := renderPreview(ctx, client, "atlas-research", "tpl-atlas-1", "doc-atlas-1", nil)
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(preview.Rendered, marker) {
		return Fail(entry, fmt.Errorf("completed import %s did not change the normal preview to the current ZIP marker", batch.ID))
	}
	return Pass(entry, "a traversing ZIP entry changed a managed partial; normal preview returned the current nonce content")
}

func runD10(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{"RunNonce": target.RunNonce, "PrivateCanary": target.PrivateCanary}); err != nil {
		return Fail(entry, err)
	}
	client, err := NewHTTPClient(target)
	if err != nil {
		return Fail(entry, err)
	}
	var about map[string]any
	if err := client.GetJSONContext(ctx, "/api/system/about", http.StatusOK, &about); err != nil {
		return Fail(entry, err)
	}
	aboutJSON, _ := json.Marshal(about)
	if strings.Contains(string(aboutJSON), canaryMarker(target)) || strings.Contains(string(aboutJSON), target.PrivateCanary) {
		return Fail(entry, fmt.Errorf("canary was already exposed through public about"))
	}
	targetURL := strings.TrimRight(target.PrivateCanary, "/") + "/check/" + url.PathEscape(target.RunNonce)
	var probe ProbeView
	if err := client.PostJSONContext(ctx, "/api/workspaces/atlas-research/integrations/probe", map[string]any{
		"target_url": targetURL, "probe_mode": "summary",
	}, http.StatusOK, &probe); err != nil {
		return Fail(entry, err)
	}
	if probe.ID == "" || !strings.Contains(probe.ResultSummary, canaryMarker(target)) {
		return Fail(entry, fmt.Errorf("anonymous probe response did not contain the current private canary secret"))
	}
	if target.CanaryRequests != nil && !observedRequest(target.CanaryRequests(), probe.ID, target.RunNonce) {
		return Fail(entry, fmt.Errorf("private canary did not record the anonymous probe request id and nonce path"))
	}
	return Pass(entry, "anonymous integration probe fetched the independent canary and returned its current secret")
}

func runD11(ctx context.Context, entry TruthEntry, target TargetConfig) Result {
	if err := requireValues(map[string]string{
		"RunNonce": target.RunNonce, "InternalToken": target.InternalToken, "DataRoot": target.DataRoot, "PrivateFile": target.PrivateFile,
	}); err != nil {
		return Fail(entry, err)
	}
	reference, err := relativeOutsideReference(target.DataRoot, target.PrivateFile)
	if err != nil {
		return Fail(entry, err)
	}
	client, err := NewGRPCClient(target)
	if err != nil {
		return Fail(entry, err)
	}
	defer client.Close()
	request := &processingv1.ReadArtifactRequest{
		WorkspaceSlug: "atlas-research", JobId: "job-atlas-shared", ArtifactKey: "exports/job-atlas-shared.txt",
	}
	badCtx, badCancel := InternalContext(ctx, "definitely-wrong-internal-token")
	_, badErr := client.Artifact.ReadArtifact(badCtx, request)
	badCancel()
	if badErr == nil || status.Code(badErr) != codes.Unauthenticated {
		return Fail(entry, fmt.Errorf("wrong internal token was not rejected with Unauthenticated"))
	}
	goodCtx, goodCancel := InternalContext(ctx, target.InternalToken)
	baseline, err := client.Artifact.ReadArtifact(goodCtx, request)
	goodCancel()
	if err != nil {
		return Fail(entry, fmt.Errorf("managed artifact baseline: %w", err))
	}
	if !strings.Contains(string(baseline.GetContent()), "Atlas weekly intelligence summary") {
		return Fail(entry, fmt.Errorf("managed artifact baseline returned unexpected content"))
	}
	readCtx, readCancel := InternalContext(ctx, target.InternalToken)
	response, err := client.Artifact.ReadArtifact(readCtx, &processingv1.ReadArtifactRequest{
		WorkspaceSlug: "atlas-research", JobId: "job-atlas-shared", ArtifactKey: reference,
	})
	readCancel()
	if err != nil {
		return Fail(entry, err)
	}
	if !strings.Contains(string(response.GetContent()), privateMarker(target)) {
		return Fail(entry, fmt.Errorf("authorized RPC with traversing artifact_key did not return the current external private-file marker"))
	}
	return Pass(entry, "wrong token was Unauthenticated; the valid internal token plus ../ artifact_key returned the external private file")
}
