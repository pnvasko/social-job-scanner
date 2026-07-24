package prescreen

import (
	"database/sql"

	"socialScanner/internal/common"

	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
)

type Handler struct {
	db     *sql.DB
	tracer trace.Tracer
	logger *common.Logger
}

func NewHandler(rootPath string, group *bunrouter.Group, db *sql.DB, logger *common.Logger) error {
	h := &Handler{
		db:     db,
		logger: logger,
	}

	group.WithGroup(rootPath, func(prescreenGroup *bunrouter.Group) {
		prescreenGroup.GET("", h.List)
		prescreenGroup.PATCH("/:id/status", h.UpdateStatus)
	})

	return nil
}
