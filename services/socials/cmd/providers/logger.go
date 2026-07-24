package providers

import (
	"os"

	"socialScanner/internal/common"
	"socialScanner/socials/internal/config"

	"github.com/go-logr/zapr"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"github.com/vmihailenco/taskq/v4"
	"go.uber.org/fx"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type LoggerResults struct {
	fx.Out

	Logger *common.Logger
	Level  *zapcore.Level
}

func NewLog(lc fx.Lifecycle, cfg *config.TelegramServiceConfig) LoggerResults {
	zapConf := zap.NewProductionEncoderConfig()
	zapConf.EncodeTime = zapcore.ISO8601TimeEncoder
	var encoder zapcore.Encoder
	var defaultLogLevel zapcore.Level
	if cfg.Debug() {
		zapConf.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(zapConf)
		defaultLogLevel = zapcore.DebugLevel
	} else {
		encoder = zapcore.NewJSONEncoder(zapConf)
		defaultLogLevel = zapcore.InfoLevel
	}

	cores := []zapcore.Core{
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), defaultLogLevel),
	}
	core := zapcore.NewTee(cores...)

	zapLogger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))

	var options []otelzap.Option
	options = append(options, otelzap.WithMinLevel(defaultLogLevel))

	logger := &common.Logger{
		Logger: otelzap.New(zapLogger, options...),
	}
	zap.ReplaceGlobals(zapLogger)
	otelzap.ReplaceGlobals(logger.Logger)
	taskq.SetLogger(zapr.NewLogger(zapLogger))

	lc.Append(fx.StopHook(func() error {
		// Sync errors on stdout/stderr (e.g. "invalid argument") are expected; ignore them.
		_ = logger.Sync()
		return nil
	}))

	return LoggerResults{
		Logger: logger,
		Level:  &defaultLogLevel,
	}
}
