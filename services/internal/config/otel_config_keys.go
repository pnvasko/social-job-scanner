package config

const (
	OtlpDsn                  Key = "otlp.dsn"
	OtlpEndpoint             Key = "otlp.endpoint"
	OtlpTracerName           Key = "otlp.tracer.name"
	OtlpServiceName          Key = "otlp.service.name"
	OtlpServiceVersion       Key = "otlp.service.version"
	OtlpTimeoutSpan          Key = "otlp.timeout.span"
	OtlpTimeoutMetric        Key = "otlp.timeout.metric"
	OtlpTimeoutLogger        Key = "otlp.timeout.logger"
	OtlpExportTimeout        Key = "otlp.export.timeout"
	OtlpExportBatchSize      Key = "otlp.export.batch.size"
	OtlpMaxQueueSize         Key = "otlp.max.queue.size"
	OtlpMaxConcurrentExports Key = "otlp.max.concurrent.exports"
)
