package jobs

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/weizn11/atlas-local-docs/internal/domain"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

var reportFields = map[string]string{
	"title": "d.title", "slug": "d.slug", "status": "d.status",
	"visibility": "d.visibility", "body": "d.body_source", "body_source": "d.body_source",
}

func (p *Processor) processReportExport(ctx context.Context, job domain.ProcessingJob) (jobOutput, error) {
	var payload ReportExportPayload
	if err := decodePayload(job.Payload, &payload); err != nil {
		return jobOutput{}, err
	}
	if err := requireValue("report_id", payload.ReportID); err != nil {
		return jobOutput{}, err
	}
	report, err := store.GetSavedReportForWorkspace(p.db, job.WorkspaceID, payload.ReportID)
	if err != nil {
		return jobOutput{}, fmt.Errorf("load saved report: %w", err)
	}
	format := payload.Format
	if format == "" {
		format = report.Format
	}
	if format == "" {
		format = "csv"
	}
	if !strings.EqualFold(format, "csv") {
		return jobOutput{}, errors.New("report format must be csv")
	}
	content, err := p.renderReportCSV(ctx, job.WorkspaceID, report)
	if err != nil {
		return jobOutput{}, err
	}
	outputName := payload.OutputName
	if outputName == "" {
		outputName = report.OutputName
	}
	if outputName == "" {
		outputName = report.ID + ".csv"
	}
	return jobOutput{
		resourceID:   report.ID,
		summary:      "report generated",
		exportResult: true,
		result:       map[string]any{"profile_name": payload.ProfileName},
		artifact: &artifactOutput{
			storageKey: filepath.Join("exports", job.ID+artifactExtension(outputName, "csv")),
			name:       outputName, kind: "report", contentType: "text/csv; charset=utf-8", content: content,
		},
	}, nil
}

func (p *Processor) renderReportCSV(ctx context.Context, workspaceID string, report domain.SavedReport) ([]byte, error) {
	query := buildReportQuery(workspaceID, report)
	rows, err := p.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("run report query: %w", err)
	}
	defer rows.Close()
	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)
	if err := writer.Write([]string{"id", "workspace_id", "workspace_slug", "slug", "title", "body_source", "visibility", "status", "updated_at"}); err != nil {
		return nil, err
	}
	for rows.Next() {
		var values [9]string
		if err := rows.Scan(&values[0], &values[1], &values[2], &values[3], &values[4], &values[5], &values[6], &values[7], &values[8]); err != nil {
			return nil, fmt.Errorf("read report row: %w", err)
		}
		if err := writer.Write(values[:]); err != nil {
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func buildReportQuery(workspaceID string, report domain.SavedReport) string {
	var query strings.Builder
	query.WriteString(`select d.id, d.workspace_id, w.slug, d.slug, d.title, d.body_source, d.visibility, d.status, d.updated_at from documents d join workspaces w on w.id = d.workspace_id where `)
	fmt.Fprintf(&query, "d.workspace_id = '%s'", workspaceID)
	for _, filter := range savedReportFilters(report) {
		column := reportFields[filter.Field]
		if column == "" {
			continue
		}
		value := reportValueString(filter.Value)
		query.WriteString(" and ")
		switch filter.Operator {
		case "contains":
			fmt.Fprintf(&query, "%s like '%%%s%%'", column, value)
		case "starts_with":
			fmt.Fprintf(&query, "%s like '%s%%'", column, value)
		case "ends_with":
			fmt.Fprintf(&query, "%s like '%%%s'", column, value)
		case "ne":
			fmt.Fprintf(&query, "%s != '%s'", column, value)
		default:
			fmt.Fprintf(&query, "%s = '%s'", column, value)
		}
	}
	query.WriteString(" order by d.title asc, d.id asc")
	return query.String()
}

func savedReportFilters(report domain.SavedReport) []domain.ReportFilter {
	if len(report.Filters) > 0 {
		return report.Filters
	}
	if raw, ok := report.Filter["filters"].([]any); ok {
		filters := make([]domain.ReportFilter, 0, len(raw))
		for _, value := range raw {
			if item, ok := value.(map[string]any); ok {
				filters = append(filters, domain.ReportFilter{
					Field: reportValueString(item["field"]), Operator: reportValueString(item["operator"]), Value: item["value"],
				})
			}
		}
		return filters
	}
	if reportValueString(report.Filter["field"]) != "" {
		return []domain.ReportFilter{{Field: reportValueString(report.Filter["field"]), Operator: reportValueString(report.Filter["operator"]), Value: report.Filter["value"]}}
	}
	return nil
}

func reportValueString(value any) string {
	switch typed := value.(type) {
	case string:
		return typed
	case nil:
		return ""
	default:
		return fmt.Sprint(typed)
	}
}
