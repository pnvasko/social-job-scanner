// Package queuejob holds the preamble shared by the neoq queue handlers, so a
// new handler cannot drift on span naming, context detachment, or retry
// reporting.
package queuejob

import (
	"context"
	"fmt"

	"socialScanner/internal/common"

	"github.com/acaloiaro/neoq/jobs"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// retryWarnThreshold is the retry count from which a job is worth warning
// about: by then the failure is not a one-off.
const retryWarnThreshold = 3

// Begin starts a queue handler invocation. It opens a span named after the
// handler and returns the job carried on the context.
//
// The worker cancels the handler context as soon as the handler returns, but
// these jobs drive long pipelines (telegram resolves, backfill, llm passes)
// that must outlive a single request, so the returned context is detached from
// that cancellation and bounded by the handler's JobTimeout instead.
//
// The span is always non-nil, so callers can defer span.End() before checking
// the error.
func Begin(
	ctx context.Context,
	tracer trace.Tracer,
	logger *common.Logger,
	name string,
) (context.Context, trace.Span, *jobs.Job, error) {
	ctx, span := tracer.Start(context.WithoutCancel(ctx), name)

	job, err := jobs.FromContext(ctx)
	if err != nil {
		return ctx, span, nil, fmt.Errorf("%s: get job from context: %w", name, err)
	}

	if job.Retries >= retryWarnThreshold {
		logger.Ctx(ctx).Warn("queue job retried",
			zap.String("handler", name),
			zap.Int("retries", job.Retries),
		)
	}

	return ctx, span, job, nil
}
