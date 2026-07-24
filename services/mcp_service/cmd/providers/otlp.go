package providers

import (
	"context"
	"time"

	"socialScanner/internal/common"
	"socialScanner/internal/service"
	"socialScanner/mcp_service/internal/config"

	"github.com/uptrace/uptrace-go/uptrace"
	"go.opentelemetry.io/contrib/propagators/aws/xray"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// OTLP is a marker produced once OpenTelemetry has been configured. Constructors
// that touch the global tracer/meter provider (e.g. NewTracer) depend on it so
// fx builds them after the SDK is installed, not before.
type OTLP struct{}

// NewOTLP configures OpenTelemetry during the build phase so the global provider
// is installed before any tracer/meter is created, and flushes/shuts it down on
// app stop.
func NewOTLP(lc fx.Lifecycle, cfg *config.MCPServiceConfig, logger *common.Logger) OTLP {
	var options []uptrace.Option
	options = append(options, uptrace.WithDSN(cfg.OtlpDsn()))
	options = append(options, uptrace.WithTracingEnabled(true))
	options = append(options, uptrace.WithLoggingEnabled(true))
	options = append(options, uptrace.WithServiceName(cfg.ServiceName()),
		uptrace.WithDeploymentEnvironment(cfg.Environment()),
		uptrace.WithServiceVersion(cfg.Version()),
	)
	uptrace.ConfigureOpentelemetry(options...)
	otel.SetTextMapPropagator(xray.Propagator{})

	lc.Append(fx.StopHook(func(ctx context.Context) error {
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := uptrace.ForceFlush(shutdownCtx); err != nil {
			logger.Ctx(shutdownCtx).Error("failed to force uptrace flush", zap.Error(err))
		}

		if err := uptrace.Shutdown(shutdownCtx); err != nil {
			logger.Ctx(shutdownCtx).Error("failed to uptrace shutdown", zap.Error(err))
		}
		return nil
	}))

	return OTLP{}
}

// NewTracer creates the application tracer. It depends on OTLP so the global
// provider is already configured by the time the tracer (and root span) exist.
func NewTracer(lc fx.Lifecycle, _ OTLP) trace.Tracer {
	tracer := otel.Tracer(config.GetTracerName(""))

	var attributes []attribute.KeyValue
	attributes = append(attributes, service.ServiceKey.String("mcp"))

	_, main := tracer.Start(context.Background(), config.GetTracerName("main"),
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(attributes...),
	)

	lc.Append(fx.StopHook(func() {
		main.End()
	}))

	return tracer
}

// NewMeter depends on OTLP so the global meter provider is configured first.
func NewMeter(_ OTLP) metric.Meter {
	return otel.Meter("api.public")
}
