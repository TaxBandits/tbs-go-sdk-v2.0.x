package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	model "github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	jwt "github.com/golang-jwt/jwt/v5"
)

const testClientSecret = "test-client-secret"

func testOAuthConfig(serverURL string) config.OAuthConfig {
	return config.OAuthConfig{
		URL:          serverURL,
		TokenPath:    "/token",
		ClientID:     "test-client-id",
		ClientSecret: testClientSecret,
		UserToken:    "test-user-token",
		DefaultScope: "FullAccess",
		DefaultForms: []string{"All"},
	}
}

// parseJWS reads the JWS the SDK sent in the Authentication header and returns its claims.
func parseJWS(t *testing.T, r *http.Request) jwt.MapClaims {
	t.Helper()
	raw := r.Header.Get("Authentication")
	if raw == "" || strings.HasPrefix(raw, "Bearer ") {
		t.Errorf("Authentication = %q, want the bare JWS", raw)
		return nil
	}
	parsed, err := jwt.ParseWithClaims(raw, jwt.MapClaims{}, func(*jwt.Token) (any, error) {
		return []byte(testClientSecret), nil
	})
	if err != nil {
		t.Errorf("failed to parse signed request JWS: %v", err)
		return nil
	}
	return parsed.Claims.(jwt.MapClaims)
}

func categoriesClaim(claims jwt.MapClaims) []string {
	raw, _ := claims["categories"].([]any)
	out := make([]string, 0, len(raw))
	for _, c := range raw {
		out = append(out, fmt.Sprint(c))
	}
	return out
}

func TestGetJWT_MissingCredentialsReturnsErrorWithoutCallingUpstream(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	cfg := config.OAuthConfig{URL: server.URL, TokenPath: "/token"}
	svc := NewAuthService(server.Client(), cfg)

	_, err := svc.GetJWT(context.Background(), "", nil, false)
	if !errors.Is(err, model.ErrCredentialsNotConfigured) {
		t.Fatalf("err = %v, want ErrCredentialsNotConfigured", err)
	}
	if requests != 0 {
		t.Fatalf("expected no upstream requests, got %d", requests)
	}
}

func TestGetJWT_FetchesAndCachesToken(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": fmt.Sprintf("token-%d", requests)})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	first, err := svc.GetJWT(context.Background(), "", nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if first != "token-1" {
		t.Fatalf("expected token-1, got %q", first)
	}
	if requests != 1 {
		t.Fatalf("expected 1 upstream request, got %d", requests)
	}

	second, err := svc.GetJWT(context.Background(), "", nil, false)
	if err != nil {
		t.Fatalf("unexpected error on cached call: %v", err)
	}
	if second != first {
		t.Fatalf("expected cached token %q, got %q", first, second)
	}
	if requests != 1 {
		t.Fatalf("expected cache hit to avoid a new upstream request, got %d requests", requests)
	}
}

func TestGetJWT_DifferentScopeUsesSeparateCacheKey(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": fmt.Sprintf("token-%d", requests)})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	if _, err := svc.GetJWT(context.Background(), "FullAccess", []string{"All"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetJWT(context.Background(), "Read", []string{"AddressBook"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if requests != 2 {
		t.Fatalf("expected a distinct scope/forms pair to bypass the cache and issue a new request, got %d requests", requests)
	}

	// Category order does not make a different token.
	if _, err := svc.GetJWT(context.Background(), "Read_Write", []string{"AddressBook", "W21099"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetJWT(context.Background(), "read_write", []string{"W21099", "AddressBook"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if requests != 3 {
		t.Fatalf("expected reordered categories and scope case to hit the cache, got %d requests", requests)
	}
}

func TestGetJWT_ForcedRefreshFetchesNewToken(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": fmt.Sprintf("token-%d", requests)})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	first, err := svc.GetJWT(context.Background(), "", nil, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	second, err := svc.GetJWT(context.Background(), "", nil, true)
	if err != nil {
		t.Fatalf("unexpected error after cache expiry: %v", err)
	}
	if second == first {
		t.Fatal("expected a forced refresh to trigger a fresh token fetch")
	}
	if requests != 2 {
		t.Fatalf("expected 2 upstream requests after forced refresh, got %d", requests)
	}
}

// TestGetJWT_ForcedRefreshKeepsScopeAndCategories — the 401 retry must re-request the same scope
// and categories. It used to escalate to FullAccess/All, granting more than the caller asked for.
func TestGetJWT_ForcedRefreshKeepsScopeAndCategories(t *testing.T) {
	var gotClaims []jwt.MapClaims
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotClaims = append(gotClaims, parseJWS(t, r))
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	for _, force := range []bool{false, true} {
		if _, err := svc.GetJWT(context.Background(), "Read", []string{"AddressBook"}, force); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if len(gotClaims) != 2 {
		t.Fatalf("token requests = %d, want 2", len(gotClaims))
	}
	refresh := gotClaims[1]
	if refresh["scope"] != "Read" {
		t.Errorf("refresh scope = %v, want Read", refresh["scope"])
	}
	if got := categoriesClaim(refresh); len(got) != 1 || got[0] != "AddressBook" {
		t.Errorf("refresh categories = %v, want [AddressBook]", got)
	}
}

// TestGetJWT_EmptyScopeUsesConfiguredDefaultNotLastUsed — a token requested for one scope must
// not change the scope every later default request gets.
func TestGetJWT_EmptyScopeUsesConfiguredDefaultNotLastUsed(t *testing.T) {
	var scopes []any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		scopes = append(scopes, parseJWS(t, r)["scope"])
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	if _, err := svc.GetJWT(context.Background(), "Read", []string{"AddressBook"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetJWT(context.Background(), "", nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(scopes) != 2 || scopes[1] != "FullAccess" {
		t.Fatalf("scopes requested = %v, want the default FullAccess for the empty-scope call", scopes)
	}
}

func TestGetJWT_SendsBareJWSWithDocumentedClaims(t *testing.T) {
	var claims jwt.MapClaims
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/token" {
			t.Errorf("token request = %s %s, want GET /token", r.Method, r.URL.Path)
		}
		claims = parseJWS(t, r)
		_ = json.NewEncoder(w).Encode(map[string]any{"AccessToken": "token", "TokenType": "Bearer", "ExpiresIn": 3600})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))
	if _, err := svc.GetJWT(context.Background(), "", nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for claim, want := range map[string]string{"iss": "test-client-id", "sub": "test-client-id", "aud": "test-user-token", "scope": "FullAccess"} {
		if claims[claim] != want {
			t.Errorf("claim %s = %v, want %q", claim, claims[claim], want)
		}
	}
	if _, ok := claims["iat"]; !ok {
		t.Error("claim iat is missing")
	}
	if got := categoriesClaim(claims); len(got) != 1 || got[0] != "All" {
		t.Errorf("categories = %v, want [All]", got)
	}
}

func TestGetJWT_FullAccessWithoutCategoriesOmitsClaim(t *testing.T) {
	var claims jwt.MapClaims
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims = parseJWS(t, r)
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))
	if _, err := svc.GetJWT(context.Background(), "FullAccess", nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, present := claims["categories"]; present {
		t.Errorf("categories = %v, want the claim omitted for FullAccess", claims["categories"])
	}
}

func TestGetJWT_RejectsInvalidScopeAndMissingCategoriesBeforeCallingUpstream(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	cfg := testOAuthConfig(server.URL)
	cfg.DefaultScope, cfg.DefaultForms = "Read_Write", nil
	svc := NewAuthService(server.Client(), cfg)

	if _, err := svc.GetJWT(context.Background(), "ReadOnly", []string{"All"}, false); !errors.Is(err, model.ErrInvalidScope) {
		t.Errorf("unknown scope: err = %v, want ErrInvalidScope", err)
	}
	if _, err := svc.GetJWT(context.Background(), "Read", nil, false); !errors.Is(err, model.ErrCategoriesRequired) {
		t.Errorf("Read without categories: err = %v, want ErrCategoriesRequired", err)
	}
	if requests != 0 {
		t.Errorf("upstream requests = %d, want 0", requests)
	}
}

func TestGetJWT_TransmitScope(t *testing.T) {
	tests := []struct {
		name           string
		defaultScope   string
		defaultForms   []string
		wantScope      string
		wantCategories []string
	}{
		{"FullAccess default already permits Transmit", "FullAccess", []string{"All"}, "FullAccess", []string{"All"}},
		{"narrower default asks for Transmit", "Read_Write", []string{"W21099"}, "Transmit", []string{"W21099"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var claims jwt.MapClaims
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				claims = parseJWS(t, r)
				_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
			}))
			defer server.Close()

			cfg := testOAuthConfig(server.URL)
			cfg.DefaultScope, cfg.DefaultForms = tc.defaultScope, tc.defaultForms
			svc := NewAuthService(server.Client(), cfg)

			if _, err := svc.GetJWT(context.Background(), ScopeTransmit, nil, false); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if claims["scope"] != tc.wantScope {
				t.Errorf("scope = %v, want %s", claims["scope"], tc.wantScope)
			}
			if got := categoriesClaim(claims); strings.Join(got, ",") != strings.Join(tc.wantCategories, ",") {
				t.Errorf("categories = %v, want %v", got, tc.wantCategories)
			}
		})
	}
}

func TestGetJWT_CacheExpiresFromExpiresInWithMargin(t *testing.T) {
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		_ = json.NewEncoder(w).Encode(map[string]any{"AccessToken": fmt.Sprintf("token-%d", requests), "ExpiresIn": 3600})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL)).(*authService)
	start := time.Now()
	now := start
	svc.now = func() time.Time { return now }

	if _, err := svc.GetJWT(context.Background(), "", nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	now = start.Add(time.Hour - tokenExpiryMargin - time.Second)
	if _, err := svc.GetJWT(context.Background(), "", nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d before the margin, want 1 (cache hit)", requests)
	}

	now = start.Add(time.Hour - tokenExpiryMargin + time.Second)
	if _, err := svc.GetJWT(context.Background(), "", nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if requests != 2 {
		t.Fatalf("requests = %d inside the margin, want 2 (refetch)", requests)
	}
}

func TestUsableLifetime(t *testing.T) {
	tests := []struct {
		ttl, want time.Duration
	}{
		{time.Hour, time.Hour - tokenExpiryMargin},
		{0, defaultTokenTTL - tokenExpiryMargin},
		{2 * time.Minute, time.Minute},
	}
	for _, tc := range tests {
		if got := usableLifetime(tc.ttl); got != tc.want {
			t.Errorf("usableLifetime(%v) = %v, want %v", tc.ttl, got, tc.want)
		}
	}
}

func TestGetJWT_ConcurrentCallsShareOneTokenRequest(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		time.Sleep(100 * time.Millisecond)
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	var wg sync.WaitGroup
	errs := make(chan error, 10)
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if token, err := svc.GetJWT(context.Background(), "", nil, false); err != nil || token != "token" {
				errs <- fmt.Errorf("token=%q err=%v", token, err)
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Error(err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("token requests = %d, want 1 shared by all callers", got)
	}
}

func TestGetJWT_CallerCancellationDoesNotFailOtherWaiters(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-release
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	ctx, cancel := context.WithCancel(context.Background())
	firstErr := make(chan error, 1)
	go func() {
		_, err := svc.GetJWT(ctx, "", nil, false)
		firstErr <- err
	}()

	secondToken := make(chan string, 1)
	go func() {
		token, _ := svc.GetJWT(context.Background(), "", nil, false)
		secondToken <- token
	}()

	cancel()
	if err := <-firstErr; !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled caller err = %v, want context.Canceled", err)
	}
	close(release)
	if token := <-secondToken; token != "token" {
		t.Errorf("other caller token = %q, want it to still receive the token", token)
	}
}

func TestGetJWT_UpstreamErrorReturnsPayloadError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"Message": "invalid client"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	_, err := svc.GetJWT(context.Background(), "FullAccess", []string{"All"}, false)
	if err == nil {
		t.Fatal("expected an error for a non-2xx OAuth response")
	}
	var payloadErr *model.PayloadError
	if !errors.As(err, &payloadErr) {
		t.Fatalf("expected a *dtos.PayloadError, got %T: %v", err, err)
	}
}

func TestGetJWT_DocumentedAuthErrorsAreTyped(t *testing.T) {
	tests := []struct {
		code string
		want error
	}{
		{model.AuthCodeHeaderMissing, model.ErrAuthenticationHeaderMissing},
		{model.AuthCodeInvalidJWS, model.ErrInvalidJWS},
		{model.AuthCodeInvalidScope, model.ErrInvalidScope},
		{model.AuthCodeInvalidCategories, model.ErrInvalidCategories},
	}

	for _, tc := range tests {
		t.Run(tc.code, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = fmt.Fprintf(w, `{"StatusCode":401,"StatusName":"Unauthorized","StatusMessage":"Invalid credentials",
					"AccessToken":"null","TokenType":"null","ExpiresIn":0,
					"Errors":[{"Id":%q,"Name":"Authentication","Message":"rejected"}]}`, tc.code)
			}))
			defer server.Close()

			svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))
			_, err := svc.GetJWT(context.Background(), "", nil, false)

			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want errors.Is %v", err, tc.want)
			}
			var authErr *model.AuthError
			if !errors.As(err, &authErr) {
				t.Fatalf("err = %T, want *dtos.AuthError", err)
			}
			if authErr.HTTPStatus != http.StatusUnauthorized || authErr.StatusMessage != "Invalid credentials" {
				t.Errorf("AuthError = %+v, want HTTP 401 with the StatusMessage", authErr)
			}
			if len(authErr.Errors) != 1 || authErr.Errors[0].Id != tc.code {
				t.Errorf("AuthError.Errors = %+v, want the %s entry", authErr.Errors, tc.code)
			}
		})
	}
}

// TestGetJWT_SuccessStatusWithErrorsIsAnAuthError — an OAuth body with Errors and no token is a
// refusal even when the HTTP status is 200.
func TestGetJWT_SuccessStatusWithErrorsIsAnAuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"StatusCode":401,"AccessToken":"null","Errors":[{"Id":"AUTH-100005","Name":"Authentication","Message":"Invalid JWS"}]}`))
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))
	if _, err := svc.GetJWT(context.Background(), "", nil, false); !errors.Is(err, model.ErrInvalidJWS) {
		t.Fatalf("err = %v, want ErrInvalidJWS", err)
	}
}

func TestGetJWT_ResponseMissingAccessTokenReturnsError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"Foo": "bar"})
	}))
	defer server.Close()

	svc := NewAuthService(server.Client(), testOAuthConfig(server.URL))

	if _, err := svc.GetJWT(context.Background(), "FullAccess", []string{"All"}, false); err == nil {
		t.Fatal("expected an error when the OAuth response has no AccessToken")
	}
}

func TestNewAuthService_NilClientDefaultsToTimeoutClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"AccessToken": "token"})
	}))
	defer server.Close()

	svc := NewAuthService(nil, testOAuthConfig(server.URL))
	if token, err := svc.GetJWT(context.Background(), "", nil, false); err != nil || token != "token" {
		t.Fatalf("nil-client service did not use a working default client: token=%q err=%v", token, err)
	}
}

func TestValidateTokenRequest(t *testing.T) {
	tests := []struct {
		scope      string
		categories []string
		want       string
		wantErr    error
	}{
		{"FullAccess", nil, ScopeFullAccess, nil},
		{"fullaccess", nil, ScopeFullAccess, nil},
		{"Read", []string{"AddressBook"}, ScopeRead, nil},
		{"read_write", []string{"W21099"}, ScopeReadWrite, nil},
		{"Transmit", []string{"W21099"}, ScopeTransmit, nil},
		{"Write", []string{" "}, "", model.ErrCategoriesRequired},
		{"Transmit", nil, "", model.ErrCategoriesRequired},
		{"ReadOnly", []string{"All"}, "", model.ErrInvalidScope},
		{"", []string{"All"}, "", model.ErrInvalidScope},
	}
	for _, tc := range tests {
		got, err := ValidateTokenRequest(tc.scope, tc.categories)
		if !errors.Is(err, tc.wantErr) || got != tc.want {
			t.Errorf("ValidateTokenRequest(%q, %v) = %q, %v; want %q, %v", tc.scope, tc.categories, got, err, tc.want, tc.wantErr)
		}
	}
}
