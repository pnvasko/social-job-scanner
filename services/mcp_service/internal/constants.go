package internal

import "time"

const (
	envPrefix    = "MCP"
	StartTimeout = 5 * time.Second
	StopTimeout  = 5 * time.Second

	AppName    = "social-scanner-mcp"
	AppVersion = "0.1.0"
)

func EnvPrefix() string {
	return envPrefix
}
