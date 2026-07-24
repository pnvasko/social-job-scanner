package prescreen

import (
	"encoding/json"
	"net/http"
	"socialScanner/internal/models"

	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
)

var allowedStatuses = map[string]bool{
	"incoming": true,
	"review":   true,
	"pending":  true,
	"approved": true,
	"rejected": true,
	"closed":   true,
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

// UpdateStatus sets message_estimates.status for the given message id.
func (h *Handler) UpdateStatus(w http.ResponseWriter, req bunrouter.Request) error {
	ctx := req.Context()
	span := trace.SpanFromContext(ctx)
	defer span.End()

	id := req.Param("id")
	if id == "" {
		return h.logger.HttpError(w, req.Request, http.StatusBadRequest, "missing message id", nil)
	}

	var body updateStatusRequest
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		return h.logger.HttpError(w, req.Request, http.StatusBadRequest, "invalid request body", err)
	}
	if !models.IsStatusAllowed(body.Status) {
		return h.logger.HttpError(w, req.Request, http.StatusBadRequest, "invalid status", nil)
	}

	res, err := h.db.ExecContext(ctx,
		`UPDATE message_estimates SET status = ? WHERE message_id = ?`,
		body.Status, id,
	)
	if err != nil {
		return h.logger.HttpError(w, req.Request, http.StatusInternalServerError, "failed to update status", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return h.logger.HttpError(w, req.Request, http.StatusNotFound, "message estimate not found", nil)
	}

	return h.logger.HttpOk(w, req.Request, http.StatusOK, map[string]string{"id": id, "status": body.Status})
}
