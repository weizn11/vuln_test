package httpapi

import (
	"net/http"

	"github.com/wayne/vuln_test/internal/auth"
	"github.com/wayne/vuln_test/internal/config"
)

func (e *Env) handleAbout(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":               config.AppName,
		"version":            config.Version,
		"default_http_port":  e.Config.HTTPPort,
		"default_grpc_port":  e.Config.GRPCPort,
		"runtime_root":       e.Config.DataRoot,
		"internal_loopback":  "127.0.0.1",
		"demo_accounts":      []string{"olivia@atlas.local", "ethan@atlas.local", "vera@atlas.local", "nora@northstar.local", "leo@northstar.local"},
		"default_password":   auth.DemoPassword,
		"internal_token_hint": "kept outside public docs",
	})
}
