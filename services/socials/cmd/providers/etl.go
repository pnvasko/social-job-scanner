package providers

import (
	"context"
	"database/sql"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/etl"
	"socialScanner/socials/internal/telegram"

	"github.com/acaloiaro/neoq"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func RunETL(
	lc fx.Lifecycle,
	shutdown fx.Shutdowner,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	queue neoq.Neoq,
	telegramCmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	etlSrv, err := etl.NewService(ctx, cfg, db, queue, telegramCmd, analyzerCmd, tracer, logger)
	if err != nil {
		return err
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := etlSrv.Run(); err != nil {
					logger.Error("telegram client failed", zap.Error(err))
					if sErr := shutdown.Shutdown(); sErr != nil {
						logger.Error("failed to trigger app shutdown", zap.Error(sErr))
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return etlSrv.Shutdown(ctx)
		},
	})

	return nil
}
