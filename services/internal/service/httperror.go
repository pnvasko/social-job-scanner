package service

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"

	"github.com/segmentio/encoding/json"
	"github.com/uptrace/bun/driver/pgdriver"
	"github.com/uptrace/go-clickhouse/ch"
)

type Error interface {
	error
	HTTPStatusCode() int
}

type httpError struct {
	Status  int    `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *httpError) HTTPStatusCode() int {
	return e.Status
}

func (e *httpError) Error() string {
	return e.Message
}

func NewError(status int, code, msg string, args ...any) Error {
	if len(args) > 0 {
		msg = fmt.Sprintf(msg, args...)
	}
	return &httpError{
		Status:  status,
		Code:    code,
		Message: msg,
	}
}

func NotFound(msg string, args ...any) Error {
	return NewError(http.StatusNotFound, "not_found", msg, args...)
}

func BadRequest(code, msg string, args ...any) Error {
	return NewError(http.StatusBadRequest, code, msg, args...)
}

func InternalServerError(msg string, args ...any) Error {
	return NewError(http.StatusInternalServerError, "internal", msg, args...)
}

func Timeout(msg string, args ...any) Error {
	return NewError(http.StatusGatewayTimeout, "timeout", msg, args...)
}

func internalError(err error) Error {
	typ := reflect.TypeOf(err).String()
	return InternalServerError(typ + ": " + err.Error())
}

var errType = reflect.TypeOf(errors.New(""))

func chTimeout(err *ch.Error) bool {
	// https://github.com/ClickHouse/ClickHouse/blob/master/src/Common/ErrorCodes.cpp
	const (
		timeoutExceeded = 159
		tooSlow         = 160
	)

	switch err.Code {
	case timeoutExceeded,
		tooSlow:
		return true
	default:
		return false
	}
}

func From(err error) Error {
	switch err := err.(type) {
	case Error:
		return err
	case *json.SyntaxError:
		return BadRequest("json_syntax", err.Error())
	case *json.UnmarshalTypeError:
		return BadRequest("json_unmarshal", err.Error())
	case *strconv.NumError:
		return BadRequest("strconv_num", err.Error())
	case pgdriver.Error:
		return internalError(err)
	case *ch.Error:
		if chTimeout(err) {
			return Timeout(err.Message)
		}
		return internalError(err)
	}

	msg := err.Error()

	if msg == "http: request body too large" {
		return NewError(http.StatusRequestEntityTooLarge,
			"request_body_too_large", "HTTP request body too large")
	}

	if errors.Is(err, io.EOF) {
		return BadRequest("eof", "EOF reading HTTP request body")
	}
	if errors.Is(err, io.ErrUnexpectedEOF) {
		return BadRequest("eof", "unexpected EOF")
	}
	if errors.Is(err, sql.ErrNoRows) {
		return NotFound("not found")
	}

	typ := reflect.TypeOf(err)
	if typ.String() == "uuid.invalidLengthError" {
		return BadRequest("uuid", msg)
	}
	if typ == errType {
		return BadRequest("bad_request", err.Error())
	}

	return internalError(err)
}
