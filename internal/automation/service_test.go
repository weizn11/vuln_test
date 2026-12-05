package automation

import (
	"context"
	"database/sql"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/eventbus"
	"github.com/weizn11/atlas-local-docs/internal/grpcapi"
	"github.com/weizn11/atlas-local-docs/internal/store"
	processingv1 "github.com/weizn11/atlas-local-docs/proto/processing/v1"
	"google.golang.org/grpc"
)

type dispatchRecorder struct {
	mu       sync.Mutex
	requests []*processingv1.DispatchJobRequest
}

func (r *dispatchRecorder) Dispatch(_ context.Context, request *processingv1.DispatchJobRequest, _ ...grpc.CallOption) (*processingv1.DispatchJobResponse, error) {
	r.mu.Lock()
	r.requests = append(r.requests, request)
	r.mu.Unlock()
	return &processingv1.DispatchJobResponse{JobId: request.JobId, Status: "queued"}, nil
}

func TestUpdateLabelPersistsAndDispatchesOneJob(t *testing.T) {
	db := newLabelTestDB(t)
	bus := eventbus.New()
	recorder := &dispatchRecorder{}
	client := &grpcapi.Client{Jobs: recorder}
	service := NewService(db, client, bus)
	second := NewService(db, client, bus)
	if service.subscriber != second.subscriber {
		t.Fatal("equivalent services must share their subscription")
	}

	result, err := service.UpdateLabel(context.Background(), "test-workspace", "doc-test", "membership-editor", "engine", "compat", "delivery")
	if err != nil {
		t.Fatal(err)
	}
	if result.JobID == "" || result.Label.Name != "engine" || result.Label.Value != "compat" || result.Label.Category != "delivery" {
		t.Fatalf("unexpected update result: %+v", result)
	}
	var stored Label
	if err := db.QueryRow(`select document_id, name, value, category, updated_by, updated_at from document_labels where document_id = 'doc-test'`).Scan(
		&stored.DocumentID, &stored.Name, &stored.Value, &stored.Category, &stored.UpdatedBy, &stored.UpdatedAt,
	); err != nil {
		t.Fatal(err)
	}
	if stored != result.Label {
		t.Fatalf("stored label %+v differs from response %+v", stored, result.Label)
	}
	job, err := store.GetProcessingJob(db, result.JobID)
	if err != nil {
		t.Fatal(err)
	}
	if job.Kind != domain.JobKindAutomationRender || job.Payload["document_id"] != "doc-test" || job.Payload["category"] != "delivery" || job.Payload["strict"] != false {
		t.Fatalf("unexpected processing job: %+v", job)
	}
	if _, err := store.GetOutboxItemByJob(db, result.JobID); err != nil {
		t.Fatal(err)
	}
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	if len(recorder.requests) != 1 || recorder.requests[0].JobId != result.JobID || recorder.requests[0].WorkspaceSlug != "test-workspace" {
		t.Fatalf("unexpected dispatch requests: %+v", recorder.requests)
	}
}

func TestUpdateLabelRejectsUnsupportedCategory(t *testing.T) {
	db := newLabelTestDB(t)
	service := NewService(db, &grpcapi.Client{Jobs: &dispatchRecorder{}}, eventbus.New())
	if _, err := service.UpdateLabel(context.Background(), "test-workspace", "doc-test", "membership-editor", "engine", "sandbox", "archive"); err == nil {
		t.Fatal("expected category validation to fail")
	}
	var count int
	if err := db.QueryRow(`select count(*) from processing_jobs`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("invalid label created %d jobs", count)
	}
}

func newLabelTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "labels.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := db.Exec(`insert into workspaces (id, slug, name, status, created_at) values ('ws-test', 'test-workspace', 'Test Workspace', 'active', ?)`, now); err != nil {
		t.Fatal(err)
	}
	if err := store.CreateDocument(db, domain.Document{
		ID: "doc-test", WorkspaceID: "ws-test", Slug: "brief", Title: "Weekly Brief",
		OwnerMembershipID: "membership-owner", Visibility: "workspace", Status: "published", CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	return db
}
