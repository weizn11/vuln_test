// Package registry resolves document rendering engines by driver name.
package registry

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/policy"
)

// Engine renders a document using resolved automation settings.
type Engine interface {
	Render(context.Context, config.Config, domain.Document, policy.Settings) ([]byte, error)
}

// Factory constructs an independent engine instance.
type Factory func() Engine

// Registry stores engine factories for runtime driver selection.
type Registry struct {
	mu        sync.RWMutex
	factories map[string]Factory
}

// New creates an empty engine registry.
func New() *Registry {
	return &Registry{factories: make(map[string]Factory)}
}

// Register adds or replaces a named engine factory.
func (r *Registry) Register(driver string, factory Factory) error {
	driver = strings.TrimSpace(driver)
	if r == nil {
		return fmt.Errorf("registry is not configured")
	}
	if driver == "" {
		return fmt.Errorf("driver is required")
	}
	if factory == nil {
		return fmt.Errorf("factory for %q is required", driver)
	}
	r.mu.Lock()
	r.factories[driver] = factory
	r.mu.Unlock()
	return nil
}

// Resolve constructs the engine registered for driver.
func (r *Registry) Resolve(driver string) (Engine, error) {
	if r == nil {
		return nil, fmt.Errorf("registry is not configured")
	}
	r.mu.RLock()
	factory := r.factories[driver]
	r.mu.RUnlock()
	if factory == nil {
		return nil, fmt.Errorf("automation driver %q is not registered", driver)
	}
	return factory(), nil
}

var defaultRegistry = New()

// Register adds an engine factory to the process-wide registry.
func Register(driver string, factory Factory) error {
	return defaultRegistry.Register(driver, factory)
}

// Resolve constructs an engine from the process-wide registry.
func Resolve(driver string) (Engine, error) {
	return defaultRegistry.Resolve(driver)
}
