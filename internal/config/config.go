package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	AppPort string
	AppEnv  string

	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBSSLMode string

	JWTSecret        string
	JWTAccessExpire  time.Duration
	JWTRefreshExpire time.Duration

	GitHubClientID     string
	GitHubClientSecret string
	GitLabClientID     string
	GitLabClientSecret string
}

const (
	EnvProduction  = "production"
	EnvDevelopment = "development"

	minJWTSecretLen = 32
)

// Load reads configuration from the environment, applies defaults for
// everything that has a sensible one, and fails loudly for everything that
// does not. It returns an error instead of exiting so it stays testable.
func Load() (*Config, error) {
	cfg := &Config{
		AppPort: getEnv("APP_PORT", "8081"),
		AppEnv:  getEnv("APP_ENV", EnvDevelopment),

		DBHost:    getEnv("DB_HOST", "localhost"),
		DBPort:    getEnv("DB_PORT", "5432"),
		DBUser:    getEnv("DB_USER", "postgres"),
		DBPass:    getEnv("DB_PASSWORD", "postgres"),
		DBName:    getEnv("DB_NAME", "auth_db"),
		DBSSLMode: getEnv("DB_SSLMODE", "disable"),

		JWTSecret: os.Getenv("JWT_SECRET"),

		GitHubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GitHubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		GitLabClientID:     os.Getenv("GITLAB_CLIENT_ID"),
		GitLabClientSecret: os.Getenv("GITLAB_CLIENT_SECRET"),
	}

	var err error

	cfg.JWTAccessExpire, err = getEnvDuration("JWT_ACCESS_EXPIRE", 15*time.Minute)
	if err != nil {
		return nil, err
	}

	cfg.JWTRefreshExpire, err = getEnvDuration("JWT_REFRESH_EXPIRE", 168*time.Hour)
	if err != nil {
		return nil, err
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, EnvProduction)
}

// DSN builds the PostgreSQL connection string. SSL mode is configurable
// because "disable" is only acceptable for local development.
func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost,
		c.DBPort,
		c.DBUser,
		c.DBPass,
		c.DBName,
		c.DBSSLMode,
	)
}

func (c *Config) validate() error {
	if c.JWTSecret == "" {
		return fmt.Errorf(
			"JWT_SECRET is not set: copy .env.example to .env and generate one " +
				"with `openssl rand -base64 48`",
		)
	}

	if len(c.JWTSecret) < minJWTSecretLen {
		return fmt.Errorf(
			"JWT_SECRET is too short (%d chars, need at least %d)",
			len(c.JWTSecret),
			minJWTSecretLen,
		)
	}

	if c.IsProduction() && c.DBSSLMode == "disable" {
		return fmt.Errorf("DB_SSLMODE=disable is not allowed when APP_ENV=production")
	}

	return nil
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s is not a valid duration (got %q): %w", key, raw, err)
	}

	if d <= 0 {
		return 0, fmt.Errorf("%s must be positive (got %q)", key, raw)
	}

	return d, nil
}
