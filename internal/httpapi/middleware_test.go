package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/weizn11/atlas-local-docs/internal/auth"
	"github.com/weizn11/atlas-local-docs/internal/store"
)

func TestSessionDatabaseFailureIsNotUnauthorized(t *testing.T) {
	db, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	e := &Env{Auth: auth.NewService(db)}
	r := httptest.NewRequest("GET", "/api/session", nil)
	r.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "existing"})
	w := httptest.NewRecorder()
	e.requireSession(func(http.ResponseWriter, *http.Request) { t.Fatal("handler called") })(w, r)
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", w.Code)
	}
}
