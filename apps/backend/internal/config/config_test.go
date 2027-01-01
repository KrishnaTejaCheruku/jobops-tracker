package config

import (
	"reflect"
	"testing"
)

func TestLoadUsesDefaultCORSAllowedOrigins(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "")

	cfg := Load()

	expected := defaultCORSAllowedOrigins()
	if !reflect.DeepEqual(cfg.CORSAllowedOrigins, expected) {
		t.Fatalf("expected default CORS origins %v, got %v", expected, cfg.CORSAllowedOrigins)
	}
}

func TestLoadParsesCORSAllowedOrigins(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", " https://jobops.me,https://www.jobops.me, https://jobops.me ,,http://localhost:5173 ")

	cfg := Load()

	expected := []string{
		"https://jobops.me",
		"https://www.jobops.me",
		"http://localhost:5173",
	}
	if !reflect.DeepEqual(cfg.CORSAllowedOrigins, expected) {
		t.Fatalf("expected CORS origins %v, got %v", expected, cfg.CORSAllowedOrigins)
	}
}

func TestConfigAllowsConfiguredCORSOrigins(t *testing.T) {
	cfg := Config{
		CORSAllowedOrigins: []string{
			"https://jobops.me",
			"https://www.jobops.me",
		},
	}

	if !cfg.IsCORSOriginAllowed("https://jobops.me") {
		t.Fatal("expected configured origin to be allowed")
	}
	if cfg.IsCORSOriginAllowed("https://evil.example") {
		t.Fatal("expected unconfigured web origin to be rejected")
	}
}

func TestConfigRejectsBrowserExtensionCORSOrigins(t *testing.T) {
	cfg := Config{
		CORSAllowedOrigins: []string{
			"https://jobops.me",
		},
	}

	if cfg.IsCORSOriginAllowed("chrome-extension://abcdefghijklmnopabcdefghijklmnop") {
		t.Fatal("expected browser extension origin to be rejected")
	}
}
