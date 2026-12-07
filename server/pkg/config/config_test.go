package config

import (
	"os"
	"strings"
	"testing"
)

func TestLoadReadsEnvironmentVariables(t *testing.T) {
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("SERVER_READ_TIMEOUT_SEC", "20")
	t.Setenv("OAUTH_URL", "https://oauth.example.com")
	t.Setenv("OAUTH_TOKEN_PATH", "/custom-token")
	t.Setenv("PUBLIC_API_URL", "https://api.example.com")
	t.Setenv("AWS_ACCESS_KEY", "access-key")

	cfg := Load()

	if cfg.Server.Port != "9090" {
		t.Errorf("Server.Port = %q, want %q", cfg.Server.Port, "9090")
	}
	if cfg.Server.ReadTimeoutSec != 20 {
		t.Errorf("Server.ReadTimeoutSec = %d, want 20", cfg.Server.ReadTimeoutSec)
	}
	if cfg.OAuth.URL != "https://oauth.example.com" {
		t.Errorf("OAuth.URL = %q, want %q", cfg.OAuth.URL, "https://oauth.example.com")
	}
	if cfg.OAuth.TokenPath != "/custom-token" {
		t.Errorf("OAuth.TokenPath = %q, want %q", cfg.OAuth.TokenPath, "/custom-token")
	}
	if cfg.PublicAPI.URL != "https://api.example.com" {
		t.Errorf("PublicAPI.URL = %q, want %q", cfg.PublicAPI.URL, "https://api.example.com")
	}
	if cfg.S3.AccessKey != "access-key" {
		t.Errorf("S3.AccessKey = %q, want %q", cfg.S3.AccessKey, "access-key")
	}
	if cfg.S3.Region != "us-east-1" {
		t.Errorf("S3.Region = %q, want the fixed region us-east-1", cfg.S3.Region)
	}
}

func TestLoadSecureDefaults(t *testing.T) {
	for _, key := range []string{"SERVER_HOST", "CORS_ALLOWED_ORIGINS", "AUTH_TOKEN_ENDPOINT_ENABLED", "OAUTH_DEFAULT_SCOPE", "OAUTH_DEFAULT_CATEGORIES"} {
		t.Setenv(key, "") // restores the original value after the test
		_ = os.Unsetenv(key)
	}

	cfg := Load()

	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("Server.Host = %q, want loopback", cfg.Server.Host)
	}
	if got := strings.Join(cfg.Server.CORSAllowedOrigins, ","); got != "http://localhost:3000,http://127.0.0.1:3000" {
		t.Errorf("Server.CORSAllowedOrigins = %q, want the local client origins", got)
	}
	if !cfg.Server.TokenEndpointEnabled {
		t.Error("Server.TokenEndpointEnabled = false, want true so the demo OAuth page keeps working")
	}
	if cfg.OAuth.DefaultScope != "FullAccess" || strings.Join(cfg.OAuth.DefaultForms, ",") != "All" {
		t.Errorf("OAuth defaults = %q/%v, want FullAccess/[All]", cfg.OAuth.DefaultScope, cfg.OAuth.DefaultForms)
	}
}

func TestLoadReadsSecuritySettings(t *testing.T) {
	t.Setenv("SERVER_HOST", "0.0.0.0")
	t.Setenv("CORS_ALLOWED_ORIGINS", " https://app.example.com , ,https://admin.example.com")
	t.Setenv("AUTH_TOKEN_ENDPOINT_ENABLED", "false")
	t.Setenv("OAUTH_DEFAULT_SCOPE", "Read_Write")
	t.Setenv("OAUTH_DEFAULT_CATEGORIES", "AddressBook,W21099")

	cfg := Load()

	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("Server.Host = %q, want 0.0.0.0", cfg.Server.Host)
	}
	if got := strings.Join(cfg.Server.CORSAllowedOrigins, ","); got != "https://app.example.com,https://admin.example.com" {
		t.Errorf("Server.CORSAllowedOrigins = %q, want the trimmed, non-blank entries", got)
	}
	if cfg.Server.TokenEndpointEnabled {
		t.Error("Server.TokenEndpointEnabled = true, want false")
	}
	if cfg.OAuth.DefaultScope != "Read_Write" || strings.Join(cfg.OAuth.DefaultForms, ",") != "AddressBook,W21099" {
		t.Errorf("OAuth defaults = %q/%v, want Read_Write/[AddressBook W21099]", cfg.OAuth.DefaultScope, cfg.OAuth.DefaultForms)
	}
}

func TestLoadFallsBackWhenIntEnvIsEmpty(t *testing.T) {
	t.Setenv("SERVER_READ_TIMEOUT_SEC", "")

	cfg := Load()

	if cfg.Server.ReadTimeoutSec != 15 {
		t.Errorf("Server.ReadTimeoutSec = %d, want fallback 15", cfg.Server.ReadTimeoutSec)
	}
}

func TestGetEnvAsIntFallsBackOnInvalidValue(t *testing.T) {
	t.Setenv("SOME_INT_ENV", "not-a-number")

	if got := getEnvAsInt("SOME_INT_ENV", 42); got != 42 {
		t.Errorf("getEnvAsInt(invalid) = %d, want fallback 42", got)
	}
}

func TestGetEnvFallsBackWhenUnset(t *testing.T) {
	if got := getEnv("DEFINITELY_UNSET_ENV_VAR", "fallback"); got != "fallback" {
		t.Errorf("getEnv(unset) = %q, want %q", got, "fallback")
	}
}
