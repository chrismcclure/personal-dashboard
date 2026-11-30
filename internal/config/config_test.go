package config

import (
	"errors"
	"testing"
)

// Verifies: CORE-012
func TestFromEnvRequiresDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("DASHBOARD_TIMEZONE", "")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected an error")
	}
}

// Verifies: CORE-012, SEC-001
func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://dashboard:dashboard@postgres:5432/dashboard?sslmode=disable")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("DASHBOARD_TIMEZONE", "")
	t.Setenv("DASHBOARD_DEMO_SEED", "")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8080" {
		t.Fatalf("addr = %s", cfg.HTTPAddr)
	}
	if cfg.CookieSecure {
		t.Fatal("expected insecure cookies by default")
	}
	if !cfg.DemoSeed {
		t.Fatal("expected demo seeding when DASHBOARD_DEMO_SEED is unset")
	}
	if cfg.Location == nil || cfg.Location.String() != "UTC" {
		t.Fatalf("zone = %v", cfg.Location)
	}
}

// Verifies: CORE-012
func TestFromEnvRejectsBadValues(t *testing.T) {
	t.Setenv("HTTP_ADDR", "127.0.0.1:8080")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("DASHBOARD_TIMEZONE", "")
	t.Setenv("DASHBOARD_DEMO_SEED", "true")
	t.Setenv("DATABASE_URL", "http://example.com")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected invalid database url")
	}

	t.Setenv("DATABASE_URL", "postgres://dashboard:dashboard@postgres:5432/dashboard")
	t.Setenv("HTTP_ADDR", "not-an-address")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected invalid address")
	}

	t.Setenv("HTTP_ADDR", ":8080")
	t.Setenv("COOKIE_SECURE", "maybe")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected invalid cookie flag")
	}

	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("HTTP_ADDR", "127.0.0.1:8080")
	t.Setenv("DASHBOARD_TIMEZONE", "Not/AZone")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected invalid timezone")
	}

	t.Setenv("DASHBOARD_TIMEZONE", "UTC")
	t.Setenv("DASHBOARD_DEMO_SEED", "maybe")
	if _, err := FromEnv(); err == nil {
		t.Fatal("expected invalid demo seed flag")
	}
}

// Verifies: DATA-008
func TestDemoSeedCanBeDisabled(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://dashboard:dashboard@postgres:5432/dashboard?sslmode=disable")
	t.Setenv("HTTP_ADDR", "127.0.0.1:8080")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("DASHBOARD_TIMEZONE", "UTC")
	for _, value := range []string{"false", "0"} {
		t.Setenv("DASHBOARD_DEMO_SEED", value)
		cfg, err := FromEnv()
		if err != nil {
			t.Fatal(err)
		}
		if cfg.DemoSeed {
			t.Fatalf("%s left seeding enabled", value)
		}
	}
}

// Verifies: DATA-004
func TestRedactRemovesCredentials(t *testing.T) {
	err := errors.New("connect failed for dashboard:s3cret@postgres")
	got := Redact(err, "postgres://dashboard:s3cret@postgres:5432/dashboard")
	if got == err.Error() || containsAny(got, "s3cret", "dashboard:s3cret") {
		t.Fatalf("redact = %s", got)
	}
}

func containsAny(s string, parts ...string) bool {
	for _, part := range parts {
		if part != "" && contains(s, part) {
			return true
		}
	}
	return false
}

func contains(s, part string) bool {
	return len(part) > 0 && len(s) >= len(part) && (s == part || len(s) > 0 && stringIndex(s, part) >= 0)
}

func stringIndex(s, part string) int {
	for i := 0; i+len(part) <= len(s); i++ {
		if s[i:i+len(part)] == part {
			return i
		}
	}
	return -1
}
