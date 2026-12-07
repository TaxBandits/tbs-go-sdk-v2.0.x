package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newEngine(handlers ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.GET("/", append(handlers, func(c *gin.Context) { c.Status(http.StatusOK) })...)
	engine.OPTIONS("/", append(handlers, func(c *gin.Context) { c.Status(http.StatusOK) })...)
	return engine
}

func TestCORSAllowsOnlyListedOrigins(t *testing.T) {
	engine := newEngine(CORS([]string{"http://localhost:5173"}))

	tests := []struct {
		origin    string
		wantAllow string
	}{
		{"http://localhost:5173", "http://localhost:5173"},
		{"HTTP://LOCALHOST:5173", "HTTP://LOCALHOST:5173"},
		{"https://evil.example", ""},
		{"", ""},
	}
	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		if tc.origin != "" {
			req.Header.Set("Origin", tc.origin)
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantAllow {
			t.Errorf("origin %q: Access-Control-Allow-Origin = %q, want %q", tc.origin, got, tc.wantAllow)
		}
		if rec.Header().Get("Vary") != "Origin" {
			t.Errorf("origin %q: Vary = %q, want Origin", tc.origin, rec.Header().Get("Vary"))
		}
	}
}

func TestCORSWildcardAllowsAnyOrigin(t *testing.T) {
	engine := newEngine(CORS([]string{"*"}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Origin", "https://app.example")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example" {
		t.Errorf("Access-Control-Allow-Origin = %q, want the request origin", got)
	}
}

func TestCORSPreflightShortCircuits(t *testing.T) {
	engine := newEngine(CORS([]string{"http://localhost:5173"}))

	req := httptest.NewRequest(http.MethodOptions, "/", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("preflight status = %d, want 204", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Methods") == "" {
		t.Error("preflight is missing Access-Control-Allow-Methods")
	}
}

func TestLoopbackOnly(t *testing.T) {
	engine := newEngine(LoopbackOnly())

	tests := []struct {
		remoteAddr string
		forwarded  string
		want       int
	}{
		{"127.0.0.1:50000", "", http.StatusOK},
		{"[::1]:50000", "", http.StatusOK},
		{"203.0.113.7:50000", "", http.StatusForbidden},
		{"203.0.113.7:50000", "127.0.0.1", http.StatusForbidden},
		{"not-an-address", "", http.StatusForbidden},
	}
	for _, tc := range tests {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = tc.remoteAddr
		if tc.forwarded != "" {
			req.Header.Set("X-Forwarded-For", tc.forwarded)
		}
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != tc.want {
			t.Errorf("RemoteAddr %q (X-Forwarded-For %q): status = %d, want %d", tc.remoteAddr, tc.forwarded, rec.Code, tc.want)
		}
	}
}
