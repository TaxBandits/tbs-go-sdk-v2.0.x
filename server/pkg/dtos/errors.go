package dtos

import (
	"errors"
	"fmt"
	"strings"
)

// CriticalAPIError represents an unrecoverable error returned by the upstream API.
type CriticalAPIError struct {
	Status  int    `json:"status"`
	Data    any    `json:"data"`
	Message string `json:"message"`
}

func (e *CriticalAPIError) Error() string { return e.Message }

// PayloadError wraps a failed request's response payload.
type PayloadError struct{ Payload any }

func (e *PayloadError) Error() string { return "request failed" }

// ValidationError reports a request the SDK rejected before sending it to the API.
type ValidationError struct{ Message string }

func (e *ValidationError) Error() string { return e.Message }

// Error codes the TaxBandits v2.0.0 OAuth server returns when it refuses to issue a token, as
// documented on the API's OAuth 2.0 Authentication page.
const (
	AuthCodeHeaderMissing     = "AUTH-100002"
	AuthCodeInvalidJWS        = "AUTH-100005"
	AuthCodeInvalidScope      = "AUTH-100048"
	AuthCodeInvalidCategories = "AUTH-100051"
)

// Sentinel errors for token failures. Match them with errors.Is; an *AuthError from the OAuth
// server matches the sentinel for each documented code in its response, and the SDK's own
// pre-flight checks wrap the same sentinels so callers handle both the same way.
var (
	ErrAuthenticationHeaderMissing = errors.New(AuthCodeHeaderMissing + ": the Authentication header is missing or empty")
	ErrInvalidJWS                  = errors.New(AuthCodeInvalidJWS + ": invalid JWS")
	ErrInvalidScope                = errors.New(AuthCodeInvalidScope + ": scope must be one of Read, Write, Read_Write, Transmit, FullAccess")
	ErrInvalidCategories           = errors.New(AuthCodeInvalidCategories + ": one or more categories do not match a recognized form group")
	ErrCategoriesRequired          = errors.New("categories are required for every scope except FullAccess")
	ErrCredentialsNotConfigured    = errors.New("oauth credentials are not configured")
)

var authErrorsByCode = map[string]error{
	AuthCodeHeaderMissing:     ErrAuthenticationHeaderMissing,
	AuthCodeInvalidJWS:        ErrInvalidJWS,
	AuthCodeInvalidScope:      ErrInvalidScope,
	AuthCodeInvalidCategories: ErrInvalidCategories,
}

// AuthError is returned when the TaxBandits OAuth server refuses to issue an access token. It
// keeps the HTTP status, the documented response fields and the full decoded body.
type AuthError struct {
	HTTPStatus    int
	StatusCode    int
	StatusName    string
	StatusMessage string
	Errors        []ErrorV3
	Payload       any
}

func (e *AuthError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "taxbandits oauth: HTTP %d", e.HTTPStatus)
	if e.StatusMessage != "" {
		b.WriteString(": " + e.StatusMessage)
	}
	for _, item := range e.Errors {
		fmt.Fprintf(&b, "; %s %s", item.Id, item.Message)
	}
	return b.String()
}

// Unwrap exposes the response body as a *PayloadError, which callers already unwrap to show the
// upstream payload, and the sentinel for each documented error code in the response.
func (e *AuthError) Unwrap() []error {
	errs := []error{&PayloadError{Payload: e.Payload}}
	for _, item := range e.Errors {
		if sentinel, ok := authErrorsByCode[item.Id]; ok {
			errs = append(errs, sentinel)
		}
	}
	return errs
}
