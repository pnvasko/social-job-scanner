package providers

import (
	"context"
	"errors"
	"net"
	"net/http"

	"socialScanner/internal/common"
	"socialScanner/mcp_service/internal"
	"socialScanner/mcp_service/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"
)

func RunHTTPServer(lc fx.Lifecycle, shutdowner fx.Shutdowner, mcpServer *mcp.Server, cfg *config.MCPServiceConfig, logger *common.Logger) error {
	var handler http.Handler = mcp.NewStreamableHTTPHandler(func(r *http.Request) *mcp.Server {
		return mcpServer
	}, nil)

	h2s := &http2.Server{}
	h2cHandler := h2c.NewHandler(otelhttp.NewHandler(handler, "mcp.tool"), h2s)
	httpServer := &http.Server{
		Handler:           h2cHandler,
		ReadTimeout:       cfg.ListenHTTPReadTimeout(),
		WriteTimeout:      cfg.ListenHTTPWriteTimeout(),
		ReadHeaderTimeout: cfg.ListenHTTPReadHeaderTimeout(),
	}

	listen, err := net.Listen("tcp", cfg.ListenHTTPAddress())
	if err != nil {
		return err
	}

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			logger.Info("starting MCP server",
				zap.String("name", internal.AppName),
				zap.String("version", internal.Version()),
				zap.String("addr", cfg.Http.Addr()),
				zap.Bool("debug", cfg.Debug()),
			)
			go func() {
				if err := httpServer.Serve(listen); err != nil && !errors.Is(err, http.ErrServerClosed) {
					logger.Error("http server failed", zap.Error(err))
					if sErr := shutdowner.Shutdown(); sErr != nil {
						logger.Error("failed to trigger app shutdown", zap.Error(sErr))
					}
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Ctx(ctx).Debug("shutdown HTTP server")
			return httpServer.Shutdown(ctx)
		},
	})

	return nil
}
