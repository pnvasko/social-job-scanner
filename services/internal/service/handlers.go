package service

import (
	_ "embed"
	"net/http"

	"github.com/ory/herodot/httputil"
	"github.com/uptrace/bunrouter"
	"go.opentelemetry.io/otel/trace"
)

//go:embed templates/405.html
var page405HTML []byte

//go:embed templates/405.json
var page405JSON []byte

//go:embed templates/404.html
var page404HTML []byte

//go:embed templates/404.json
var page404JSON []byte

func HttpErrorHandler(next bunrouter.HandlerFunc) bunrouter.HandlerFunc {
	return func(w http.ResponseWriter, req bunrouter.Request) error {
		err := next(w, req)
		if err == nil {
			return nil
		}

		ctx := req.Context()
		httpErr := From(err)
		statusCode := httpErr.HTTPStatusCode()

		data := map[string]any{
			"statusCode": statusCode,
			"error":      httpErr,
		}

		if span := trace.SpanFromContext(ctx); span.IsRecording() {
			if statusCode >= 400 {
				trace.SpanFromContext(ctx).RecordError(err)
			}

			traceID := span.SpanContext().TraceID()
			data["traceId"] = traceID
		}

		w.WriteHeader(statusCode)
		_ = bunrouter.JSON(w, data)

		return err
	}
}

func NotFoundHandler(w http.ResponseWriter, req bunrouter.Request) error {
	var contentType string
	var body []byte

	switch httputil.NegotiateContentType(req.Request, []string{
		"text/html",
		"text/plain",
		"application/json",
	}, "text/html") {
	case "text/plain":
		contentType = "text/plain"
		body = []byte(`Error 404 - The requested route does not exist. Make sure you are using the right path, domain, and port.`) // #nosec
	case "application/json":
		contentType = "application/json"
		body = page404JSON // #nosec
	case "text/html":
		fallthrough
	default:
		contentType = "text/html"
		body = page404HTML
	}

	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write(body)

	return nil
}

func MethodNotAllowedHandler(w http.ResponseWriter, req bunrouter.Request) error {
	var contentType string
	var body []byte

	switch httputil.NegotiateContentType(req.Request, []string{
		"text/html",
		"text/plain",
		"application/json",
	}, "text/html") {
	case "text/plain":
		contentType = "text/plain"
		body = []byte(`Error 405 - does have a route that matches.`) // #nosec
	case "application/json":
		contentType = "application/json"
		body = page405JSON // #nosec
	case "text/html":
		fallthrough
	default:
		contentType = "text/html"
		body = page405HTML
	}

	w.Header().Set("Content-Type", contentType+"; charset=utf-8")
	w.WriteHeader(http.StatusMethodNotAllowed)
	_, _ = w.Write(body)

	return nil
}
