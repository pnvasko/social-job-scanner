package main

import (
	"context"
	"fmt"
	"os"
	"socialScanner/internal/common"
	"socialScanner/internal/service"
	"socialScanner/socials/cmd/providers"
	"socialScanner/socials/cmd/tools"
	"socialScanner/socials/internal"
	"socialScanner/socials/internal/config"

	"github.com/urfave/cli/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

// socialScanner
func main() {
	cls := &cli.App{
		Name:  "telegram-service",
		Usage: "telegram-service runs public rest api service",
		Commands: []*cli.Command{
			serveCommand,
			tools.EstimateMessagesCommand,
			tools.EstimateChatsCommand,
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
	Usage: "runs telegram service",
	Action: func(c *cli.Context) error {
		fmt.Println("telegram service")
		ctx := c.Context
		cfg, err := config.NewTelegramServiceConfig(ctx, config.GetTracerName(internal.TracerName), internal.Version())
		if err != nil {
			return err
		}

		tracer := otel.Tracer(internal.TracerName)
		var attributes []attribute.KeyValue
		attributes = append(attributes, service.ServiceKey.String("tools"))
		ctx, main := tracer.Start(ctx, config.GetTracerName("main"),
			trace.WithSpanKind(trace.SpanKindInternal),
			trace.WithAttributes(attributes...),
		)
		defer main.End()

		app := fx.New(
			fx.StartTimeout(internal.StartTimeout),
			fx.StopTimeout(internal.StopTimeout),

			fx.Supply(
				fx.Annotate(ctx, fx.As(new(context.Context))),
				fx.Annotate(tracer, fx.As(new(trace.Tracer))),
				cfg,
			),

			fx.Provide(providers.NewLog),
			fx.WithLogger(func(logger *common.Logger) fxevent.Logger {
				l := &fxevent.ZapLogger{Logger: logger.ZapLogger()}
				l.UseLogLevel(zap.DebugLevel)
				return l
			}),

			fx.Provide(providers.NewSqlite),
			fx.Provide(providers.NewTelegramCommandChannel),
			fx.Provide(providers.NewAnalyzerCommandChannel),
			fx.Provide(providers.NewQueue),

			fx.Invoke(providers.RunTelegramClient),
			fx.Invoke(providers.RunTelegramBot),
			fx.Invoke(providers.RunAnalyzer),
			fx.Invoke(providers.RunETL),
			fx.Invoke(providers.RunHTTPServer),
		)
		app.Run()
		if err := app.Err(); err != nil {
			main.RecordError(err)
			main.SetStatus(codes.Error, "start failed")
			return err
		}

		return nil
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
