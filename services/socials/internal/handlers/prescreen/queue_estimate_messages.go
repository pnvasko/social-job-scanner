package prescreen

import (
	"context"
	"database/sql"

	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/etl"
	"socialScanner/socials/internal/handlers/queuejob"

	"github.com/acaloiaro/neoq/handler"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

func NewEstimateMessagesHandler(
	_ context.Context,
	queue string,
	cfg *config.TelegramServiceConfig,
	analyzerCmd chan *analyzer.Command,
	db *sql.DB,
	tracer trace.Tracer,
	logger *common.Logger,
) (handler.Handler, error) {
	return handler.New(queue, func(ctx context.Context) error {
		ctx, span, _, err := queuejob.Begin(ctx, tracer, logger, "http.queue.estimateMessages")
		defer span.End()
		if err != nil {
			return err
		}

		// The job carries no meaningful payload: both passes work off whatever
		// is still unestimated, so the enqueue is only a trigger.
		if err := etl.BulkEstimateMessages(ctx, cfg, db, analyzerCmd, tracer, logger); err != nil {
			logger.Ctx(ctx).Error("etl estimate messages failed", zap.Error(err))
			return err
		}

		if err := etl.BulkFinallyMessages(ctx, cfg, db, analyzerCmd, tracer, logger); err != nil {
			logger.Ctx(ctx).Error("etl finally estimate messages failed", zap.Error(err))
			return err
		}

		return nil
	}), nil
}
