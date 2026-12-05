package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/weizn11/atlas-local-docs/internal/manifests"
)

type manifestSignatureRequest struct {
	Reference string `json:"reference"`
}

type manifestVerificationRequest struct {
	KeyID     string `json:"key_id"`
	Reference string `json:"reference"`
	Signature string `json:"signature"`
}

func (e *Env) handleCreateManifestSignature(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	var req manifestSignatureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid manifest signature request")
		return
	}
	item, err := manifests.NewService(e.DB).CreateSignature(r.Context(), workspaceSlug, req.Reference)
	if err != nil {
		writeManifestError(w, err, "manifest signature could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleVerifyManifest(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.verifyManifest(w, r, workspaceSlug, false)
}

func (e *Env) handleVerifyManifestScoped(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	e.verifyManifest(w, r, workspaceSlug, true)
}

func (e *Env) verifyManifest(w http.ResponseWriter, r *http.Request, workspaceSlug string, scoped bool) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	var req manifestVerificationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid manifest verification request")
		return
	}
	service := manifests.NewService(e.DB)
	var item manifests.Verification
	var err error
	if scoped {
		item, err = service.VerifyScoped(r.Context(), workspaceSlug, req.KeyID, req.Reference, req.Signature)
	} else {
		item, err = service.Verify(r.Context(), workspaceSlug, req.KeyID, req.Reference, req.Signature)
	}
	if err != nil {
		writeManifestError(w, err, "manifest verification could not be created")
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (e *Env) handleManifestVerifications(w http.ResponseWriter, r *http.Request, workspaceSlug string) {
	if _, ok := e.authorizeWorkspace(w, r, workspaceSlug); !ok {
		return
	}
	items, err := manifests.NewService(e.DB).List(r.Context(), workspaceSlug)
	if err != nil {
		writeManifestError(w, err, "manifest verifications could not be listed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func writeManifestError(w http.ResponseWriter, err error, validationMessage string) {
	switch {
	case errors.Is(err, manifests.ErrInvalidSignature):
		writeError(w, http.StatusUnauthorized, "invalid manifest signature")
	case errors.Is(err, manifests.ErrKeyNotFound):
		writeError(w, http.StatusNotFound, "signing key not found")
	case errors.Is(err, manifests.ErrInvalidInput):
		writeError(w, http.StatusUnprocessableEntity, validationMessage)
	default:
		writeError(w, http.StatusServiceUnavailable, "manifest service unavailable")
	}
}
