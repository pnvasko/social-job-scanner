package channels

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"socialScanner/internal/common"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/estimator"
	"socialScanner/socials/internal/handlers/queuejob"
	"socialScanner/socials/internal/telegram"

	"github.com/acaloiaro/neoq"
	"github.com/acaloiaro/neoq/handler"
	"github.com/acaloiaro/neoq/jobs"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

func NewUploadChannelsHandler(
	_ context.Context,
	queue string,
	cfg *config.TelegramServiceConfig,
	telegramCmd chan *telegram.ActionCommand,
	analyzerCmd chan *analyzer.Command,
	db *sql.DB,
	queueSrv neoq.Neoq,
	tracer trace.Tracer,
	logger *common.Logger,
) (handler.Handler, error) {
	return handler.New(queue, func(ctx context.Context) error {
		ctx, span, job, err := queuejob.Begin(ctx, tracer, logger, "http.queue.uploadChannels")
		defer span.End()
		if err != nil {
			return err
		}

		channels := payloadChannels(job.Payload["channels"])
		if len(channels) == 0 {
			logger.Ctx(ctx).Error("queue uploadChannels handler event is missing", zap.String("payload", fmt.Sprintf("%v", job.Payload)))
			return nil
		}

		if err = estimator.UploadAndEstimate(ctx, cfg, telegramCmd, analyzerCmd, db, tracer, logger, channels); err != nil {
			logger.Ctx(ctx).Error("uploadChannels estimate failed", zap.Error(err))
			return err
		}

		// requested_at keeps the fingerprint unique. neoq deduplicates on
		// md5(queue + payload) and only clears the fingerprint once the job
		// finishes, so a constant payload would silently drop this enqueue
		// whenever an estimate run is still in flight — and that running job
		// already took its snapshot of un-estimated rows, so the messages just
		// uploaded would never be estimated.
		jobID, err := queueSrv.Enqueue(ctx, &jobs.Job{
			Queue: config.EstimateMessagesQueueName,
			Payload: map[string]interface{}{
				"requested_at": time.Now().UnixNano(),
			},
		})
		switch {
		case err != nil:
			logger.Ctx(ctx).Error("failed api upload channels estimate messages processing", zap.Error(err))
		case jobID == jobs.DuplicateJobID:
			logger.Ctx(ctx).Warn("estimate messages job deduplicated, messages may stay unestimated")
		default:
			logger.Ctx(ctx).Debug("enqueued estimate messages job", zap.String("jobId", jobID))
		}

		return nil
	}), nil
}

// payloadChannels reads the "channels" payload entry. The in-memory backend
// preserves the original []string, but a JSON-backed backend hands it back as
// []any, so accept both shapes.
func payloadChannels(v any) []string {
	switch t := v.(type) {
	case []string:
		return t
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		return nil
	}
}
