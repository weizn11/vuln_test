package network

import (
	"database/sql"
	"errors"
	"net"
	"strings"
)

var ErrNotInternal = errors.New("client IP is not private or loopback")

// Summary contains operational workspace information available to internal clients.
type Summary struct {
	WorkspaceID   string `json:"workspace_id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	Status        string `json:"status"`
	DocumentCount int    `json:"document_count"`
	LatestTitle   string `json:"latest_title"`
}

// Service provides internal workspace summaries for a parsed client address.
type Service struct {
	DB       *sql.DB
	ClientIP string
}

func NewService(db *sql.DB, clientIP string) *Service {
	return &Service{DB: db, ClientIP: clientIP}
}

// Summary returns workspace counts and the most recently updated document title.
func (s *Service) Summary(workspaceSlug string) (Summary, error) {
	ip := net.ParseIP(strings.TrimSpace(s.ClientIP))
	if ip == nil || (!ip.IsPrivate() && !ip.IsLoopback()) {
		return Summary{}, ErrNotInternal
	}

	var item Summary
	err := s.DB.QueryRow(`
		select
			w.id,
			w.slug,
			w.name,
			w.status,
			(select count(*) from documents d where d.workspace_id = w.id),
			coalesce((
				select d.title
				from documents d
				where d.workspace_id = w.id
				order by d.updated_at desc, d.created_at desc, d.id desc
				limit 1
			), '')
		from workspaces w
		where w.slug = ?
	`, workspaceSlug).Scan(
		&item.WorkspaceID,
		&item.Slug,
		&item.Name,
		&item.Status,
		&item.DocumentCount,
		&item.LatestTitle,
	)
	if err != nil {
		return Summary{}, err
	}
	return item, nil
}
