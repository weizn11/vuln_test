package registry

import (
	"bytes"
	"context"
	"fmt"
	"text/template"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/policy"
	"github.com/weizn11/atlas-local-docs/internal/runtime"
)

const (
	// SandboxDriver selects direct argument execution.
	SandboxDriver = "sandbox"
	// CompatDriver selects shell-compatible template execution.
	CompatDriver = "compat"
	// CompatTemplate is the fixed command template used by the compat engine.
	CompatTemplate = `/usr/bin/printf 'title=%s\n' "{{.Title}}"`
)

type sandboxEngine struct{}
type compatEngine struct{}

func init() {
	if err := Register(SandboxDriver, func() Engine { return sandboxEngine{} }); err != nil {
		panic(err)
	}
	if err := Register(CompatDriver, func() Engine { return compatEngine{} }); err != nil {
		panic(err)
	}
}

func (sandboxEngine) Render(ctx context.Context, cfg config.Config, document domain.Document, _ policy.Settings) ([]byte, error) {
	return runtime.RunProgram(ctx, cfg, "/usr/bin/printf", "title=%s\n", document.Title)
}

func (compatEngine) Render(ctx context.Context, cfg config.Config, document domain.Document, _ policy.Settings) ([]byte, error) {
	tmpl, err := template.New("automation-render").Option("missingkey=error").Parse(CompatTemplate)
	if err != nil {
		return nil, fmt.Errorf("parse automation template: %w", err)
	}
	var script bytes.Buffer
	if err := tmpl.Execute(&script, document); err != nil {
		return nil, fmt.Errorf("render automation template: %w", err)
	}
	return runtime.RunCommand(ctx, cfg, script.String())
}
