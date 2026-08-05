package config

import (
	"testing"
	"time"
)

const validSecret = "0123456789abcdef0123456789abcdef0123"

func setEnv(t *testing.T, kv map[string]string) {
	t.Helper()

	// Clear everything Load reads so a test never inherits the developer's
	// shell or a previous case.
	for _, k := range []string{
		"APP_PORT", "APP_ENV",
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "DB_SSLMODE",
		"JWT_SECRET", "JWT_ACCESS_EXPIRE", "JWT_REFRESH_EXPIRE",
		"GITHUB_CLIENT_ID", "GITHUB_CLIENT_SECRET",
		"GITLAB_CLIENT_ID", "GITLAB_CLIENT_SECRET",
	} {
		t.Setenv(k, "")
	}

	for k, v := range kv {
		t.Setenv(k, v)
	}
}

func TestLoadAppliesDefaults(t *testing.T) {
	setEnv(t, map[string]string{"JWT_SECRET": validSecret})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned an unexpected error: %v", err)
	}

	if cfg.AppPort != "8081" {
		t.Errorf("AppPort = %q, want %q", cfg.AppPort, "8081")
	}
	if cfg.DBHost != "localhost" {
		t.Errorf("DBHost = %q, want %q", cfg.DBHost, "localhost")
	}
	if cfg.DBSSLMode != "disable" {
		t.Errorf("DBSSLMode = %q, want %q", cfg.DBSSLMode, "disable")
	}
	if cfg.JWTAccessExpire != 15*time.Minute {
		t.Errorf("JWTAccessExpire = %v, want %v", cfg.JWTAccessExpire, 15*time.Minute)
	}
	if cfg.JWTRefreshExpire != 168*time.Hour {
		t.Errorf("JWTRefreshExpire = %v, want %v", cfg.JWTRefreshExpire, 168*time.Hour)
	}
	if cfg.IsProduction() {
		t.Error("IsProduction() = true, want false for the default environment")
	}
}

func TestLoadRejectsBadConfig(t *testing.T) {
	tests := map[string]map[string]string{
		"missing secret": {},
		"short secret":   {"JWT_SECRET": "tooshort"},
		"unparsable duration": {
			"JWT_SECRET":        validSecret,
			"JWT_ACCESS_EXPIRE": "15minutes",
		},
		"non-positive duration": {
			"JWT_SECRET":        validSecret,
			"JWT_ACCESS_EXPIRE": "-5m",
		},
		"production without TLS": {
			"JWT_SECRET": validSecret,
			"APP_ENV":    "production",
			"DB_SSLMODE": "disable",
		},
	}

	for name, env := range tests {
		t.Run(name, func(t *testing.T) {
			setEnv(t, env)

			if _, err := Load(); err == nil {
				t.Fatal("Load() succeeded, want an error")
			}
		})
	}
}

func TestDSNUsesConfiguredSSLMode(t *testing.T) {
	setEnv(t, map[string]string{
		"JWT_SECRET": validSecret,
		"DB_HOST":    "postgres",
		"DB_SSLMODE": "require",
	})

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned an unexpected error: %v", err)
	}

	want := "host=postgres port=5432 user=postgres password=postgres " +
		"dbname=auth_db sslmode=require"

	if got := cfg.DSN(); got != want {
		t.Errorf("DSN() = %q, want %q", got, want)
	}
}
