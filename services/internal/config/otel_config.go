package config

import (
	"fmt"

	"socialScanner/internal/common"

	"github.com/knadh/koanf/v2"
	"github.com/pkg/errors"
)

type OpenTelemetryConfig struct {
	config       *Config
	listenPrefix string

	Dsn                  string `json:"dsn"`
	Endpoint             string `json:"endpoint"`
	TracerName           string `json:"tracer_name"`
	ServiceName          string `json:"service_name"`
	ServiceVersion       string `json:"service_version"`
	TimeoutSpan          int    `json:"timeout_span"`   // Second
	TimeoutMetric        int    `json:"timeout_metric"` // Second
	TimeoutLogger        int    `json:"timeout_logger"` // Second
	ExportTimeout        int    `json:"export_timeout"` // Second
	ExportBatchSize      int    `json:"export_batch_size"`
	MaxQueueSize         int    `json:"max_queue_size"`
	MaxConcurrentExports int    `json:"max_concurrent_exports"`
}

func (otc *OpenTelemetryConfig) Koanf() *koanf.Koanf {
	return otc.config.Koanf
}

func (otc *OpenTelemetryConfig) loadOpenTelemetryConfig() error {
	fkOtlpDsn := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpDsn)
	if otc.Koanf().Exists(fkOtlpDsn) {
		otc.Dsn = otc.Koanf().String(fkOtlpDsn)
	}

	fkOtlpEndpoint := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpEndpoint)
	if otc.Koanf().Exists(fkOtlpEndpoint) {
		otc.Endpoint = otc.Koanf().String(fkOtlpEndpoint)
	}

	fkOtlpTracerName := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpTracerName)
	if otc.Koanf().Exists(fkOtlpTracerName) {
		otc.TracerName = otc.Koanf().String(fkOtlpTracerName)
	}

	fkOtlpServiceName := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpServiceName)
	if otc.Koanf().Exists(fkOtlpServiceName) {
		otc.ServiceName = otc.Koanf().String(fkOtlpServiceName)
	}

	fkOtlpServiceVersion := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpServiceVersion)
	if otc.Koanf().Exists(fkOtlpServiceVersion) {
		otc.ServiceVersion = otc.Koanf().String(fkOtlpServiceVersion)
	}

	fkOtlpTimeoutSpan := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpTimeoutSpan)
	if otc.Koanf().Exists(fkOtlpTimeoutSpan) {
		otc.TimeoutSpan = otc.Koanf().Int(fkOtlpTimeoutSpan)
	}

	fkOtlpTimeoutMetric := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpTimeoutMetric)
	if otc.Koanf().Exists(fkOtlpTimeoutMetric) {
		otc.TimeoutMetric = otc.Koanf().Int(fkOtlpTimeoutMetric)
	}

	fkOtlpTimeoutLogger := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpTimeoutLogger)
	if otc.Koanf().Exists(fkOtlpTimeoutLogger) {
		otc.TimeoutLogger = otc.Koanf().Int(fkOtlpTimeoutLogger)
	}

	fkOtlpExportTimeout := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpExportTimeout)
	if otc.Koanf().Exists(fkOtlpExportTimeout) {
		otc.ExportTimeout = otc.Koanf().Int(fkOtlpExportTimeout)
	}

	fkOtlpExportBatchSizet := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpExportBatchSize)
	if otc.Koanf().Exists(fkOtlpExportBatchSizet) {
		otc.ExportBatchSize = otc.Koanf().Int(fkOtlpExportBatchSizet)
	}

	fkOtlpMaxQueueSize := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpMaxQueueSize)
	if otc.Koanf().Exists(fkOtlpMaxQueueSize) {
		otc.MaxQueueSize = otc.Koanf().Int(fkOtlpMaxQueueSize)
	}

	fkOtlpMaxConcurrentExports := fmt.Sprintf("%s.%s", otc.listenPrefix, OtlpMaxConcurrentExports)
	if otc.Koanf().Exists(fkOtlpMaxConcurrentExports) {
		otc.MaxConcurrentExports = otc.Koanf().Int(fkOtlpMaxConcurrentExports)
	}

	return nil
}

func (otc *OpenTelemetryConfig) validateOpenTelemetryConfig() error {

	var res []error

	if len(otc.Dsn) == 0 {
		res = append(res, fmt.Errorf("OpenTelemetry DSN is empty"))
	}

	if len(res) > 0 {
		return errors.WithStack(fmt.Errorf("%s", common.GetCompositeError(common.ConfigValidateMessage, res)))
	}

	return nil
}

func defaultOpenTelemetryConfig() *OpenTelemetryConfig {
	otc := &OpenTelemetryConfig{}

	otc.Endpoint = defaultOpenTelemetryConfigValues[OtlpEndpoint].(string)
	otc.TracerName = defaultOpenTelemetryConfigValues[OtlpTracerName].(string)
	otc.ServiceName = defaultOpenTelemetryConfigValues[OtlpServiceName].(string)
	otc.ServiceVersion = defaultOpenTelemetryConfigValues[OtlpServiceVersion].(string)
	otc.TimeoutSpan = defaultOpenTelemetryConfigValues[OtlpTimeoutSpan].(int)
	otc.TimeoutMetric = defaultOpenTelemetryConfigValues[OtlpTimeoutMetric].(int)
	otc.TimeoutLogger = defaultOpenTelemetryConfigValues[OtlpTimeoutLogger].(int)
	otc.ExportTimeout = defaultOpenTelemetryConfigValues[OtlpExportTimeout].(int)
	otc.ExportBatchSize = defaultOpenTelemetryConfigValues[OtlpExportBatchSize].(int)
	otc.MaxQueueSize = defaultOpenTelemetryConfigValues[OtlpMaxQueueSize].(int)
	otc.MaxConcurrentExports = defaultOpenTelemetryConfigValues[OtlpMaxConcurrentExports].(int)

	return otc
}

func NewOpenTelemetryConfig(prefix string, cfg *Config) (*OpenTelemetryConfig, error) {
	otc := defaultOpenTelemetryConfig()
	otc.config = cfg
	otc.listenPrefix = prefix

	if err := otc.loadOpenTelemetryConfig(); err != nil {
		return nil, err
	}

	if err := otc.validateOpenTelemetryConfig(); err != nil {
		return nil, err
	}

	return otc, nil
}
