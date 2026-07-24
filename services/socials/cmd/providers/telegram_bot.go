package providers

import (
	"context"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/telegram"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func RunTelegramBot(
	lc fx.Lifecycle,
	shutdown fx.Shutdowner,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	cmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	b, err := telegram.NewBot(ctx, cfg, cmd, analyzerCmd, tracer, logger)
	if err != nil {
		return err
	}
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := b.Run(); err != nil {
					logger.Error("telegram bot failed", zap.Error(err))
					if sErr := shutdown.Shutdown(); sErr != nil {
						logger.Error("failed to trigger app shutdown", zap.Error(sErr))
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return b.Shutdown(ctx)
		},
	})

	return nil
}
