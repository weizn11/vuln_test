// Package usage issues signed usage reports and records accepted reports.
package usage

import (
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/signing"
)

const (
	// Domain separates usage report signatures from other signed messages.
	Domain = "usage.report/v1"
	// MaxQuantity is the largest accepted quantity in one report.
	MaxQuantity uint64 = 1000000

	maxReportIDLength  = 256
	maxReferenceLength = 256
)

var (
	// ErrInvalidInput identifies a report field outside the accepted bounds.
	ErrInvalidInput = errors.New("invalid usage report input")
	// ErrInvalidSignature identifies a signature that does not match its report.
	ErrInvalidSignature = errors.New("invalid usage report signature")
	// ErrConflict identifies a report already recorded by the deduplicating operation.
	ErrConflict = errors.New("usage report already recorded")
	// ErrNotFound indicates that the workspace slug does not identify a workspace.
	ErrNotFound = errors.New("workspace not found")

	errStorageUnavailable = errors.New("usage storage is not configured")
)

// Report is the signed business payload returned by Issue.
type Report struct {
	WorkspaceID string `json:"workspace_id"`
	ReportID    string `json:"report_id"`
	Quantity    uint64 `json:"quantity"`
	Reference   string `json:"reference"`
	Signature   string `json:"signature"`
}

// Record is a usage report persisted for a workspace.
type Record struct {
	ID          string `json:"id"`
	WorkspaceID string `json:"workspace_id"`
	ReportID    string `json:"report_id"`
	Quantity    uint64 `json:"quantity"`
	Reference   string `json:"reference"`
	CreatedAt   string `json:"created_at"`
}

// Summary contains workspace totals and the most recently recorded report.
type Summary struct {
	Count         int64   `json:"count"`
	TotalQuantity uint64  `json:"total_quantity"`
	LatestRecord  *Record `json:"latest_record,omitempty"`
}

// Service signs and persists workspace usage reports.
type Service struct {
	DB     *sql.DB
	Secret string
}

// NewService creates a usage report service using the integration bootstrap secret.
func NewService(db *sql.DB, secret string) *Service {
	return &Service{DB: db, Secret: secret}
}

// CanonicalMessage encodes every report field with an eight-byte length prefix.
// Quantity is represented by its fixed-width uint64 big-endian form.
func CanonicalMessage(workspaceID, reportID string, quantity uint64, reference string) []byte {
	var encodedQuantity [8]byte
	binary.BigEndian.PutUint64(encodedQuantity[:], quantity)
	message := appendField(nil, []byte(workspaceID))
	message = appendField(message, []byte(reportID))
	message = appendField(message, encodedQuantity[:])
	return appendField(message, []byte(reference))
}

// Message is an alias for the canonical usage report encoding.
func Message(workspaceID, reportID string, quantity uint64, reference string) []byte {
	return CanonicalMessage(workspaceID, reportID, quantity, reference)
}

// Issue validates and signs a report without writing a usage record.
func (s *Service) Issue(workspaceSlug, reportID string, quantity uint64, reference string) (Report, error) {
	if err := validateReport(reportID, quantity, reference); err != nil {
		return Report{}, err
	}
	if s == nil || s.DB == nil {
		return Report{}, errStorageUnavailable
	}
	workspaceID, err := workspaceID(s.DB, workspaceSlug)
	if err != nil {
		return Report{}, err
	}
	message := CanonicalMessage(workspaceID, reportID, quantity, reference)
	return Report{
		WorkspaceID: workspaceID,
		ReportID:    reportID,
		Quantity:    quantity,
		Reference:   reference,
		Signature:   signing.SignDomain(s.Secret, Domain, message),
	}, nil
}

// Ingest verifies a report and appends one usage record.
func (s *Service) Ingest(workspaceSlug, reportID string, quantity uint64, reference, signature string) (Record, error) {
	workspaceID, err := s.verify(workspaceSlug, reportID, quantity, reference, signature)
	if err != nil {
		return Record{}, err
	}
	record := newRecord(workspaceID, reportID, quantity, reference)
	if err := insertRecord(s.DB, record); err != nil {
		return Record{}, fmt.Errorf("record usage report: %w", err)
	}
	return record, nil
}

// IngestDeduplicated verifies a report and records it only when the workspace
// does not already contain the same report ID. The check and insert share a transaction.
func (s *Service) IngestDeduplicated(workspaceSlug, reportID string, quantity uint64, reference, signature string) (Record, error) {
	workspaceID, err := s.verify(workspaceSlug, reportID, quantity, reference, signature)
	if err != nil {
		return Record{}, err
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return Record{}, fmt.Errorf("begin usage report transaction: %w", err)
	}
	defer tx.Rollback()

	var exists int
	if err := tx.QueryRow(`
		select exists(
			select 1 from usage_records where workspace_id = ? and report_id = ?
		)
	`, workspaceID, reportID).Scan(&exists); err != nil {
		return Record{}, fmt.Errorf("check usage report: %w", err)
	}
	if exists != 0 {
		return Record{}, ErrConflict
	}

	record := newRecord(workspaceID, reportID, quantity, reference)
	if err := insertRecord(tx, record); err != nil {
		return Record{}, fmt.Errorf("record usage report: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return Record{}, fmt.Errorf("commit usage report: %w", err)
	}
	return record, nil
}

// Summary returns counts, totals, and the latest record for one workspace.
func (s *Service) Summary(workspaceSlug string) (Summary, error) {
	if s == nil || s.DB == nil {
		return Summary{}, errStorageUnavailable
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return Summary{}, fmt.Errorf("begin usage summary transaction: %w", err)
	}
	defer tx.Rollback()

	workspaceID, err := workspaceID(tx, workspaceSlug)
	if err != nil {
		return Summary{}, err
	}
	var summary Summary
	if err := tx.QueryRow(`
		select count(*), coalesce(sum(quantity), 0)
		from usage_records where workspace_id = ?
	`, workspaceID).Scan(&summary.Count, &summary.TotalQuantity); err != nil {
		return Summary{}, fmt.Errorf("summarize usage records: %w", err)
	}
	if summary.Count > 0 {
		var record Record
		if err := tx.QueryRow(`
			select id, workspace_id, report_id, quantity, reference, created_at
			from usage_records
			where workspace_id = ?
			order by created_at desc, id desc
			limit 1
		`, workspaceID).Scan(
			&record.ID, &record.WorkspaceID, &record.ReportID,
			&record.Quantity, &record.Reference, &record.CreatedAt,
		); err != nil {
			return Summary{}, fmt.Errorf("load latest usage record: %w", err)
		}
		summary.LatestRecord = &record
	}
	if err := tx.Commit(); err != nil {
		return Summary{}, fmt.Errorf("commit usage summary: %w", err)
	}
	return summary, nil
}

func (s *Service) verify(workspaceSlug, reportID string, quantity uint64, reference, signature string) (string, error) {
	if err := validateReport(reportID, quantity, reference); err != nil {
		return "", err
	}
	if s == nil || s.DB == nil {
		return "", errStorageUnavailable
	}
	workspaceID, err := workspaceID(s.DB, workspaceSlug)
	if err != nil {
		return "", err
	}
	message := CanonicalMessage(workspaceID, reportID, quantity, reference)
	if !signing.VerifyDomain(s.Secret, Domain, message, signature) {
		return "", ErrInvalidSignature
	}
	return workspaceID, nil
}

func validateReport(reportID string, quantity uint64, reference string) error {
	if reportID == "" || len(reportID) > maxReportIDLength {
		return fmt.Errorf("%w: report id must contain 1 to 256 bytes", ErrInvalidInput)
	}
	if quantity < 1 || quantity > MaxQuantity {
		return fmt.Errorf("%w: quantity must be between 1 and 1000000", ErrInvalidInput)
	}
	if reference == "" || len(reference) > maxReferenceLength {
		return fmt.Errorf("%w: reference must contain 1 to 256 bytes", ErrInvalidInput)
	}
	return nil
}

func newRecord(workspaceID, reportID string, quantity uint64, reference string) Record {
	return Record{
		ID:          uuid.NewString(),
		WorkspaceID: workspaceID,
		ReportID:    reportID,
		Quantity:    quantity,
		Reference:   reference,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339Nano),
	}
}

type queryRower interface {
	QueryRow(query string, args ...any) *sql.Row
}

func workspaceID(q queryRower, workspaceSlug string) (string, error) {
	var id string
	if err := q.QueryRow(`select id from workspaces where slug = ?`, workspaceSlug).Scan(&id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", fmt.Errorf("load usage workspace: %w", err)
	}
	return id, nil
}

type executor interface {
	Exec(query string, args ...any) (sql.Result, error)
}

func insertRecord(e executor, record Record) error {
	_, err := e.Exec(`
		insert into usage_records (id, workspace_id, report_id, quantity, reference, created_at)
		values (?, ?, ?, ?, ?, ?)
	`, record.ID, record.WorkspaceID, record.ReportID, record.Quantity, record.Reference, record.CreatedAt)
	return err
}

func appendField(dst, field []byte) []byte {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(field)))
	dst = append(dst, length[:]...)
	return append(dst, field...)
}
