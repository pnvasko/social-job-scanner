package tools

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"os"
	"socialScanner/internal/common"
	"socialScanner/internal/service"
	"socialScanner/socials/cmd/providers"
	"socialScanner/socials/internal"
	"socialScanner/socials/internal/analyzer"
	"socialScanner/socials/internal/config"
	"socialScanner/socials/internal/estimator"
	"socialScanner/socials/internal/telegram"
	"strings"

	"github.com/urfave/cli/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
)

var EstimateChatsCommand = &cli.Command{
	Name:  "estimate-chats",
	Usage: "estimate telegram chats telegram service",
	Flags: []cli.Flag{
		&cli.PathFlag{
			Name:     "sources-file",
			Usage:    "path to a file containing Telegram channel sources",
			EnvVars:  []string{"TD_SOURCES_FILE"},
			Required: true,
		},
	},
	Action: func(c *cli.Context) error {
		ctx := c.Context
		sourcesFile := c.Path("sources-file")
		cfg, err := config.NewTelegramServiceConfig(ctx, config.GetTracerName(internal.TracerName), internal.Version())
		if err != nil {
			return err
		}

		sources, err := readSourceLines(sourcesFile)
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

						// the telegram client logs in asynchronously; the pipeline
						// waits for it internally before sending command work
						if err := estimator.UploadAndEstimate(ctx, lcfg, cmd, analyzerCmd, db, tr, log, sources); err != nil {
							span.RecordError(err)
							span.SetStatus(codes.Error, "work failed")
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

// readSourceLines reads raw source lines from the sources file. Blank lines,
// comments, and link resolution are handled downstream by the estimator.
func readSourceLines(sourcesFile string) ([]string, error) {
	f, err := os.Open(sourcesFile)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", sourcesFile, err)
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, strings.TrimSpace(scanner.Text()))
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", sourcesFile, err)
	}

	return lines, nil
}
