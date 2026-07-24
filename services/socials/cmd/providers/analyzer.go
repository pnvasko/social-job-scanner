package providers

import (
	"context"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"

	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func NewAnalyzerCommandChannel() chan *analyzer.Command {
	return make(chan *analyzer.Command, 16)
}

func RunAnalyzer(
	lc fx.Lifecycle,
	shutdown fx.Shutdowner,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	cmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) error {
	a, err := analyzer.NewAnalyzer(ctx, cfg, cmd, tracer, logger)
	if err != nil {
		return err
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := a.Run(); err != nil {
					logger.Error("analyzer start failed", zap.Error(err))
					if sErr := shutdown.Shutdown(); sErr != nil {
						logger.Error("failed to trigger app shutdown", zap.Error(sErr))
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return a.Shutdown(ctx)
		},
	})

	return nil
}
