package service

import (
	"net/http"

	"github.com/uptrace/bunrouter"
)

func HealthHandler(w http.ResponseWriter, req bunrouter.Request) error {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("health"))
	return nil
}
