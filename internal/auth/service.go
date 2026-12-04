package auth

import (
	"database/sql"

	"github.com/weizn11/atlas-local-docs/internal/store"
)

type Service struct {
	DB *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{DB: db}
}

func (s *Service) Login(email, password string) (store.SessionContext, error) {
	user, membership, workspace, err := store.LookupUserByEmail(s.DB, email)
	if err != nil {
		return store.SessionContext{}, err
	}
	if !CheckPassword(user.PasswordHash, password) {
		return store.SessionContext{}, sql.ErrNoRows
	}
	sessionID, err := store.CreateSession(s.DB, user.ID, workspace.ID)
	if err != nil {
		return store.SessionContext{}, err
	}
	return store.SessionContext{
		SessionID:  sessionID,
		User:       user,
		Membership: membership,
		Workspace:  workspace,
	}, nil
}

func (s *Service) Session(sessionID string) (store.SessionContext, error) {
	return store.LoadSession(s.DB, sessionID)
}

func (s *Service) Logout(sessionID string) error {
	return store.RevokeSession(s.DB, sessionID)
}
