package quotas

import (
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	StatusPending   = "pending"
	StatusConfirmed = "confirmed"
	MaxAmount       = 100
)

var (
	ErrNotFound      = errors.New("quota resource not found")
	ErrInvalidAmount = errors.New("amount must be between 1 and 100")
	ErrCapacity      = errors.New("quota capacity exceeded")
	ErrInvalidState  = errors.New("reservation is not pending")
)

// Reservation is a two-stage request for workspace task capacity.
type Reservation struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	Amount      int    `json:"amount"`
	Status      string `json:"status"`
	CreatedBy   string `json:"created_by"`
	CreatedAt   string `json:"created_at"`
	ConfirmedAt string `json:"confirmed_at"`
}

// Quota summarizes used, pending, and remaining workspace task capacity.
type Quota struct {
	Limit     int `json:"limit"`
	Used      int `json:"used"`
	Pending   int `json:"pending"`
	Remaining int `json:"remaining"`
}

// Service manages workspace quota reservations.
type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

// CreateReservation creates a pending reservation using currently used capacity.
func (s *Service) CreateReservation(workspaceSlug string, amount int, memberID string) (Reservation, error) {
	return s.create(workspaceSlug, amount, memberID, false)
}

// CreateAuthorization creates a pending reservation using used and pending capacity.
func (s *Service) CreateAuthorization(workspaceSlug string, amount int, memberID string) (Reservation, error) {
	return s.create(workspaceSlug, amount, memberID, true)
}

func (s *Service) create(workspaceSlug string, amount int, memberID string, includePending bool) (Reservation, error) {
	if amount <= 0 || amount > MaxAmount {
		return Reservation{}, ErrInvalidAmount
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return Reservation{}, err
	}
	defer tx.Rollback()

	quota, err := findQuota(tx, workspaceSlug)
	if err != nil {
		return Reservation{}, err
	}
	reserved := quota.Used
	if includePending {
		reserved += quota.Pending
	}
	if amount > quota.Limit-reserved {
		return Reservation{}, ErrCapacity
	}

	now := nowRFC3339()
	item := Reservation{
		ID:          uuid.NewString(),
		WorkspaceID: quota.WorkspaceID,
		Amount:      amount,
		Status:      StatusPending,
		CreatedBy:   memberID,
		CreatedAt:   now,
	}
	if _, err := tx.Exec(`
		insert into quota_reservations (
			id, workspace_id, amount, status, created_by, created_at, confirmed_at
		) values (?, ?, ?, ?, ?, ?, '')
	`, item.ID, item.WorkspaceID, item.Amount, item.Status, item.CreatedBy, item.CreatedAt); err != nil {
		return Reservation{}, err
	}
	if err := tx.Commit(); err != nil {
		return Reservation{}, err
	}
	return item, nil
}

// ConfirmReservation confirms a pending reservation and increments usage.
func (s *Service) ConfirmReservation(workspaceSlug, reservationID string) (Reservation, error) {
	return s.confirm(workspaceSlug, reservationID, false)
}

// ConfirmAuthorization rechecks capacity before confirming and incrementing usage.
func (s *Service) ConfirmAuthorization(workspaceSlug, reservationID string) (Reservation, error) {
	return s.confirm(workspaceSlug, reservationID, true)
}

func (s *Service) confirm(workspaceSlug, reservationID string, recheckCapacity bool) (Reservation, error) {
	tx, err := s.DB.Begin()
	if err != nil {
		return Reservation{}, err
	}
	defer tx.Rollback()

	item, err := findReservation(tx, workspaceSlug, reservationID)
	if err != nil {
		return Reservation{}, err
	}
	if item.Status != StatusPending {
		return Reservation{}, ErrInvalidState
	}
	if recheckCapacity {
		quota, err := findQuota(tx, workspaceSlug)
		if err != nil {
			return Reservation{}, err
		}
		if item.Amount > quota.Limit-quota.Used {
			return Reservation{}, ErrCapacity
		}
	}

	now := nowRFC3339()
	result, err := tx.Exec(`
		update quota_reservations
		set status = ?, confirmed_at = ?
		where id = ? and workspace_id = ? and status = ?
	`, StatusConfirmed, now, item.ID, item.WorkspaceID, StatusPending)
	if err != nil {
		return Reservation{}, err
	}
	if err := requireOneRow(result, ErrInvalidState); err != nil {
		return Reservation{}, err
	}

	if recheckCapacity {
		result, err = tx.Exec(`
			update workspace_quotas
			set task_used = task_used + ?, updated_at = ?
			where workspace_id = ? and task_used + ? <= task_limit
		`, item.Amount, now, item.WorkspaceID, item.Amount)
	} else {
		result, err = tx.Exec(`
			update workspace_quotas
			set task_used = task_used + ?, updated_at = ?
			where workspace_id = ?
		`, item.Amount, now, item.WorkspaceID)
	}
	if err != nil {
		return Reservation{}, err
	}
	capacityErr := ErrNotFound
	if recheckCapacity {
		capacityErr = ErrCapacity
	}
	if err := requireOneRow(result, capacityErr); err != nil {
		return Reservation{}, err
	}

	item.Status = StatusConfirmed
	item.ConfirmedAt = now
	if err := tx.Commit(); err != nil {
		return Reservation{}, err
	}
	return item, nil
}

// Get returns the current quota summary for a workspace.
func (s *Service) Get(workspaceSlug string) (Quota, error) {
	quota, err := findQuota(s.DB, workspaceSlug)
	if err != nil {
		return Quota{}, err
	}
	return quota.summary(), nil
}

type quotaRecord struct {
	WorkspaceID string
	Limit       int
	Used        int
	Pending     int
	UpdatedAt   string
}

func (q quotaRecord) summary() Quota {
	return Quota{
		Limit:     q.Limit,
		Used:      q.Used,
		Pending:   q.Pending,
		Remaining: q.Limit - q.Used - q.Pending,
	}
}

type queryRower interface {
	QueryRow(query string, args ...any) *sql.Row
}

func findQuota(q queryRower, workspaceSlug string) (quotaRecord, error) {
	var item quotaRecord
	err := q.QueryRow(`
		select q.workspace_id, q.task_limit, q.task_used, q.updated_at,
			(select coalesce(sum(r.amount), 0)
			 from quota_reservations r
			 where r.workspace_id = q.workspace_id and r.status = ?)
		from workspace_quotas q
		join workspaces w on w.id = q.workspace_id
		where w.slug = ?
	`, StatusPending, workspaceSlug).Scan(
		&item.WorkspaceID, &item.Limit, &item.Used, &item.UpdatedAt, &item.Pending,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return quotaRecord{}, ErrNotFound
	}
	return item, err
}

func findReservation(q queryRower, workspaceSlug, reservationID string) (Reservation, error) {
	var item Reservation
	err := q.QueryRow(`
		select r.id, r.workspace_id, r.amount, r.status, r.created_by, r.created_at, r.confirmed_at
		from quota_reservations r
		join workspaces w on w.id = r.workspace_id
		where w.slug = ? and r.id = ?
	`, workspaceSlug, reservationID).Scan(
		&item.ID, &item.WorkspaceID, &item.Amount, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.ConfirmedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Reservation{}, ErrNotFound
	}
	return item, err
}

func requireOneRow(result sql.Result, noTransition error) error {
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return noTransition
	}
	return nil
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}
