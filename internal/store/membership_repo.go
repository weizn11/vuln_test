package store

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

func GetMembership(db *sql.DB, membershipID string) (domain.Membership, error) {
	var item domain.Membership
	var profileJSON, prefJSON string
	err := db.QueryRow(`
		select m.id, m.workspace_id, m.user_id, m.role, m.role_version, m.profile_json, m.status, m.title, m.preferences_json, w.slug, w.name
		from memberships m
		join workspaces w on w.id = m.workspace_id
		where m.id = ?
	`, membershipID).Scan(&item.ID, &item.WorkspaceID, &item.UserID, &item.Role, &item.RoleVersion, &profileJSON, &item.Status, &item.Title, &prefJSON, &item.WorkspaceSlug, &item.WorkspaceName)
	if err != nil {
		return item, err
	}
	item.Profile = jsonMap(profileJSON)
	item.Preferences = jsonMap(prefJSON)
	return item, nil
}

func CreateMembership(db *sql.DB, item domain.Membership) error {
	return createMembership(db, item)
}

func CreateMembershipTx(tx *sql.Tx, item domain.Membership) error {
	return createMembership(tx, item)
}

func createMembership(db sqlExecutor, item domain.Membership) error {
	if item.Status == "" {
		item.Status = "active"
	}
	if item.RoleVersion == 0 {
		item.RoleVersion = 1
	}
	_, err := db.Exec(`insert into memberships (id, workspace_id, user_id, role, role_version, profile_json, status, title, preferences_json) values (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		item.ID, item.WorkspaceID, item.UserID, item.Role, item.RoleVersion, encodeJSON(item.Profile), item.Status, item.Title, encodeJSON(item.Preferences))
	return err
}

func ListMembershipsForWorkspace(db *sql.DB, workspaceID string) ([]domain.Membership, error) {
	rows, err := db.Query(`select id from memberships where workspace_id = ? order by id asc`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []domain.Membership
	for rows.Next() {
		var membershipID string
		if err := rows.Scan(&membershipID); err != nil {
			return nil, err
		}
		item, err := GetMembership(db, membershipID)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func MembershipForWorkspace(db *sql.DB, userID, workspaceSlug string) (domain.Membership, error) {
	var item domain.Membership
	var profileJSON, prefJSON string
	err := db.QueryRow(`
		select m.id, m.workspace_id, m.user_id, m.role, m.role_version, m.profile_json, m.status, m.title, m.preferences_json,
			w.slug, w.name, u.email, u.display_name
		from memberships m
		join workspaces w on w.id = m.workspace_id
		join users u on u.id = m.user_id
		where m.user_id = ? and w.slug = ? and m.status = 'active'
	`, userID, workspaceSlug).Scan(&item.ID, &item.WorkspaceID, &item.UserID, &item.Role, &item.RoleVersion, &profileJSON, &item.Status, &item.Title, &prefJSON, &item.WorkspaceSlug, &item.WorkspaceName, &item.UserEmail, &item.UserDisplayName)
	if err != nil {
		return item, err
	}
	item.Profile = jsonMap(profileJSON)
	item.Preferences = jsonMap(prefJSON)
	return item, nil
}

func UpdateMembershipFields(db *sql.DB, membershipID string, raw map[string]any) error {
	if len(raw) == 0 {
		return nil
	}
	assignments := make([]string, 0, len(raw)+1)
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
	if _, changed := raw["role"]; changed {
		assignments = append(assignments, "role_version = role_version + 1")
	}
	args = append(args, membershipID)
	_, err := db.Exec(`update memberships set `+strings.Join(assignments, ", ")+` where id = ?`, args...)
	return err
}
