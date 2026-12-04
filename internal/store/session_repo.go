package store

import (
	"database/sql"
	"errors"
	"time"

	"github.com/weizn11/atlas-local-docs/internal/domain"
)

type SessionContext struct {
	SessionID  string
	User       domain.User
	Membership domain.Membership
	Workspace  domain.Workspace
}

func LookupUserByEmail(db *sql.DB, email string) (domain.User, domain.Membership, domain.Workspace, error) {
	row := db.QueryRow(`
		select
			u.id, u.email, u.password_hash, u.display_name, u.status,
			m.id, m.workspace_id, m.role, m.role_version, m.profile_json, m.status, m.title, m.preferences_json,
			w.id, w.slug, w.name, w.status, w.created_at
		from users u
		join memberships m on m.user_id = u.id and m.status = 'active'
		join workspaces w on w.id = m.workspace_id
		where u.email = ?
		order by case m.role when 'owner' then 1 when 'editor' then 2 else 3 end
		limit 1
	`, email)

	var user domain.User
	var m domain.Membership
	var w domain.Workspace
	var profileJSON, prefJSON string
	if err := row.Scan(
		&user.ID, &user.Email, &user.PasswordHash, &user.DisplayName, &user.Status,
		&m.ID, &m.WorkspaceID, &m.Role, &m.RoleVersion, &profileJSON, &m.Status, &m.Title, &prefJSON,
		&w.ID, &w.Slug, &w.Name, &w.Status, &w.CreatedAt,
	); err != nil {
		return user, m, w, err
	}
	m.Profile = jsonMap(profileJSON)
	m.Preferences = jsonMap(prefJSON)
	m.WorkspaceSlug = w.Slug
	m.WorkspaceName = w.Name
	m.UserEmail = user.Email
	m.UserDisplayName = user.DisplayName
	return user, m, w, nil
}

func CreateSession(db *sql.DB, userID, workspaceID string) (string, error) {
	id := newID("sess")
	now := time.Now().UTC()
	expires := now.Add(24 * time.Hour)
	_, err := db.Exec(`insert into sessions (id, user_id, workspace_id, created_at, expires_at, status) values (?, ?, ?, ?, ?, 'active')`,
		id, userID, workspaceID, now.Format(time.RFC3339), expires.Format(time.RFC3339))
	return id, err
}

func LoadSession(db *sql.DB, sessionID string) (SessionContext, error) {
	row := db.QueryRow(`
		select
			s.id,
			u.id, u.email, u.password_hash, u.display_name, u.status,
			m.id, m.workspace_id, m.role, m.role_version, m.profile_json, m.status, m.title, m.preferences_json,
			w.id, w.slug, w.name, w.status, w.created_at
		from sessions s
		join users u on u.id = s.user_id
		join memberships m on m.user_id = u.id and m.workspace_id = s.workspace_id and m.status = 'active'
		join workspaces w on w.id = m.workspace_id
		where s.id = ? and s.status = 'active'
	`, sessionID)
	ctx := SessionContext{}
	var profileJSON, prefJSON string
	if err := row.Scan(
		&ctx.SessionID,
		&ctx.User.ID, &ctx.User.Email, &ctx.User.PasswordHash, &ctx.User.DisplayName, &ctx.User.Status,
		&ctx.Membership.ID, &ctx.Membership.WorkspaceID, &ctx.Membership.Role, &ctx.Membership.RoleVersion, &profileJSON, &ctx.Membership.Status, &ctx.Membership.Title, &prefJSON,
		&ctx.Workspace.ID, &ctx.Workspace.Slug, &ctx.Workspace.Name, &ctx.Workspace.Status, &ctx.Workspace.CreatedAt,
	); err != nil {
		return ctx, err
	}
	ctx.Membership.Profile = jsonMap(profileJSON)
	ctx.Membership.Preferences = jsonMap(prefJSON)
	ctx.Membership.WorkspaceSlug = ctx.Workspace.Slug
	ctx.Membership.WorkspaceName = ctx.Workspace.Name
	ctx.Membership.UserEmail = ctx.User.Email
	ctx.Membership.UserDisplayName = ctx.User.DisplayName
	return ctx, nil
}

func RevokeSession(db *sql.DB, sessionID string) error {
	res, err := db.Exec(`update sessions set status = 'revoked' where id = ?`, sessionID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("session not found")
	}
	return nil
}
