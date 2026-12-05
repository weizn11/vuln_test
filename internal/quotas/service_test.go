package quotas

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

type serviceFixture struct {
	db      *sql.DB
	service *Service
}

func newServiceFixture(t *testing.T) serviceFixture {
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
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(`
		insert into workspaces (id, slug, name, status, created_at) values
			('ws-atlas', 'atlas', 'Atlas', 'active', '2026-01-01T00:00:00Z'),
			('ws-cedar', 'cedar', 'Cedar', 'active', '2026-01-01T00:00:00Z');
		insert into workspace_quotas (workspace_id, task_limit, task_used, updated_at) values
			('ws-atlas', 20, 18, '2026-01-01T00:00:00Z'),
			('ws-cedar', 20, 18, '2026-01-01T00:00:00Z');
	`); err != nil {
		t.Fatal(err)
	}
	return serviceFixture{db: db, service: NewService(db)}
}

func TestSingleReservationConfirmation(t *testing.T) {
	f := newServiceFixture(t)
	item, err := f.service.CreateReservation("atlas", 1, "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uuid.Parse(item.ID); err != nil {
		t.Fatalf("reservation ID is not a UUID: %q", item.ID)
	}
	if item.WorkspaceID != "ws-atlas" || item.Amount != 1 || item.Status != StatusPending || item.CreatedBy != "member-editor" {
		t.Fatalf("unexpected reservation: %+v", item)
	}
	assertUTCTime(t, item.CreatedAt)

	quota, err := f.service.Get("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if quota != (Quota{Limit: 20, Used: 18, Pending: 1, Remaining: 1}) {
		t.Fatalf("unexpected pending quota: %+v", quota)
	}

	item, err = f.service.ConfirmReservation("atlas", item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if item.Status != StatusConfirmed {
		t.Fatalf("reservation status = %q, want %q", item.Status, StatusConfirmed)
	}
	assertUTCTime(t, item.ConfirmedAt)
	quota, err = f.service.Get("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if quota != (Quota{Limit: 20, Used: 19, Pending: 0, Remaining: 1}) {
		t.Fatalf("unexpected confirmed quota: %+v", quota)
	}
	var updatedAt string
	if err := f.db.QueryRow(`select updated_at from workspace_quotas where workspace_id = 'ws-atlas'`).Scan(&updatedAt); err != nil {
		t.Fatal(err)
	}
	assertUTCTime(t, updatedAt)
}

func TestAuthorizationCountsPendingCapacity(t *testing.T) {
	f := newServiceFixture(t)
	if _, err := f.db.Exec(`update workspace_quotas set task_used = 19 where workspace_id = 'ws-atlas'`); err != nil {
		t.Fatal(err)
	}
	item, err := f.service.CreateAuthorization("atlas", 1, "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.CreateAuthorization("atlas", 1, "member-editor"); !errors.Is(err, ErrCapacity) {
		t.Fatalf("second authorization error = %v, want ErrCapacity", err)
	}
	quota, err := f.service.Get("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if quota != (Quota{Limit: 20, Used: 19, Pending: 1, Remaining: 0}) {
		t.Fatalf("unexpected authorization quota: %+v", quota)
	}
	if _, err := f.service.ConfirmAuthorization("atlas", item.ID); err != nil {
		t.Fatal(err)
	}
	quota, err = f.service.Get("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if quota != (Quota{Limit: 20, Used: 20, Pending: 0, Remaining: 0}) {
		t.Fatalf("unexpected confirmed authorization quota: %+v", quota)
	}
}

func TestRepeatedConfirmationDoesNotChangeUsage(t *testing.T) {
	for _, test := range []struct {
		name    string
		create  func(*Service, string, int, string) (Reservation, error)
		confirm func(*Service, string, string) (Reservation, error)
	}{
		{
			name: "reservation",
			create: func(s *Service, slug string, amount int, memberID string) (Reservation, error) {
				return s.CreateReservation(slug, amount, memberID)
			},
			confirm: func(s *Service, slug, id string) (Reservation, error) {
				return s.ConfirmReservation(slug, id)
			},
		},
		{
			name: "authorization",
			create: func(s *Service, slug string, amount int, memberID string) (Reservation, error) {
				return s.CreateAuthorization(slug, amount, memberID)
			},
			confirm: func(s *Service, slug, id string) (Reservation, error) {
				return s.ConfirmAuthorization(slug, id)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			f := newServiceFixture(t)
			item, err := test.create(f.service, "atlas", 1, "member-editor")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := test.confirm(f.service, "atlas", item.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := test.confirm(f.service, "atlas", item.ID); !errors.Is(err, ErrInvalidState) {
				t.Fatalf("repeated confirmation error = %v, want ErrInvalidState", err)
			}
			quota, err := f.service.Get("atlas")
			if err != nil {
				t.Fatal(err)
			}
			if quota.Used != 19 || quota.Pending != 0 {
				t.Fatalf("repeated confirmation changed quota: %+v", quota)
			}
		})
	}
}

func TestWorkspaceIsolation(t *testing.T) {
	f := newServiceFixture(t)
	item, err := f.service.CreateReservation("atlas", 1, "member-editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.ConfirmReservation("cedar", item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace confirmation error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.ConfirmAuthorization("cedar", item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("cross-workspace authorization error = %v, want ErrNotFound", err)
	}
	if _, err := f.service.CreateAuthorization("cedar", 1, "member-editor"); err != nil {
		t.Fatalf("independent workspace authorization: %v", err)
	}

	atlas, err := f.service.Get("atlas")
	if err != nil {
		t.Fatal(err)
	}
	cedar, err := f.service.Get("cedar")
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Used != 18 || atlas.Pending != 1 || cedar.Used != 18 || cedar.Pending != 1 {
		t.Fatalf("workspace totals changed unexpectedly: atlas=%+v cedar=%+v", atlas, cedar)
	}
	if _, err := f.service.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing workspace error = %v, want ErrNotFound", err)
	}
}

func assertUTCTime(t *testing.T, value string) {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		t.Fatalf("timestamp %q is not RFC3339: %v", value, err)
	}
	if value != parsed.UTC().Format(time.RFC3339) {
		t.Fatalf("timestamp %q is not in UTC RFC3339 form", value)
	}
}
