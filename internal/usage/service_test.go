package usage_test

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/weizn11/atlas-local-docs/internal/signing"
	"github.com/weizn11/atlas-local-docs/internal/store"
	"github.com/weizn11/atlas-local-docs/internal/usage"
)

const fixtureSecret = "usage-test-secret"

func TestIssueAndSingleIngest(t *testing.T) {
	fixture := newUsageFixture(t)
	report, err := fixture.service.Issue("atlas", "report-monthly", 12, "meter-2026-01")
	if err != nil {
		t.Fatal(err)
	}
	if report.WorkspaceID != "ws-atlas" || report.ReportID != "report-monthly" || report.Quantity != 12 || report.Reference != "meter-2026-01" {
		t.Fatalf("unexpected issued report: %+v", report)
	}
	message := usage.CanonicalMessage("ws-atlas", "report-monthly", 12, "meter-2026-01")
	if !signing.VerifyDomain(fixtureSecret, usage.Domain, message, report.Signature) {
		t.Fatal("issued signature does not verify")
	}
	assertRecordCount(t, fixture, "ws-atlas", 0)

	record, err := fixture.service.Ingest("atlas", report.ReportID, report.Quantity, report.Reference, report.Signature)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := uuid.Parse(record.ID); err != nil {
		t.Fatalf("record ID is not a UUID: %q", record.ID)
	}
	if record.WorkspaceID != report.WorkspaceID || record.ReportID != report.ReportID || record.Quantity != report.Quantity || record.Reference != report.Reference {
		t.Fatalf("unexpected usage record: %+v", record)
	}
	createdAt, err := time.Parse(time.RFC3339Nano, record.CreatedAt)
	if err != nil {
		t.Fatalf("created_at is not RFC3339: %v", err)
	}
	if record.CreatedAt != createdAt.UTC().Format(time.RFC3339Nano) {
		t.Fatalf("created_at is not canonical UTC: %q", record.CreatedAt)
	}
	assertRecordCount(t, fixture, "ws-atlas", 1)

	summary, err := fixture.service.Summary("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Count != 1 || summary.TotalQuantity != 12 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
	if summary.LatestRecord == nil || *summary.LatestRecord != record {
		t.Fatalf("latest record = %+v, want %+v", summary.LatestRecord, record)
	}
}

func TestIngestDeduplicatedRejectsExistingReport(t *testing.T) {
	fixture := newUsageFixture(t)
	report, err := fixture.service.Issue("atlas", "report-deduplicated", 8, "monthly-meter")
	if err != nil {
		t.Fatal(err)
	}
	first, err := fixture.service.IngestDeduplicated("atlas", report.ReportID, report.Quantity, report.Reference, report.Signature)
	if err != nil {
		t.Fatal(err)
	}
	second, err := fixture.service.IngestDeduplicated("atlas", report.ReportID, report.Quantity, report.Reference, report.Signature)
	if !errors.Is(err, usage.ErrConflict) {
		t.Fatalf("second deduplicated ingest error = %v, want ErrConflict", err)
	}
	if second != (usage.Record{}) {
		t.Fatalf("rejected ingest returned a record: %+v", second)
	}
	assertRecordCount(t, fixture, "ws-atlas", 1)
	summary, err := fixture.service.Summary("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if summary.Count != 1 || summary.TotalQuantity != 8 || summary.LatestRecord == nil || summary.LatestRecord.ID != first.ID {
		t.Fatalf("unexpected deduplicated summary: %+v", summary)
	}
}

func TestChangedSignatureIsRejected(t *testing.T) {
	for _, test := range []struct {
		name   string
		ingest func(*usage.Service, usage.Report) (usage.Record, error)
	}{
		{
			name: "append",
			ingest: func(service *usage.Service, report usage.Report) (usage.Record, error) {
				return service.Ingest("atlas", report.ReportID, report.Quantity, report.Reference, report.Signature)
			},
		},
		{
			name: "deduplicated",
			ingest: func(service *usage.Service, report usage.Report) (usage.Record, error) {
				return service.IngestDeduplicated("atlas", report.ReportID, report.Quantity, report.Reference, report.Signature)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newUsageFixture(t)
			report, err := fixture.service.Issue("atlas", "report-signature", 3, "signed-meter")
			if err != nil {
				t.Fatal(err)
			}
			report.Signature = changeFirstHexDigit(report.Signature)
			if _, err := test.ingest(fixture.service, report); !errors.Is(err, usage.ErrInvalidSignature) {
				t.Fatalf("changed signature error = %v, want ErrInvalidSignature", err)
			}
			assertRecordCount(t, fixture, "ws-atlas", 0)
		})
	}
}

func TestSummaryIsolatedByWorkspace(t *testing.T) {
	fixture := newUsageFixture(t)
	atlasReport, err := fixture.service.Issue("atlas", "shared-report-id", 4, "atlas-meter")
	if err != nil {
		t.Fatal(err)
	}
	cedarReport, err := fixture.service.Issue("cedar", "shared-report-id", 9, "cedar-meter")
	if err != nil {
		t.Fatal(err)
	}
	atlasRecord, err := fixture.service.Ingest("atlas", atlasReport.ReportID, atlasReport.Quantity, atlasReport.Reference, atlasReport.Signature)
	if err != nil {
		t.Fatal(err)
	}
	cedarRecord, err := fixture.service.Ingest("cedar", cedarReport.ReportID, cedarReport.Quantity, cedarReport.Reference, cedarReport.Signature)
	if err != nil {
		t.Fatal(err)
	}

	atlas, err := fixture.service.Summary("atlas")
	if err != nil {
		t.Fatal(err)
	}
	if atlas.Count != 1 || atlas.TotalQuantity != 4 || atlas.LatestRecord == nil || *atlas.LatestRecord != atlasRecord {
		t.Fatalf("unexpected atlas summary: %+v", atlas)
	}
	cedar, err := fixture.service.Summary("cedar")
	if err != nil {
		t.Fatal(err)
	}
	if cedar.Count != 1 || cedar.TotalQuantity != 9 || cedar.LatestRecord == nil || *cedar.LatestRecord != cedarRecord {
		t.Fatalf("unexpected cedar summary: %+v", cedar)
	}
}

func TestIssueValidatesReportFields(t *testing.T) {
	fixture := newUsageFixture(t)
	for _, test := range []struct {
		name      string
		reportID  string
		quantity  uint64
		reference string
	}{
		{name: "missing report id", reportID: "", quantity: 1, reference: "meter"},
		{name: "long report id", reportID: strings.Repeat("r", 257), quantity: 1, reference: "meter"},
		{name: "zero quantity", reportID: "report", quantity: 0, reference: "meter"},
		{name: "large quantity", reportID: "report", quantity: usage.MaxQuantity + 1, reference: "meter"},
		{name: "missing reference", reportID: "report", quantity: 1, reference: ""},
		{name: "long reference", reportID: "report", quantity: 1, reference: strings.Repeat("m", 257)},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := fixture.service.Issue("atlas", test.reportID, test.quantity, test.reference); !errors.Is(err, usage.ErrInvalidInput) {
				t.Fatalf("error = %v, want ErrInvalidInput", err)
			}
		})
	}
	assertRecordCount(t, fixture, "ws-atlas", 0)
}

func TestCanonicalMessageUsesLengthPrefixesAndBigEndianQuantity(t *testing.T) {
	var quantity [8]byte
	binary.BigEndian.PutUint64(quantity[:], 0x0102030405060708)
	expected := appendExpectedField(nil, []byte("workspace"))
	expected = appendExpectedField(expected, []byte("report"))
	expected = appendExpectedField(expected, quantity[:])
	expected = appendExpectedField(expected, []byte("reference"))
	actual := usage.CanonicalMessage("workspace", "report", 0x0102030405060708, "reference")
	if !bytes.Equal(actual, expected) {
		t.Fatalf("canonical message = %x, want %x", actual, expected)
	}
}

type usageFixture struct {
	db      *sql.DB
	service *usage.Service
}

func newUsageFixture(t *testing.T) usageFixture {
	t.Helper()
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := store.Migrate(db); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`
		insert into workspaces (id, slug, name, status, created_at) values
			('ws-atlas', 'atlas', 'Atlas', 'active', '2026-01-01T00:00:00Z'),
			('ws-cedar', 'cedar', 'Cedar', 'active', '2026-01-01T00:00:00Z')
	`); err != nil {
		t.Fatal(err)
	}
	return usageFixture{db: db, service: usage.NewService(db, fixtureSecret)}
}

func assertRecordCount(t *testing.T, fixture usageFixture, workspaceID string, expected int) {
	t.Helper()
	var count int
	if err := fixture.db.QueryRow(`select count(*) from usage_records where workspace_id = ?`, workspaceID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != expected {
		t.Fatalf("record count = %d, want %d", count, expected)
	}
}

func appendExpectedField(dst, field []byte) []byte {
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(field)))
	dst = append(dst, length[:]...)
	return append(dst, field...)
}

func changeFirstHexDigit(signature string) string {
	if signature == "" {
		return "0"
	}
	replacement := byte('0')
	if signature[0] == replacement {
		replacement = '1'
	}
	return string(replacement) + signature[1:]
}
