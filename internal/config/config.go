package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Config is the process configuration read from the environment.
type Config struct {
	DatabaseURL  string
	HTTPAddr     string
	CookieSecure bool
	DemoSeed     bool
	Location     *time.Location
}

// FromEnv reads configuration. DATABASE_URL is required. HTTP_ADDR defaults to
// the loopback address used when the binary runs directly on the host.
// Implements: CORE-012, SEC-001, DATA-008
// Spec: docs/specs/0001-dashboard-foundation.md
func FromEnv() (Config, error) {
	rawURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if rawURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") || parsed.Host == "" {
		return Config{}, errors.New("invalid DATABASE_URL")
	}
	if _, err := pgx.ParseConfig(rawURL); err != nil {
		return Config{}, errors.New("invalid DATABASE_URL")
	}

	addr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_ADDR %q", addr)
	}

	secure, err := parseBool(os.Getenv("COOKIE_SECURE"))
	if err != nil {
		return Config{}, errors.New("invalid COOKIE_SECURE")
	}
	zone := strings.TrimSpace(os.Getenv("DASHBOARD_TIMEZONE"))
	if zone == "" {
		zone = "UTC"
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return Config{}, errors.New("invalid DASHBOARD_TIMEZONE")
	}
	demoSeed, err := parseDemoSeed(os.Getenv("DASHBOARD_DEMO_SEED"))
	if err != nil {
		return Config{}, errors.New("invalid DASHBOARD_DEMO_SEED")
	}

	return Config{
		DatabaseURL:  rawURL,
		HTTPAddr:     addr,
		CookieSecure: secure,
		DemoSeed:     demoSeed,
		Location:     location,
	}, nil
}

func parseDemoSeed(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "true", "1":
		return true, nil
	case "false", "0":
		return false, nil
	default:
		return false, errors.New("invalid boolean")
	}
}

func parseBool(value string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "false", "0":
		return false, nil
	case "true", "1":
		return true, nil
	default:
		return false, errors.New("invalid boolean")
	}
}

// Redact removes the database user and password from an error string.
// Implements: DATA-004
// Spec: docs/specs/architecture.md
func Redact(err error, databaseURL string) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	parsed, parseErr := url.Parse(databaseURL)
	if parseErr != nil || parsed.User == nil {
		return msg
	}
	if password, ok := parsed.User.Password(); ok && password != "" {
		msg = strings.ReplaceAll(msg, password, "[redacted]")
	}
	if user := parsed.User.Username(); user != "" {
		msg = strings.ReplaceAll(msg, user, "[redacted]")
	}
	return msg
}
