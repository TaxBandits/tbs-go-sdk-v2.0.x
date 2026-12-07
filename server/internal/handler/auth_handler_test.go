package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type recordingAuth struct {
	scope      string
	categories []string
	called     bool
}

func (a *recordingAuth) GetJWT(_ context.Context, scope string, categories []string, _ bool) (string, error) {
	a.called, a.scope, a.categories = true, scope, categories
	return "access-token", nil
}

func postToken(t *testing.T, auth *recordingAuth, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST("/auth/gettoken", NewAuthHandler(auth).GetJWTToken)

	req := httptest.NewRequest(http.MethodPost, "/auth/gettoken", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	return rec
}

// TestGetJWTTokenAcceptsTheClientsPayload — the React OAuth page posts {"Scope", "Forms"}.
func TestGetJWTTokenAcceptsTheClientsPayload(t *testing.T) {
	auth := &recordingAuth{}
	rec := postToken(t, auth, `{"Scope":"read","Forms":["AddressBook"]}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	if auth.scope != "Read" || len(auth.categories) != 1 || auth.categories[0] != "AddressBook" {
		t.Errorf("GetJWT(scope=%q, categories=%v), want Read/[AddressBook]", auth.scope, auth.categories)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store for a response carrying a token", got)
	}
	if !strings.Contains(rec.Body.String(), `"Response":"access-token"`) {
		t.Errorf("body = %s, want the token under Response", rec.Body)
	}
}

func TestGetJWTTokenAllowsFullAccessWithoutCategories(t *testing.T) {
	auth := &recordingAuth{}
	if rec := postToken(t, auth, `{"Scope":"FullAccess"}`); rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
}

func TestGetJWTTokenRejectsInvalidRequestsWithoutMintingAToken(t *testing.T) {
	for _, body := range []string{
		`{"Scope":"ReadOnly","Forms":["All"]}`,
		`{"Scope":"Read","Forms":[]}`,
		`{"Scope":"Transmit"}`,
		`{"Forms":["All"]}`,
		`not json`,
	} {
		auth := &recordingAuth{}
		rec := postToken(t, auth, body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("body %s: status = %d, want 400", body, rec.Code)
		}
		if auth.called {
			t.Errorf("body %s: a token was requested for an invalid request", body)
		}
	}
}
