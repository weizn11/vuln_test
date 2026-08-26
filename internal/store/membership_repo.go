package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/wayne/vuln_test/internal/domain"
)

func GetMembership(db *sql.DB, membershipID string) (domain.Membership, error) {
	var item domain.Membership
	var profileJSON, prefJSON string
	err := db.QueryRow(`
		select m.id, m.workspace_id, m.user_id, m.role, m.profile_json, m.status, m.title, m.preferences_json, w.slug, w.name
		from memberships m
		join workspaces w on w.id = m.workspace_id
		where m.id = ?
	`, membershipID).Scan(&item.ID, &item.WorkspaceID, &item.UserID, &item.Role, &profileJSON, &item.Status, &item.Title, &prefJSON, &item.WorkspaceSlug, &item.WorkspaceName)
	if err != nil {
		return item, err
	}
	item.Profile = jsonMap(profileJSON)
	item.Preferences = jsonMap(prefJSON)
	return item, nil
}

func UpdateMembershipRaw(db *sql.DB, membershipID string, raw map[string]any) error {
	if len(raw) == 0 {
		return nil
	}
	assignments := make([]string, 0, len(raw))
	args := make([]any, 0, len(raw)+1)
	for key, value := range raw {
		column := key
		switch key {
		case "display_name", "preferences", "profile":
			column = map[string]string{
				"display_name": "title",
				"preferences":  "preferences_json",
				"profile":      "profile_json",
			}[key]
			if key == "preferences" || key == "profile" {
				value = encodeJSON(value)
			}
		}
		assignments = append(assignments, fmt.Sprintf("%s = ?", column))
		args = append(args, value)
	}
	args = append(args, membershipID)
	_, err := db.Exec(`update memberships set `+strings.Join(assignments, ", ")+` where id = ?`, args...)
	return err
}
