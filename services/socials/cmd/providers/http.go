package providers

import (
	"context"
	"database/sql"
	"net"
	"net/http"
	"socialScanner/internal/common"
	"socialScanner/socials/internal"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/handlers"
	"socialScanner/socials/internal/telegram"

	"github.com/acaloiaro/neoq"
	"github.com/pkg/errors"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

func RunHTTPServer(
	lc fx.Lifecycle,
	shutdown fx.Shutdowner,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	queue neoq.Neoq,
	telegramCmd chan *telegram.ActionCommand,
	logger *common.Logger,
) error {
	router, err := handlers.InitRouterGroup(ctx, db, queue, telegramCmd, logger)
	if err != nil {
		return err
	}

	httpServer := &http.Server{
		Handler: otelhttp.NewHandler(router, internal.TracerName), // no h2c wrapper
	}
	httpServer.Protocols = new(http.Protocols)
	httpServer.Protocols.SetHTTP1(true)            // keep HTTP/1.1
	httpServer.Protocols.SetUnencryptedHTTP2(true) // h2c

	listen, err := net.Listen("tcp", cfg.ListenHTTPAddress())
	if err != nil {
		return err
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			logger.Info("starting profitability server",
				zap.String("name", internal.AppName),
				zap.String("version", internal.Version()),
				zap.String("addr", cfg.ListenHTTPAddress()),
			)
			go func() {
				if err := httpServer.Serve(listen); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("http server failed", zap.Error(err))
					if sErr := shutdown.Shutdown(); sErr != nil {
						logger.Error("failed to trigger app shutdown", zap.Error(sErr))
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Ctx(ctx).Debug("shutdown HTTP server")

			if err := httpServer.Shutdown(ctx); err != nil {
				logger.Error("failed shutdown http server", zap.Error(err))
			}
			return nil
		},
	})

	return nil
}
