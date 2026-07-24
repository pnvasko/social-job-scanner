package common

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/segmentio/encoding/json"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/exp/slog"
)

type Loggers interface {
	Ctx(context.Context) otelzap.LoggerWithCtx
}

type NeoqQueueLogger struct {
	ctx context.Context
	*Logger
}

func (log *NeoqQueueLogger) Error(msg string, args ...any) {
	var fields []zapcore.Field
	for _, arg := range args {
		sl, ok := arg.(slog.Attr)
		if ok {
			fields = append(fields, zap.Any(sl.Key, sl.Value))
		}
	}
	log.Logger.Ctx(log.ctx).Error(msg, fields...)
}

func (log *NeoqQueueLogger) Info(msg string, args ...any) {
	var fields []zapcore.Field
	for _, arg := range args {
		sl, ok := arg.(slog.Attr)
		if ok {
			fields = append(fields, zap.Any(sl.Key, sl.Value))
		}
	}
	log.Logger.Ctx(log.ctx).Info(msg, fields...)
}

func (log *NeoqQueueLogger) Debug(msg string, args ...any) {
	var fields []zapcore.Field
	for _, arg := range args {
		sl, ok := arg.(slog.Attr)
		if ok {
			fields = append(fields, zap.Any(sl.Key, sl.Value))
		}
	}
	log.Logger.Ctx(log.ctx).Debug(msg, fields...)
}

type Logger struct {
	*otelzap.Logger
}

func NewLoggerFromLoggers(ctx context.Context, l Loggers) *Logger {
	return &Logger{
		Logger: l.Ctx(ctx).Logger(),
	}
}

func NewLogger(level zapcore.Level) (*Logger, error) {
	zapConf := zap.NewProductionEncoderConfig()
	zapConf.EncodeTime = zapcore.ISO8601TimeEncoder
	var encoder zapcore.Encoder
	var defaultLogLevel zapcore.Level
	if level == zap.DebugLevel {
		zapConf.EncodeLevel = zapcore.CapitalColorLevelEncoder
		encoder = zapcore.NewConsoleEncoder(zapConf)
		defaultLogLevel = zapcore.DebugLevel
	} else {
		encoder = zapcore.NewJSONEncoder(zapConf)
		defaultLogLevel = level
	}

	core := zapcore.NewTee(
		zapcore.NewCore(encoder, zapcore.AddSync(os.Stdout), defaultLogLevel),
	)
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
	log := &Logger{
		Logger: otelzap.New(logger, otelzap.WithMinLevel(level)),
	}
	return log, nil
}

func (log *Logger) Ctx(ctx context.Context) otelzap.LoggerWithCtx {
	return log.Logger.Ctx(ctx)
}

func (log *Logger) OtelZapLogger() *otelzap.Logger {
	return log.Logger
}

func (log *Logger) ZapLogger() *zap.Logger {
	return log.Logger.Logger
}

func (log *Logger) HttpRedirect(w http.ResponseWriter, r *http.Request, url string) error {
	http.Redirect(w, r, url, http.StatusFound)
	return nil
}

func (log *Logger) HttpOkNoContent(w http.ResponseWriter) error {
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (log *Logger) HttpOk(w http.ResponseWriter, r *http.Request, code int, msg interface{}) error {
	// TODO. add context
	bs, err := json.Marshal(msg)
	if err != nil {
		return log.HttpError(w, r, http.StatusInternalServerError, "error encode", fmt.Errorf("error encode %v", err))
	}

	if code == 0 {
		code = http.StatusOK
	}
	if errors.Is(r.Context().Err(), context.Canceled) {
		code = 499
	}

	// 204/304 must not carry a body (net/http rejects it with ErrBodyNotAllowed).
	if code == http.StatusNoContent || code == http.StatusNotModified {
		w.WriteHeader(code)
		return nil
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, _ = w.Write(bs)

	return nil
}

func (log *Logger) HttpWithError(w http.ResponseWriter, r *http.Request, code int, message string, err error, args ...zapcore.Field) error {
	args = append(args, zap.Error(err))
	log.Ctx(r.Context()).Error(message, args...)
	w.WriteHeader(code)
	_, _ = fmt.Fprint(w, message)
	return nil
}

func (log *Logger) HttpError(w http.ResponseWriter, r *http.Request, code int, message string, err error, args ...interface{}) error {
	log.Ctx(r.Context()).Error(message, zap.Error(err))
	w.WriteHeader(code)
	_, _ = fmt.Fprint(w, message)
	return nil
}

func (log *Logger) HttpFormError(w http.ResponseWriter, r *http.Request, message string, err error, anyErrors any) error {
	log.Ctx(r.Context()).Error(message, zap.Error(err))
	w.WriteHeader(http.StatusUnprocessableEntity)

	jsonErr := json.NewEncoder(w).Encode(map[string]any{
		"valid":  false,
		"errors": anyErrors,
	})
	if err != nil {
		log.Ctx(r.Context()).Error("HttpFormError json encode error", zap.Error(jsonErr))
	}

	return nil
}
