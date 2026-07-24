package providers

import (
	"context"
	"database/sql"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/handlers"
	"socialScanner/socials/internal/telegram"

	"github.com/acaloiaro/neoq"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
)

func NewQueue(
	lc fx.Lifecycle,
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	telegramCmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) (neoq.Neoq, error) {
	queue, err := handlers.NewQueue(ctx, cfg, db, telegramCmd, analyzerCmd, tracer, logger)
	if err != nil {
		return nil, err
	}
	lc.Append(fx.StopHook(func() error {
		queue.Shutdown(ctx)
		return nil
	}))

	return queue, nil
}
