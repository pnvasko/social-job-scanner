package config

var defaultOpenTelemetryConfigValues = map[string]interface{}{
	OtlpTracerName:           "iqdispatch-go",
	OtlpEndpoint:             "otlp.uptrace.dev",
	OtlpServiceName:          "iqdispatch-service",
	OtlpServiceVersion:       "latest",
	OtlpTimeoutSpan:          5,  // Second
	OtlpTimeoutMetric:        10, // Second
	OtlpTimeoutLogger:        5,  // Second
	OtlpExportTimeout:        5,  // Second
	OtlpExportBatchSize:      10000,
	OtlpMaxQueueSize:         10000,
	OtlpMaxConcurrentExports: 2,
}
