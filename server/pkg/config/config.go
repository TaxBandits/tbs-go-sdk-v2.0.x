// Package config loads server configuration from environment variables
// (via a local .env file, if present) into typed structs.
package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config is the fully-resolved server configuration, grouping settings by
// the subsystem that consumes them.
type Config struct {
	Server    ServerConfig
	OAuth     OAuthConfig
	PublicAPI APIConfig
	TIN        TINConfig
	S3         S3Config
}

// TINConfig holds the RSA public key used to encrypt TINs before they are sent for tokenization.
// The matching private key stays with TaxBandits; this server never sees it.
type TINConfig struct {
	// PublicKeyPEM is the PEM-encoded RSA public key issued by TaxBandits (TIN_PUBLIC_KEY).
	PublicKeyPEM string
	// KeyID is the TaxBandits key id that matches PublicKeyPEM. Empty means "use my current key".
	KeyID string
}

// ServerConfig holds the HTTP server's listen address, timeout and
// browser-facing security settings.
type ServerConfig struct {
	Host               string
	Port               string
	ReadTimeoutSec     int
	WriteTimeoutSec    int
	ShutdownTimeoutSec int
	// CORSAllowedOrigins lists the browser origins allowed to call the server.
	CORSAllowedOrigins []string
	// TokenEndpointEnabled exposes POST /auth/gettoken to loopback callers.
	TokenEndpointEnabled bool
}

// OAuthConfig holds the credentials and endpoint used to obtain TaxBandits
// OAuth 2.0 access tokens.
type OAuthConfig struct {
	URL          string
	TokenPath    string
	ClientID     string
	ClientSecret string
	UserToken    string
	// DefaultScope is the token scope used when a caller does not name one.
	DefaultScope string
	// DefaultForms holds the token categories used when a caller does not name any.
	DefaultForms []string
}

// APIConfig holds the base URL of the TaxBandits public API.
type APIConfig struct {
	URL string
}

// S3Config holds the AWS credentials and bucket details used to proxy
// SSE-C encrypted draft PDFs from S3.
type S3Config struct {
	AccessKey  string
	SecretKey  string
	BucketName string
	Base64Key  string
	Region     string
}

// Load reads configuration from environment variables (loading a local
// .env file first, if one exists) and returns the resolved Config.
func Load() Config {
	_ = godotenv.Load(".env")

	return Config{
		Server: ServerConfig{
			Host:                 getEnv("SERVER_HOST", "127.0.0.1"),
			Port:                 getEnv("SERVER_PORT", ""),
			ReadTimeoutSec:       getEnvAsInt("SERVER_READ_TIMEOUT_SEC", 15),
			WriteTimeoutSec:      getEnvAsInt("SERVER_WRITE_TIMEOUT_SEC", 15),
			ShutdownTimeoutSec:   getEnvAsInt("SERVER_SHUTDOWN_TIMEOUT_SEC", 10),
			CORSAllowedOrigins:   getEnvAsList("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://127.0.0.1:3000"}),
			TokenEndpointEnabled: getEnvAsBool("AUTH_TOKEN_ENDPOINT_ENABLED", true),
		},
		OAuth: OAuthConfig{
			URL:          getEnv("OAUTH_URL", ""),
			TokenPath:    getEnv("OAUTH_TOKEN_PATH", "/token"),
			ClientID:     getEnv("OAUTH_CLIENT_ID", ""),
			ClientSecret: getEnv("OAUTH_CLIENT_SECRET", ""),
			UserToken:    getEnv("OAUTH_USER_TOKEN", ""),
			DefaultScope: getEnv("OAUTH_DEFAULT_SCOPE", "FullAccess"),
			DefaultForms: getEnvAsList("OAUTH_DEFAULT_CATEGORIES", []string{"All"}),
		},
		PublicAPI: APIConfig{
			URL: getEnv("PUBLIC_API_URL", ""),
		},
		TIN: TINConfig{
			PublicKeyPEM: loadTINPublicKey(),
			KeyID:        getEnv("TIN_KEY_ID", ""),
		},
		S3: S3Config{
			AccessKey:  getEnv("AWS_ACCESS_KEY", ""),
			SecretKey:  getEnv("AWS_SECRET_KEY", ""),
			BucketName: getEnv("BUCKET_NAME", ""),
			Base64Key:  getEnv("BASE_64_KEY", ""),
			Region:     "us-east-1",
		},
	}
}

// loadTINPublicKey returns TIN_PUBLIC_KEY.
// Literal "\n" sequences are expanded so a PEM key fits on one .env line.
func loadTINPublicKey() string {
	if key := strings.TrimSpace(getEnv("TIN_PUBLIC_KEY", "")); key != "" {
		return strings.ReplaceAll(key, `\n`, "\n")
	}
	return ""
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvAsInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvAsBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}

	return parsed
}

// getEnvAsList splits a comma-separated variable into its non-blank, trimmed entries.
func getEnvAsList(key string, fallback []string) []string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	var list []string
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			list = append(list, item)
		}
	}
	if len(list) == 0 {
		return fallback
	}

	return list
}
