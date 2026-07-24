package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/handlers/channels"
	"socialScanner/socials/internal/handlers/prescreen"
	"socialScanner/socials/internal/telegram"
	"time"

	"github.com/acaloiaro/neoq"
	"github.com/acaloiaro/neoq/backends/memory"
	"github.com/acaloiaro/neoq/handler"
	"go.opentelemetry.io/otel/trace"
)

// queueOptions are shared by every handler on this queue.
//
// Concurrency(1) makes the queue itself the FIFO gate for API-originated work:
// several requests enqueue, but only one job runs at a time. neoq's default is
// 50 workers per queue, which would run 50 uploads in parallel — defeating the
// per-job FLOOD_WAIT spacing on telegram peer resolves and having every job
// compete for the single-slot analyzer.
//
// JobTimeout bounds a full pipeline run (peer resolves, backfill, llm passes),
// which is minutes-to-hours rather than request-sized.
var queueOptions = []handler.Option{
	handler.Concurrency(1),
	handler.JobTimeout(2 * time.Hour),
}

func NewQueue(
	ctx context.Context,
	cfg *config.TelegramServiceConfig,
	db *sql.DB,
	telegramCmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	tracer trace.Tracer,
	logger *common.Logger,
) (neoq.Neoq, error) {
	queueLogger := &common.NeoqQueueLogger{Logger: logger}
	queue, err := neoq.New(ctx, neoq.WithBackend(memory.Backend))
	if err != nil {
		return nil, err
	}
	queue.SetLogger(queueLogger)
	uH, err := channels.NewUploadChannelsHandler(ctx, config.UploadChannelsQueueName, cfg, telegramCmd, analyzerCmd, db, queue, tracer, logger)
	if err != nil {
		return nil, err
	}

	uH.WithOptions(queueOptions...)
	err = queue.Start(ctx, uH)
	if err != nil {
		return nil, fmt.Errorf("error listening to queue upload channels handler [%s]", err.Error())
	}

	mH, err := prescreen.NewEstimateMessagesHandler(ctx, config.EstimateMessagesQueueName, cfg, analyzerCmd, db, tracer, logger)
	if err != nil {
		return nil, err
	}
	mH.WithOptions(queueOptions...)
	err = queue.Start(ctx, mH)
	if err != nil {
		return nil, fmt.Errorf("error listening to estimate messages handler [%s]", err.Error())
	}

	return queue, nil
}
