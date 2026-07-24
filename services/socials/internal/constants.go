package internal

import "time"

const (
	envPrefix    = "TD"
	StartTimeout = 5 * time.Second
	StopTimeout  = 5 * time.Second

	AppName            = "social-scanner-telegram"
	AppVersion         = "0.1.0"
	ApiPathPrefix      = "/api/v1"
	ApiHealthCheckPath = "/healthz"
)

func EnvPrefix() string {
	return envPrefix
}
