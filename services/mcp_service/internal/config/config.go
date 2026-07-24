package config

import (
	"context"
	"fmt"
	"time"

	"socialScanner/internal/common"
	"socialScanner/internal/config"
	"socialScanner/mcp_service/internal"

	"github.com/pkg/errors"
)

const (
	BaseTracerName = "service.rest"

	chromeHostKey = "chrome.host"
	chromePortKey = "chrome.port"

	defaultChromeHost = "127.0.0.1"
	defaultChromePort = 9222
)

type MCPServiceConfig struct {
	*config.Config

	Http *config.ListenConfig

	DataPath string
}

func NewMCPServiceConfig(ctx context.Context, serviceName, serviceVersion string) (*MCPServiceConfig, error) {
	baseConfig, err := config.NewConfig(ctx, internal.EnvPrefix(), serviceName, serviceVersion)
	if err != nil {
		return nil, err
	}

	httpConfig, err := config.NewListenConfig("http", baseConfig)
	if err != nil {
		return nil, fmt.Errorf("error load http service config [%s]", err.Error())
	}

	cfg := &MCPServiceConfig{
		Config: baseConfig,
		Http:   httpConfig,
	}

	cfg.DataPath, err = cfg.getDataPath()
	if err != nil {
		return nil, fmt.Errorf("error get data path [%s]", err.Error())
	}

	if err := cfg.validateConfig(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (cfg *MCPServiceConfig) validateConfig() error {
	var res []error

	if cfg.OtlpDsn() == "" {
		res = append(res, common.OtlpDsnError)
	}

	if len(res) > 0 {
		return errors.WithStack(fmt.Errorf("%s", common.GetCompositeError(common.ConfigValidateMessage, res)))
	}

	return nil
}

func (cfg *MCPServiceConfig) getDataPath() (string, error) {
	if cfg.Koanf.Exists(DataPath) {
		t := cfg.Koanf.String(DataPath)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get data path")
}

func (cfg *MCPServiceConfig) OtlpDsn() string {
	if cfg.Config.OtlpDsn != "" {
		return cfg.Config.OtlpDsn
	}

	if cfg.Koanf.Exists(config.OtlpDsn) {
		t := cfg.Koanf.String(config.OtlpDsn)
		if t != "" {
			return t
		}
	}

	sharedKey := fmt.Sprintf("%s.%s", config.SharedAwsSecret, config.OtlpDsn)
	if cfg.Koanf.Exists(sharedKey) {
		t := cfg.Koanf.String(sharedKey)
		if t != "" {
			return t
		}
	}

	return ""
}

func GetTracerName(name string) string {
	if name == "" {
		return BaseTracerName
	}
	return fmt.Sprintf("%s.%s", BaseTracerName, name)
}

func (cfg *MCPServiceConfig) Debug() bool {
	return cfg.Config.Debug
}

func (cfg *MCPServiceConfig) ServiceName() string {
	return cfg.Config.ServiceName
}

func (cfg *MCPServiceConfig) Environment() string {
	return cfg.Config.Environment
}

func (cfg *MCPServiceConfig) Version() string {
	return cfg.Config.Vesrsion
}

func (cfg *MCPServiceConfig) ApiPathPrefix() string {
	return cfg.Http.Api.PathPrefix
}

func (cfg *MCPServiceConfig) ApiHealthCheckPath() string {
	return cfg.Http.Api.HealthCheckPath
}

func (cfg *MCPServiceConfig) ListenHTTPAddress() string {
	return fmt.Sprintf("%s:%s", cfg.Http.Host, cfg.Http.Port)
}

func (cfg *MCPServiceConfig) ListenHTTPReadTimeout() time.Duration {
	return cfg.Http.ReadTimeout
}

func (cfg *MCPServiceConfig) ListenHTTPWriteTimeout() time.Duration {
	return cfg.Http.WriteTimeout
}

func (cfg *MCPServiceConfig) ListenHTTPReadHeaderTimeout() time.Duration {
	return cfg.Http.ReadHeaderTimeout
}

func (cfg *MCPServiceConfig) ListenHTTPCorsAllowOrigin() []string {
	return cfg.Http.Cors.AllowOrigin
}

func (cfg *MCPServiceConfig) ChromeHost() string {
	if cfg.Koanf.Exists(chromeHostKey) {
		if h := cfg.Koanf.String(chromeHostKey); h != "" {
			return h
		}
	}
	return defaultChromeHost
}

func (cfg *MCPServiceConfig) ChromePort() int {
	if cfg.Koanf.Exists(chromePortKey) {
		if p := cfg.Koanf.Int(chromePortKey); p != 0 {
			return p
		}
	}
	return defaultChromePort
}

// ChromeRemoteAddress is the host:port chrome listens on for remote debugging.
func (cfg *MCPServiceConfig) ChromeRemoteAddress() string {
	return fmt.Sprintf("%s:%d", cfg.ChromeHost(), cfg.ChromePort())
}

// ChromeRemoteURL is the websocket URL the chromedp remote allocator connects to.
func (cfg *MCPServiceConfig) ChromeRemoteURL() string {
	return fmt.Sprintf("ws://%s/", cfg.ChromeRemoteAddress())
}
