package main

import (
	"context"
	"fmt"
	"os"
	"socialScanner/internal/common"

	"socialScanner/mcp_service/cmd/providers"
	"socialScanner/mcp_service/internal"
	"socialScanner/mcp_service/internal/config"
	"socialScanner/mcp_service/internal/tools"

	"github.com/urfave/cli/v2"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

// socialScanner
func main() {
	cls := &cli.App{
		Name:  "mcp-service",
		Usage: "mcp-service runs public rest api service",
		Commands: []*cli.Command{
			serveCommand,
			versionCommand,
		},
		Before: func(ctx *cli.Context) (err error) {
			return nil
		},
		After: func(ctx *cli.Context) error {
			return nil
		},
	}

	if err := cls.Run(os.Args); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

var serveCommand = &cli.Command{
	Name:  "serve",
	Usage: "runs MCP service",
	Action: func(c *cli.Context) error {
		fmt.Println("MCP service")
		ctx := c.Context
		cfg, err := config.NewMCPServiceConfig(ctx, config.GetTracerName("api.rest.public"), internal.Version())
		if err != nil {
			return err
		}

		app := fx.New(
			fx.StartTimeout(internal.StartTimeout),
			fx.StopTimeout(internal.StopTimeout),

			fx.Supply(
				fx.Annotate(
					ctx,
					fx.As(new(context.Context)),
				),
				cfg,
			),

			fx.Provide(providers.NewLog),
			fx.Provide(providers.NewOTLP),

			fx.WithLogger(func(logger *common.Logger) fxevent.Logger {
				l := &fxevent.ZapLogger{Logger: logger.ZapLogger()}
				l.UseLogLevel(zap.DebugLevel)
				return l
			}),
			fx.Provide(
				providers.NewTracer,
				providers.NewMeter,
				providers.NewRemoteChrome,
				providers.NewBrowserSessions,
				providers.NewMcpServer,
			),
			tools.Module,
			// Force OTLP to be configured eagerly (its consumers are lazy).
			fx.Invoke(func(providers.OTLP) {}),
			fx.Invoke(providers.RunHTTPServer),
		)
		app.Run()
		return app.Err()
	},
}

var versionCommand = &cli.Command{
	Name:  "version",
	Usage: "print rest api service version",
	Action: func(c *cli.Context) error {
		fmt.Println(internal.Version())
		return nil
	},
}
