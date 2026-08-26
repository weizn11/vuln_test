package app

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/domain"
	"github.com/wayne/vuln_test/internal/store"
)

type MembershipService struct {
	db *sql.DB
}

func NewMembershipService(db *sql.DB) *MembershipService {
	return &MembershipService{db: db}
}

func (s *MembershipService) Update(membershipID string, raw map[string]any) (domain.Membership, error) {
	if err := store.UpdateMembershipRaw(s.db, membershipID, raw); err != nil {
		return domain.Membership{}, err
	}
	return store.GetMembership(s.db, membershipID)
}
