package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/config"
	model "github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/helper/http"
	jwt "github.com/golang-jwt/jwt/v5"
)

const (
	// defaultTokenTTL is used when the OAuth response omits ExpiresIn; the API documents 3600s.
	defaultTokenTTL = time.Hour
	// tokenExpiryMargin retires a cached token this long before the API expires it, so a request
	// that starts just before expiry does not reach the API with a dead token.
	tokenExpiryMargin = 5 * time.Minute
	// jwsIssuedAtSkew backdates the JWS iat claim to tolerate clock drift between this host and
	// the OAuth server. The JWS is valid for 5 minutes and is sent as soon as it is signed.
	jwsIssuedAtSkew = 45 * time.Second
)

// AuthService obtains and caches TaxBandits OAuth 2.0 access tokens.
type AuthService interface {
	// GetJWT returns a cached or freshly issued access token for scope and categories.
	//
	// An empty scope uses the configured default scope and categories. A non-empty scope with no
	// categories uses the configured default categories, except FullAccess, which needs none.
	// Categories are required for every other scope. A Transmit request with no categories is
	// served by the default token when the default scope is FullAccess, which already permits
	// Transmit.
	//
	// forceRefresh discards the cached token for the same scope and categories and fetches a new
	// one; the 401 retry uses it. It never changes the scope or categories that are requested.
	GetJWT(ctx context.Context, scope string, categories []string, forceRefresh bool) (string, error)
}

type cachedToken struct {
	token  string
	expiry time.Time
}

// tokenCall is a token request in flight. Concurrent callers for the same scope and categories
// wait on done and share its result rather than each signing a JWS.
type tokenCall struct {
	done  chan struct{}
	token string
	err   error
}

type authService struct {
	client            *http.Client
	cfg               config.OAuthConfig
	defaultScope      string
	defaultCategories []string
	now               func() time.Time

	mu       sync.Mutex
	tokens   map[string]cachedToken
	inflight map[string]*tokenCall
}

// NewAuthService builds an AuthService that issues requests via client and authenticates using
// cfg's OAuth credentials. A nil client defaults to a 30-second-timeout *http.Client. When cfg
// sets neither DefaultScope nor DefaultForms, the default token is FullAccess for category All.
func NewAuthService(client *http.Client, cfg config.OAuthConfig) AuthService {
	if client == nil {
		client = httphelper.DefaultClient()
	}

	defaultScope, defaultCategories := strings.TrimSpace(cfg.DefaultScope), cleanCategories(cfg.DefaultForms)
	if defaultScope == "" {
		defaultScope = ScopeFullAccess
		if len(defaultCategories) == 0 {
			defaultCategories = []string{CategoryAll}
		}
	} else if normalized, err := NormalizeScope(defaultScope); err == nil {
		defaultScope = normalized
	}

	return &authService{
		client:            client,
		cfg:               cfg,
		defaultScope:      defaultScope,
		defaultCategories: defaultCategories,
		now:               time.Now,
		tokens:            make(map[string]cachedToken),
		inflight:          make(map[string]*tokenCall),
	}
}

func (s *authService) GetJWT(ctx context.Context, scope string, categories []string, forceRefresh bool) (string, error) {
	scope, categories, err := s.resolve(scope, categories)
	if err != nil {
		return "", err
	}
	if s.cfg.ClientID == "" || s.cfg.ClientSecret == "" || s.cfg.UserToken == "" {
		return "", model.ErrCredentialsNotConfigured
	}

	key := tokenCacheKey(scope, categories)

	s.mu.Lock()
	if forceRefresh {
		delete(s.tokens, key)
	} else if cached, ok := s.tokens[key]; ok && s.now().Before(cached.expiry) {
		s.mu.Unlock()
		return cached.token, nil
	}

	call, inFlight := s.inflight[key]
	if !inFlight {
		call = &tokenCall{done: make(chan struct{})}
		s.inflight[key] = call
		// The fetch outlives a caller that gives up, so the others waiting on it still get a
		// token; the HTTP client's timeout bounds it.
		go s.fetch(context.WithoutCancel(ctx), key, scope, categories, call)
	}
	s.mu.Unlock()

	select {
	case <-call.done:
		return call.token, call.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// resolve applies the defaults described on GetJWT and validates the result.
func (s *authService) resolve(scope string, categories []string) (string, []string, error) {
	categories = cleanCategories(categories)
	if strings.TrimSpace(scope) == "" {
		scope = s.defaultScope
		if len(categories) == 0 {
			categories = s.defaultCategories
		}
	}

	scope, err := NormalizeScope(scope)
	if err != nil {
		return "", nil, err
	}

	if len(categories) == 0 && scope != ScopeFullAccess {
		if scope == ScopeTransmit && s.defaultScope == ScopeFullAccess {
			return s.defaultScope, s.defaultCategories, nil
		}
		categories = s.defaultCategories
	}

	if _, err := ValidateTokenRequest(scope, categories); err != nil {
		return "", nil, err
	}
	return scope, categories, nil
}

func (s *authService) fetch(ctx context.Context, key, scope string, categories []string, call *tokenCall) {
	requestedAt := s.now()
	token, ttl, err := s.requestToken(ctx, scope, categories)

	s.mu.Lock()
	if err == nil {
		s.tokens[key] = cachedToken{token: token, expiry: requestedAt.Add(usableLifetime(ttl))}
	}
	delete(s.inflight, key)
	s.mu.Unlock()

	call.token, call.err = token, err
	close(call.done)
}

// usableLifetime is how long a token is served from the cache: its lifetime less
// tokenExpiryMargin, or half its lifetime when that is shorter than twice the margin.
func usableLifetime(ttl time.Duration) time.Duration {
	if ttl <= 0 {
		ttl = defaultTokenTTL
	}
	if ttl < 2*tokenExpiryMargin {
		return ttl / 2
	}
	return ttl - tokenExpiryMargin
}

// tokenCacheKey identifies a token by scope and categories, ignoring category order.
func tokenCacheKey(scope string, categories []string) string {
	sorted := slices.Clone(categories)
	slices.Sort(sorted)
	return scope + "::" + strings.Join(sorted, ",")
}

func (s *authService) createJWS(scope string, categories []string) (string, error) {
	claims := jwt.MapClaims{
		"iss":   s.cfg.ClientID,
		"sub":   s.cfg.ClientID,
		"aud":   s.cfg.UserToken,
		"iat":   s.now().Add(-jwsIssuedAtSkew).Unix(),
		"scope": scope,
	}
	if len(categories) > 0 {
		claims["categories"] = categories
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["typ"] = "JWT"

	return token.SignedString([]byte(s.cfg.ClientSecret))
}

// tokenResponse is the OAuth token endpoint's response body.
type tokenResponse struct {
	StatusCode    int             `json:"StatusCode"`
	StatusName    string          `json:"StatusName"`
	StatusMessage string          `json:"StatusMessage"`
	AccessToken   string          `json:"AccessToken"`
	ExpiresIn     int             `json:"ExpiresIn"`
	Errors        []model.ErrorV3 `json:"Errors"`
}

// requestToken signs a fresh JWS, which the OAuth server accepts for only 5 minutes, and
// exchanges it for an access token. It returns the token and its lifetime from ExpiresIn.
func (s *authService) requestToken(ctx context.Context, scope string, categories []string) (string, time.Duration, error) {
	jwsToken, err := s.createJWS(scope, categories)
	if err != nil {
		return "", 0, err
	}

	endpoint := strings.TrimRight(s.cfg.URL, "/") + s.cfg.TokenPath
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", 0, err
	}
	request.Header.Set("Authentication", jwsToken)

	response, err := s.client.Do(request)
	if err != nil {
		return "", 0, err
	}
	defer response.Body.Close()

	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return "", 0, err
	}
	payload, _ := httphelper.DecodeResponseBody(bytes.NewReader(raw))

	// A field of an unexpected type leaves the others decoded; what matters is checked below.
	var body tokenResponse
	_ = json.Unmarshal(raw, &body)

	token := body.AccessToken
	if token == "null" {
		token = ""
	}

	success := response.StatusCode >= http.StatusOK && response.StatusCode < http.StatusMultipleChoices
	if !success || (token == "" && len(body.Errors) > 0) {
		return "", 0, &model.AuthError{
			HTTPStatus:    response.StatusCode,
			StatusCode:    body.StatusCode,
			StatusName:    body.StatusName,
			StatusMessage: body.StatusMessage,
			Errors:        body.Errors,
			Payload:       payload,
		}
	}
	if token == "" {
		return "", 0, fmt.Errorf("oauth response does not contain AccessToken")
	}

	return token, time.Duration(body.ExpiresIn) * time.Second, nil
}
