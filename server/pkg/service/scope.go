package service

import (
	"fmt"
	"strings"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
)

// OAuth 2.0 scopes accepted by the TaxBandits v2.0.0 token endpoint. A scope limits which HTTP
// methods a token may use: Read is GET only, Write and Read_Write exclude Transmit, Transmit
// allows POST only to the Transmit endpoint, and FullAccess is unrestricted.
const (
	ScopeRead       = "Read"
	ScopeWrite      = "Write"
	ScopeReadWrite  = "Read_Write"
	ScopeTransmit   = "Transmit"
	ScopeFullAccess = "FullAccess"
)

// Token categories documented for API v2.0.0. A category narrows a token to one group of
// endpoints. The SDK does not reject names outside this list, so a category the API adds later
// still works; the OAuth server reports an unknown one as dtos.ErrInvalidCategories.
const (
	CategoryAll           = "All"
	CategoryAddressBook   = "AddressBook"
	CategoryWhCertificate = "WhCertificate"
	CategoryVerifications = "Verifications"
	CategoryW21099        = "W21099"
	Category94x           = "94x"
	CategoryACA           = "ACA"
	CategoryExtension     = "Extension"
	CategoryStatePayroll  = "StatePayroll"
	CategoryUtilities     = "Utilities"
	CategoryReports       = "Reports"
)

var scopes = []string{ScopeRead, ScopeWrite, ScopeReadWrite, ScopeTransmit, ScopeFullAccess}

// NormalizeScope returns the documented spelling of scope, matched case-insensitively, or an
// error wrapping dtos.ErrInvalidScope.
func NormalizeScope(scope string) (string, error) {
	trimmed := strings.TrimSpace(scope)
	for _, s := range scopes {
		if strings.EqualFold(trimmed, s) {
			return s, nil
		}
	}
	return "", fmt.Errorf("%w (got %q)", dtos.ErrInvalidScope, scope)
}

// ValidateTokenRequest checks an explicit scope/categories pair before a token is requested. It
// returns the normalized scope, or an error wrapping dtos.ErrInvalidScope or
// dtos.ErrCategoriesRequired.
func ValidateTokenRequest(scope string, categories []string) (string, error) {
	normalized, err := NormalizeScope(scope)
	if err != nil {
		return "", err
	}
	if normalized != ScopeFullAccess && len(cleanCategories(categories)) == 0 {
		return "", fmt.Errorf("%w (scope %s)", dtos.ErrCategoriesRequired, normalized)
	}
	return normalized, nil
}

// cleanCategories returns categories with surrounding whitespace and blank entries removed.
func cleanCategories(categories []string) []string {
	cleaned := make([]string, 0, len(categories))
	for _, c := range categories {
		if c = strings.TrimSpace(c); c != "" {
			cleaned = append(cleaned, c)
		}
	}
	return cleaned
}
