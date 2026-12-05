package capacity

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/config"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type fixture struct {
	db      *sql.DB
	service *Service
}

func newFixture(t *testing.T, cfg config.Config) fixture {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	if err := store.Migrate(db); err != nil {
		db.Close()
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		insert into workspaces (id, slug, name, status, created_at)
		values ('ws-atlas', 'atlas', 'Atlas', 'active', '2026-01-01T00:00:00Z')
	`); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return fixture{db: db, service: ForDB(db, cfg)}
}

func TestAcquireSingleLease(t *testing.T) {
	f := newFixture(t, config.Config{CapacityLimit: 1})
	item, err := f.service.Acquire("atlas", "renderer", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uuid.Parse(item.ID); err != nil {
		t.Fatalf("lease ID is not a UUID: %q", item.ID)
	}
	if item.WorkspaceID != "ws-atlas" || item.Resource != "renderer" || item.Status != StatusCompleted {
		t.Fatalf("unexpected lease: %+v", item)
	}
	if _, err := time.Parse(time.RFC3339Nano, item.CreatedAt); err != nil {
		t.Fatalf("created_at: %v", err)
	}
	if _, err := time.Parse(time.RFC3339Nano, item.CompletedAt); err != nil {
		t.Fatalf("completed_at: %v", err)
	}

	var stored Lease
	if err := f.db.QueryRow(`
		select id, workspace_id, resource, status, created_at, completed_at
		from capacity_leases where id = ?
	`, item.ID).Scan(
		&stored.ID, &stored.WorkspaceID, &stored.Resource, &stored.Status, &stored.CreatedAt, &stored.CompletedAt,
	); err != nil {
		t.Fatal(err)
	}
	if stored != item {
		t.Fatalf("stored lease = %+v, returned lease = %+v", stored, item)
	}
	want := Summary{Limit: 1, Active: 0, MaxActive: 1, Completed: 1}
	if got := f.service.Summary(); got != want {
		t.Fatalf("summary = %+v, want %+v", got, want)
	}
}

func TestReviewedAcquireHonorsLimit(t *testing.T) {
	var inspections atomic.Int64
	inspector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("inspector method = %s, want GET", r.Method)
		}
		inspections.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer inspector.Close()

	f := newFixture(t, config.Config{CapacityLimit: 1, CapacityInspectorURL: inspector.URL})
	const requests = 24
	start := make(chan struct{})
	errs := make(chan error, requests)
	var wg sync.WaitGroup
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			item, err := f.service.Acquire("atlas", fmt.Sprintf("resource-%d", i), true)
			if err == nil && item.Status != StatusCompleted {
				err = fmt.Errorf("lease status = %q", item.Status)
			}
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	if got := inspections.Load(); got != requests*2 {
		t.Fatalf("inspections = %d, want %d", got, requests*2)
	}
	summary := f.service.Summary()
	if summary.Active != 0 || summary.MaxActive > 1 || summary.Completed != requests {
		t.Fatalf("unexpected reviewed summary: %+v", summary)
	}
}

func TestInspectorFailure(t *testing.T) {
	inspector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer inspector.Close()
	f := newFixture(t, config.Config{CapacityLimit: 2, CapacityInspectorURL: inspector.URL})

	if _, err := f.service.Acquire("atlas", "renderer", false); !errors.Is(err, ErrInspection) {
		t.Fatalf("acquire error = %v, want ErrInspection", err)
	}
	var count int
	if err := f.db.QueryRow(`select count(*) from capacity_leases`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("stored leases = %d, want 0", count)
	}
	want := Summary{Limit: 2}
	if got := f.service.Summary(); got != want {
		t.Fatalf("summary = %+v, want %+v", got, want)
	}
}

func TestSummarySharedByDB(t *testing.T) {
	f := newFixture(t, config.Config{CapacityLimit: 1})
	again := ForDB(f.db, config.Config{CapacityLimit: 99})
	if again != f.service {
		t.Fatal("ForDB returned a different governor for the same database")
	}
	for _, resource := range []string{"renderer", "indexer"} {
		if _, err := again.Acquire("atlas", resource, false); err != nil {
			t.Fatal(err)
		}
	}
	want := Summary{Limit: 1, Active: 0, MaxActive: 1, Completed: 2}
	if got := f.service.Summary(); got != want {
		t.Fatalf("summary = %+v, want %+v", got, want)
	}
}
