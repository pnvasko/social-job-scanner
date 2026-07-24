package providers

import (
	"context"
	"database/sql"

	"socialScanner/internal/common"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/telegram"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func NewTelegramCommandChannel() chan *telegram.ActionCommand {
	return make(chan *telegram.ActionCommand, 16)
}

func RunTelegramClient(
	lc fx.Lifecycle,
	shutdown fx.Shutdowner,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	cmd chan *telegram.ActionCommand,
	db *sql.DB,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	cli, err := telegram.NewClient(ctx, cfg, cmd, db, tracer, logger)
	if err != nil {
		return err
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := cli.Run(); err != nil {
					logger.Error("telegram client failed", zap.Error(err))
					if sErr := shutdown.Shutdown(); sErr != nil {
						logger.Error("failed to trigger app shutdown", zap.Error(sErr))
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return cli.Shutdown(ctx)
		},
	})

	return nil
}
