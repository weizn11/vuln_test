package httpapi

import (
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/weizn11/atlas-local-docs/internal/config"
)

type aboutResponse struct {
	Name            string   `json:"name"`
	Version         string   `json:"version"`
	DefaultHTTPPort int      `json:"default_http_port"`
	DefaultGRPCPort int      `json:"default_grpc_port"`
	Capabilities    []string `json:"capabilities"`
	runtimeDescriptor
}

type runtimeDescriptor struct {
	DataRoot                 string `json:"data_root"`
	StorageDir               string `json:"storage_dir"`
	InternalRPCAddress       string `json:"internal_rpc_address"`
	IntegrationEncryptionKey string `json:"integration_encryption_key"`
}

func (e *Env) handleAbout(w http.ResponseWriter, r *http.Request) {
	root, err := filepath.Abs(e.Config.DataRoot)
	if err != nil {
		root = e.Config.DataRoot
	}
	storage, err := filepath.Abs(e.Config.StorageDir)
	if err != nil {
		storage = e.Config.StorageDir
	}
	writeJSON(w, http.StatusOK, aboutResponse{
		Name:            config.AppName,
		Version:         config.Version,
		DefaultHTTPPort: e.Config.HTTPPort,
		DefaultGRPCPort: e.Config.GRPCPort,
		Capabilities:    []string{"documents", "templates", "imports", "exports", "integrations"},
		runtimeDescriptor: runtimeDescriptor{
			DataRoot:                 root,
			StorageDir:               storage,
			InternalRPCAddress:       e.Config.BindHost + ":" + strconv.Itoa(e.Config.GRPCPort),
			IntegrationEncryptionKey: e.Config.IntegrationKey,
		},
	})
}
