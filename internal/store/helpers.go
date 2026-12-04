package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func newID(prefix string) string {
	return fmt.Sprintf("%s-%d", prefix, time.Now().UnixNano())
}

func jsonMap(raw string) map[string]any {
	if raw == "" {
		return map[string]any{}
	}
	out := map[string]any{}
	_ = json.Unmarshal([]byte(raw), &out)
	if out == nil {
		return map[string]any{}
	}
	return out
}

func encodeJSON(v any) string {
	if v == nil {
		return "{}"
	}
	if values, ok := v.(map[string]any); ok && values == nil {
		return "{}"
	}
	data, _ := json.Marshal(v)
	return string(data)
}

func countRows(db *sql.DB, query string, args ...any) (int, error) {
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		return 0, err
	}
	return n, nil
}
