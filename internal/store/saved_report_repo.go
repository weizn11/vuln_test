package store

import (
	"database/sql"
	"encoding/json"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

const savedReportColumns = `id, workspace_id, name, created_by, filter_json, format, output_name, schedule, status, version, created_at, updated_at`

func CreateSavedReport(db *sql.DB, item domain.SavedReport) error {
	return createSavedReport(db, item)
}

func CreateSavedReportTx(tx *sql.Tx, item domain.SavedReport) error {
	return createSavedReport(tx, item)
}

func createSavedReport(db sqlExecutor, item domain.SavedReport) error {
	if item.Format == "" {
		item.Format = "csv"
	}
	if item.Status == "" {
		item.Status = "active"
	}
	if item.Version == 0 {
		item.Version = 1
	}
	if item.CreatedAt == "" {
		item.CreatedAt = nowRFC3339()
	}
	if item.UpdatedAt == "" {
		item.UpdatedAt = item.CreatedAt
	}
	_, err := db.Exec(`insert into saved_reports (`+savedReportColumns+`) values (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.Name, item.CreatedBy, encodeReportFilters(item), item.Format, item.OutputName, item.Schedule, item.Status, item.Version, item.CreatedAt, item.UpdatedAt)
	return err
}

func GetSavedReport(db *sql.DB, reportID string) (domain.SavedReport, error) {
	return scanSavedReport(db.QueryRow(`select `+savedReportColumns+` from saved_reports where id = ?`, reportID))
}

func GetSavedReportForWorkspace(db *sql.DB, workspaceID, reportID string) (domain.SavedReport, error) {
	return scanSavedReport(db.QueryRow(`select `+savedReportColumns+` from saved_reports where workspace_id = ? and id = ?`, workspaceID, reportID))
}

func ListSavedReports(db *sql.DB, workspaceID string) ([]domain.SavedReport, error) {
	rows, err := db.Query(`select `+savedReportColumns+` from saved_reports where workspace_id = ? order by name asc, id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.SavedReport
	for rows.Next() {
		item, err := scanSavedReport(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func UpdateSavedReport(db *sql.DB, item domain.SavedReport) error {
	if item.UpdatedAt == "" {
		item.UpdatedAt = nowRFC3339()
	}
	_, err := db.Exec(`update saved_reports set name = ?, filter_json = ?, format = ?, output_name = ?, schedule = ?, status = ?, version = version + 1, updated_at = ? where workspace_id = ? and id = ?`,
		item.Name, encodeReportFilters(item), item.Format, item.OutputName, item.Schedule, item.Status, item.UpdatedAt, item.WorkspaceID, item.ID)
	return err
}

func encodeReportFilters(item domain.SavedReport) string {
	raw := map[string]any{}
	for key, value := range item.Filter {
		raw[key] = value
	}
	if item.Filters != nil {
		raw["filters"] = item.Filters
	}
	return encodeJSON(raw)
}

func scanSavedReport(row rowScanner) (domain.SavedReport, error) {
	var item domain.SavedReport
	var filterJSON string
	if err := row.Scan(&item.ID, &item.WorkspaceID, &item.Name, &item.CreatedBy, &filterJSON, &item.Format, &item.OutputName, &item.Schedule, &item.Status, &item.Version, &item.CreatedAt, &item.UpdatedAt); err != nil {
		return item, err
	}
	item.Filter = jsonMap(filterJSON)
	if raw, ok := item.Filter["filters"]; ok {
		data, err := json.Marshal(raw)
		if err != nil {
			return item, err
		}
		if err := json.Unmarshal(data, &item.Filters); err != nil {
			return item, err
		}
	} else if _, ok := item.Filter["field"]; ok {
		var filter domain.ReportFilter
		if err := json.Unmarshal([]byte(filterJSON), &filter); err != nil {
			return item, err
		}
		item.Filters = []domain.ReportFilter{filter}
	}
	return item, nil
}
