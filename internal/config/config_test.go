package config

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

func configEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"HTTP_PORT", "SHUTDOWN_TIMEOUT", "HTTP_READ_HEADER_TIMEOUT", "HTTP_READ_TIMEOUT", "HTTP_WRITE_TIMEOUT", "HTTP_IDLE_TIMEOUT", "POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER", "POSTGRES_CONNECT_TIMEOUT", "POSTGRES_QUERY_TIMEOUT"} {
		t.Setenv(key, "")
	}
	t.Setenv("POSTGRES_PASSWORD", "p@ss:word/x")
	t.Setenv("POSTGRES_DB", "threats")
}

func TestConfigDefaultsAndEscapedCredentials(t *testing.T) {
	configEnv(t)
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != ":8080" || cfg.PostgresPort != "5432" || cfg.PostgresQueryTimeout != 3*time.Second {
		t.Fatalf("unexpected defaults: port=%s dbport=%s querytimeout=%s", cfg.Port, cfg.PostgresPort, cfg.PostgresQueryTimeout)
	}
	parsed, err := url.Parse(cfg.DatabaseURL())
	if err != nil {
		t.Fatal(err)
	}
	password, _ := parsed.User.Password()
	if password != "p@ss:word/x" || parsed.Host != "localhost:5432" || parsed.Path != "/threats" {
		t.Fatal("credentials or database address were not encoded correctly")
	}
}

func TestConfigRejectsInvalidValues(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"POSTGRES_PASSWORD", ""}, {"POSTGRES_DB", ""},
		{"POSTGRES_QUERY_TIMEOUT", "-1s"}, {"SHUTDOWN_TIMEOUT", "invalid"},
		{"HTTP_PORT", "8080"}, {"POSTGRES_PORT", "65536"},
	} {
		t.Run(tc.key+"="+tc.value, func(t *testing.T) {
			configEnv(t)
			t.Setenv(tc.key, tc.value)
			if _, err := New(); err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("expected error naming %s, got %v", tc.key, err)
			}
		})
	}
}
