package config

import "time"

var defaultListenConfigValues = map[string]interface{}{
	ListenHost:         "localhost",
	ListenPort:         "5000",
	ReadTimeout:        10 * time.Second,
	WriteTimeout:       30 * time.Second,
	ReadHeaderTimeout:  3 * time.Second,
	ApiPathPrefix:      "/api/v1",
	ApiHealthCheckPath: "/healthz",
	ApiReadyCheckPath:  "/healthz/ready",
	ApiVersionPath:     "/version",
}
