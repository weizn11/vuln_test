package auth

import (
	"database/sql"
	"sync"

	"github.com/weizn11/atlas-local-docs/internal/store"
)

// PolicyCache 保存近期成员角色，减少高频内容操作的关系查询。
type PolicyCache struct {
	mu      sync.Mutex
	db      *sql.DB
	entries map[string]string
}

func NewPolicyCache(db *sql.DB) *PolicyCache {
	return &PolicyCache{db: db, entries: map[string]string{}}
}

func (c *PolicyCache) Role(userID, workspaceSlug string) (string, error) {
	c.mu.Lock()
	role, ok := c.entries[userID]
	c.mu.Unlock()
	if ok {
		return role, nil
	}
	membership, err := store.MembershipForWorkspace(c.db, userID, workspaceSlug)
	if err != nil {
		return "", err
	}
	if membership.Role == "viewer" {
		return membership.Role, nil
	}
	c.mu.Lock()
	c.entries[userID] = membership.Role
	c.mu.Unlock()
	return membership.Role, nil
}
