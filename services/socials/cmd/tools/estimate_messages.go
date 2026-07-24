package tools

import (
	"context"
	"database/sql"
	"socialScanner/internal/common"
	"socialScanner/internal/service"
	"socialScanner/socials/cmd/providers"
	"socialScanner/socials/internal"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/etl"
	"socialScanner/socials/internal/telegram"
	"time"

	"github.com/urfave/cli/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

var EstimateMessagesCommand = &cli.Command{
	Name:  "estimate-messages",
	Usage: "estimate telegram chats telegram service",
	Action: func(c *cli.Context) error {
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
			fx.Invoke(providers.RunTelegramClient),
			fx.Invoke(providers.RunAnalyzer),

			fx.Invoke(func(lc fx.Lifecycle, lcfg *config.TelegramServiceConfig, cmd chan *telegram.ActionCommand, analyzerCmd chan *analyzer.Command, db *sql.DB, tr trace.Tracer, log *common.Logger) error {
				lc.Append(fx.Hook{
					OnStart: func(hookCtx context.Context) error { // carries main + StartTimeout
						ctx, span := tr.Start(hookCtx, "channels.run")
						defer span.End()
						log.Ctx(ctx).Info("Invoke.OnStart")
						time.Sleep(2 * time.Second)
						if err := etl.BulkFinallyMessages(ctx, lcfg, db, analyzerCmd, tr, log); err != nil {
							return err
						}
						return nil
					},
				})
				return nil
			}),
		)

		if err := app.Start(ctx); err != nil {
			main.RecordError(err)
			main.SetStatus(codes.Error, "start failed")
			return err
		}
		if err := app.Stop(ctx); err != nil {
			main.RecordError(err)
			main.SetStatus(codes.Error, "stop failed")
			return err
		}
		return nil
	},
}
