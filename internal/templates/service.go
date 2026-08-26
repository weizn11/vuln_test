package templates

import (
	"database/sql"

	"github.com/wayne/vuln_test/internal/config"
	"github.com/wayne/vuln_test/internal/store"
)

func Preview(db *sql.DB, cfg config.Config, workspaceSlug, templateID, documentID string, sample map[string]string) (string, []string, error) {
	tpl, err := store.GetTemplate(db, workspaceSlug, templateID)
	if err != nil {
		return "", nil, err
	}
	doc, err := store.GetDocument(db, workspaceSlug, documentID)
	if err != nil {
		return "", nil, err
	}
	return Render(cfg, tpl.Entrypoint, tpl.PartialRef, doc.BodySource, sample)
}
