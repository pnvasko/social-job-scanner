package providers

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/config"
	"time"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

const dbFileName = "jobs.db"

func NewSqlite(
	lc fx.Lifecycle,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	tracer trace.Tracer,
	logger *common.Logger,
) (*sql.DB, error) {
	dbPath := filepath.Join(cfg.DataPath, dbFileName)

	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("error create new sqlite db %w", err)
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(4)
	db.SetConnMaxLifetime(time.Hour)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	lc.Append(fx.StopHook(func() error {
		if err := db.Close(); err != nil {
			logger.Ctx(ctx).Error("failed shutdown sqlite", zap.Error(err))
		}
		return nil
	}))

	return db, nil
}
