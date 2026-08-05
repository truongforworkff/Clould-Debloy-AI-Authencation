package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"auth-service/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	connectMaxAttempts = 10
	connectRetryDelay  = 2 * time.Second

	maxOpenConns    = 25
	maxIdleConns    = 5
	connMaxLifetime = time.Hour
	connMaxIdleTime = 10 * time.Minute
)

// Connect opens the pool and blocks until the database answers a ping or the
// context is cancelled. Compose already gates startup on the postgres
// healthcheck, but a database can also restart underneath a running app —
// retrying here means the process survives that instead of crash-looping.
func Connect(ctx context.Context, cfg *config.Config) (*gorm.DB, error) {
	logLevel := gormlogger.Warn
	if cfg.IsProduction() {
		logLevel = gormlogger.Error
	}

	gormCfg := &gorm.Config{
		// Silent while connecting: gorm would otherwise log a stack-traced
		// error on every retry, duplicating the one-line message below. The
		// real logger is installed once the connection succeeds.
		Logger:                 gormlogger.Discard,
		SkipDefaultTransaction: true,
		// Maps driver-specific errors onto gorm sentinels such as
		// ErrDuplicatedKey, so the service layer can use errors.Is.
		TranslateError: true,
	}

	var lastErr error

	for attempt := 1; attempt <= connectMaxAttempts; attempt++ {
		db, err := gorm.Open(postgres.Open(cfg.DSN()), gormCfg)
		if err == nil {
			if err = configurePool(ctx, db); err == nil {
				db.Logger = gormlogger.Default.LogMode(logLevel)
				log.Printf("postgres connected (%s:%s/%s)", cfg.DBHost, cfg.DBPort, cfg.DBName)
				return db, nil
			}
		}

		lastErr = err
		log.Printf("postgres not ready (attempt %d/%d): %v", attempt, connectMaxAttempts, err)

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("cancelled while connecting to postgres: %w", ctx.Err())
		case <-time.After(connectRetryDelay):
		}
	}

	return nil, fmt.Errorf(
		"could not connect to postgres after %d attempts: %w",
		connectMaxAttempts,
		lastErr,
	)
}

func configurePool(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxLifetime(connMaxLifetime)
	sqlDB.SetConnMaxIdleTime(connMaxIdleTime)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return sqlDB.PingContext(pingCtx)
}

// Close releases the underlying pool. Safe to call on a nil-free *gorm.DB.
func Close(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// Ping is used by the readiness endpoint to report real dependency health.
func Ping(ctx context.Context, db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}
