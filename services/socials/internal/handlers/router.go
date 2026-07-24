package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"socialScanner/internal/common"
	"socialScanner/internal/service"
	"socialScanner/socials/internal"
	"socialScanner/socials/internal/handlers/channels"
	"socialScanner/socials/internal/handlers/prescreen"
	"socialScanner/socials/internal/telegram"

	"github.com/acaloiaro/neoq"
	"github.com/uptrace/bunrouter"
	"github.com/uptrace/bunrouter/extra/bunrouterotel"
)

func InitRouterGroup(
	ctx context.Context,
	db *sql.DB,
	queue neoq.Neoq,
	telegramCmd chan *telegram.ActionCommand,
	logger *common.Logger,
	opts ...bunrouter.Option,
) (*bunrouter.Router, error) {
	opts = append(opts,
		bunrouter.WithMiddleware(service.HttpErrorHandler),
		bunrouter.WithNotFoundHandler(service.NotFoundHandler),
		bunrouter.WithMethodNotAllowedHandler(service.MethodNotAllowedHandler),
		bunrouter.WithMiddleware(bunrouterotel.NewMiddleware(
			bunrouterotel.WithClientIP(),
		)),
	)
	router := bunrouter.New(opts...)
	router.GET(fmt.Sprintf("%s%s", internal.ApiPathPrefix, internal.ApiHealthCheckPath), service.HealthHandler)
	router.HEAD(fmt.Sprintf("%s%s", internal.ApiPathPrefix, internal.ApiHealthCheckPath), service.HealthHandler)
	routerGroup := router.NewGroup("")

	apiGroup := routerGroup.NewGroup(internal.ApiPathPrefix)

	if err := prescreen.NewHandler("/prescreen", apiGroup, db, logger); err != nil {
		return nil, err
	}
	if err := channels.NewHandler(ctx, "/channels", apiGroup, db, queue, logger); err != nil {
		return nil, err
	}

	return router, nil
}
