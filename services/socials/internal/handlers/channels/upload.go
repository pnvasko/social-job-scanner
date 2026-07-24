package channels

import (
	"net/http"
	"socialScanner/socials/internal/config"

	"github.com/acaloiaro/neoq/jobs"
	"github.com/segmentio/encoding/json"
	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

type uploadChannelsRequest struct {
	Channels []string `json:"channels"`
}

func (h *Handler) Upload(w http.ResponseWriter, req bunrouter.Request) error {
	ctx := req.Context()
	span := trace.SpanFromContext(ctx)
	defer span.End()
	h.logger.Ctx(ctx).Sugar().Infof("api.channels.Upload: %s", req.Method)

	var channelsReg uploadChannelsRequest
	if err := json.NewDecoder(req.Body).Decode(&channelsReg); err != nil {
		return h.logger.HttpError(w, req.Request, http.StatusInternalServerError, "error get channels request", err)
	}

	if _, err := h.queue.Enqueue(ctx, &jobs.Job{
		Queue: config.UploadChannelsQueueName,
		Payload: map[string]interface{}{
			"channels": channelsReg.Channels,
		},
	}); err != nil {
		h.logger.Ctx(ctx).Error("error failed enqueue channels update ", zap.Error(err))
	}

	return h.logger.HttpOk(w, req.Request, http.StatusOK, []string{})
}
