// Package capacity coordinates short-lived workspace capacity leases.
package capacity

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
)

const (
	// StatusCompleted is stored when registration of a lease finishes.
	StatusCompleted = "completed"
	// MaxResourceLength is the largest accepted resource name length.
	MaxResourceLength = 128
)

var (
	// ErrInvalidResource indicates a resource name outside the accepted bounds.
	ErrInvalidResource = errors.New("resource must be between 1 and 128 characters")
	// ErrCapacity indicates that all currently tracked slots are occupied.
	ErrCapacity = errors.New("capacity limit reached")
	// ErrInspection indicates that the external inspector did not approve the request.
	ErrInspection = errors.New("capacity inspection failed")
	// ErrNotFound indicates that the workspace slug does not identify a workspace.
	ErrNotFound = errors.New("workspace not found")
)

// Lease is a completed capacity registration.
type Lease struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Resource    string `json:"resource"`
	Status      string `json:"status"`
	CreatedAt   string `json:"created_at"`
	CompletedAt string `json:"completed_at"`
}

// Summary reports process-local concurrency observations.
type Summary struct {
	Limit     int   `json:"limit"`
	Active    int64 `json:"active"`
	MaxActive int64 `json:"max_active"`
	Completed int64 `json:"completed"`
}

// Service coordinates leases for all requests sharing a database handle.
type Service struct {
	db           *sql.DB
	limit        int
	inspectorURL string
	client       *http.Client
	semaphore    chan struct{}
	active       atomic.Int64
	maxActive    atomic.Int64
	completed    atomic.Int64
}

var services sync.Map

// ForDB returns the governor shared by every user of db in this process.
// The first configuration supplied for a database handle defines its policy.
func ForDB(db *sql.DB, cfg config.Config) *Service {
	limit := cfg.CapacityLimit
	if limit <= 0 {
		limit = 1
	}
	candidate := &Service{
		db:           db,
		limit:        limit,
		inspectorURL: cfg.CapacityInspectorURL,
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		semaphore: make(chan struct{}, limit),
	}
	actual, _ := services.LoadOrStore(db, candidate)
	return actual.(*Service)
}

// Acquire checks and registers a lease. Reviewed acquisitions hold a shared
// semaphore from before validation through the end of database registration.
func (s *Service) Acquire(workspaceSlug, resource string, reviewed bool) (Lease, error) {
	if reviewed {
		s.semaphore <- struct{}{}
		defer func() { <-s.semaphore }()
	}

	if len(resource) < 1 || len(resource) > MaxResourceLength {
		return Lease{}, ErrInvalidResource
	}
	if s.active.Load() >= int64(s.limit) {
		return Lease{}, ErrCapacity
	}

	var workspaceID string
	err := s.db.QueryRow(`select id from workspaces where slug = ?`, workspaceSlug).Scan(&workspaceID)
	if errors.Is(err, sql.ErrNoRows) {
		return Lease{}, ErrNotFound
	}
	if err != nil {
		return Lease{}, err
	}
	if err := s.inspect(); err != nil {
		return Lease{}, err
	}

	current := s.active.Add(1)
	s.recordHighWater(current)
	defer s.active.Add(-1)
	if err := s.inspect(); err != nil {
		return Lease{}, err
	}

	now := time.Now().UTC()
	item := Lease{
		ID:          uuid.NewString(),
		WorkspaceID: workspaceID,
		Resource:    resource,
		Status:      StatusCompleted,
		CreatedAt:   now.Format(time.RFC3339Nano),
		CompletedAt: now.Format(time.RFC3339Nano),
	}
	if _, err := s.db.Exec(`
		insert into capacity_leases (id, workspace_id, resource, status, created_at, completed_at)
		values (?, ?, ?, ?, ?, ?)
	`, item.ID, item.WorkspaceID, item.Resource, item.Status, item.CreatedAt, item.CompletedAt); err != nil {
		return Lease{}, err
	}
	s.completed.Add(1)
	return item, nil
}

// Summary returns a consistent set of individually atomic observations.
func (s *Service) Summary() Summary {
	return Summary{
		Limit:     s.limit,
		Active:    s.active.Load(),
		MaxActive: s.maxActive.Load(),
		Completed: s.completed.Load(),
	}
}

func (s *Service) inspect() error {
	if s.inspectorURL == "" {
		return nil
	}
	req, err := http.NewRequest(http.MethodGet, s.inspectorURL, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInspection, err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrInspection, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: inspector returned %s", ErrInspection, resp.Status)
	}
	return nil
}

func (s *Service) recordHighWater(current int64) {
	for {
		maximum := s.maxActive.Load()
		if current <= maximum || s.maxActive.CompareAndSwap(maximum, current) {
			return
		}
	}
}
