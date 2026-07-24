package channels

import (
	"context"
	"database/sql"

	"socialScanner/internal/common"

	"github.com/acaloiaro/neoq"
	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
)

type Handler struct {
	db     *sql.DB
	queue  neoq.Neoq
	tracer trace.Tracer
	logger *common.Logger
}

func NewHandler(ctx context.Context, rootPath string, group *bunrouter.Group, db *sql.DB, queue neoq.Neoq, logger *common.Logger) error {
	h := &Handler{
		db:     db,
		queue:  queue,
		logger: logger,
	}

	group.WithGroup(rootPath, func(channelsGroup *bunrouter.Group) {
		channelsGroup.GET("", h.List)
		channelsGroup.PUT("", h.Upload)
	})

	return nil
}
