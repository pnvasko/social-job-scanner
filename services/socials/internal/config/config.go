package config

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"socialScanner/internal/common"
	"socialScanner/internal/config"
	"socialScanner/socials/internal"

	"github.com/pkg/errors"
)

const (
	BaseTracerName = "service.telegram"
)

type TelegramServiceConfig struct {
	*config.Config

	Http *config.ListenConfig

	TelegramAppId                  int
	TelegramAppHash                string
	TelegramPhone                  string
	TelegramSessionStorageSecretId string
	TelegramCmdBotUsername         string
	TelegramCmdBotToken            string
	TelegramCmdBotAdminId          int64

	OpenAiApiKey string
	OpenAiModel  string

	DataPath      string
	RunSocketPath string
	McpServerUrl  string

	LlamaServerPath string
	LlamaModelPath  string
	LlamaMMProjPath string

	GPULayers int
}

func GetTracerName(name string) string {
	if name == "" {
		return BaseTracerName
	}
	return fmt.Sprintf("%s.%s", BaseTracerName, name)
}

func NewTelegramServiceConfig(ctx context.Context, serviceName, serviceVersion string) (*TelegramServiceConfig, error) {
	baseConfig, err := config.NewConfig(ctx, internal.EnvPrefix(), serviceName, serviceVersion)
	if err != nil {
		return nil, err
	}

	httpConfig, err := config.NewListenConfig("http", baseConfig)
	if err != nil {
		return nil, fmt.Errorf("error load http service config [%s]", err.Error())
	}

	cfg := &TelegramServiceConfig{
		Config: baseConfig,
		Http:   httpConfig,
	}

	cfg.McpServerUrl, err = cfg.getMcpServerUrl()
	if err != nil {
		return nil, fmt.Errorf("error get mcp server url [%s]", err.Error())
	}

	cfg.LlamaServerPath, err = cfg.getLlamaServerPath()
	if err != nil {
		return nil, fmt.Errorf("error get llama server path [%s]", err.Error())
	}

	cfg.LlamaModelPath, err = cfg.getLlamaModelPath()
	if err != nil {
		return nil, fmt.Errorf("error get llama model path [%s]", err.Error())
	}

	cfg.LlamaMMProjPath = cfg.getLlamaMMProjPath()
	cfg.GPULayers = cfg.getGPULayers()

	cfg.OpenAiApiKey, err = cfg.getOpenAiApiKey()
	if err != nil {
		return nil, fmt.Errorf("error get OpenAi api key [%s]", err.Error())
	}

	cfg.OpenAiModel, err = cfg.getOpenAiModel()
	if err != nil {
		return nil, fmt.Errorf("error get OpenAi model [%s]", err.Error())
	}

	cfg.DataPath, err = cfg.getDataPath()
	if err != nil {
		return nil, fmt.Errorf("error get data path [%s]", err.Error())
	}

	cfg.TelegramSessionStorageSecretId, err = cfg.getTelegramSessionStorageSecretId()
	if err != nil {
		return nil, fmt.Errorf("error get telegram session storage secret id [%s]", err.Error())
	}

	cfg.TelegramAppId, err = cfg.getTelegramAppId()
	if err != nil {
		return nil, fmt.Errorf("error get telegram app id [%s]", err.Error())
	}

	cfg.TelegramAppHash, err = cfg.getTelegramAppHash()
	if err != nil {
		return nil, fmt.Errorf("error get telegram app hash [%s]", err.Error())
	}

	cfg.TelegramPhone, err = cfg.getTelegramPhone()
	if err != nil {
		return nil, fmt.Errorf("error get telegram app hash [%s]", err.Error())
	}

	cfg.TelegramCmdBotUsername, err = cfg.getTelegramCmdBotUsername()
	if err != nil {
		return nil, fmt.Errorf("error get telegram cmd bot username [%s]", err.Error())
	}

	cfg.TelegramCmdBotToken, err = cfg.getTelegramCmdBotToken()
	if err != nil {
		return nil, fmt.Errorf("error get telegram cmd bot token [%s]", err.Error())
	}

	cfg.TelegramCmdBotAdminId, err = cfg.getTelegramCmdBotAdminId()
	if err != nil {
		return nil, fmt.Errorf("error get telegram cmd bot admin id [%s]", err.Error())
	}

	if err := cfg.validateConfig(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (cfg *TelegramServiceConfig) validateConfig() error {
	var res []error

	if cfg.OtlpDsn() == "" {
		res = append(res, common.OtlpDsnError)
	}

	// Fail here rather than at analyzer start: a missing binary or model
	// surfaces as an opaque "no such file or directory" from exec deep in the
	// fx lifecycle, after the app has already come up.
	if _, err := os.Stat(cfg.LlamaServerPath); err != nil {
		res = append(res, fmt.Errorf("%w [%s]", common.LlamaServerPathError, cfg.LlamaServerPath))
	}

	if _, err := os.Stat(cfg.LlamaModelPath); err != nil {
		res = append(res, fmt.Errorf("%w [%s]", common.LlamaModelPathError, cfg.LlamaModelPath))
	}

	if len(res) > 0 {
		return errors.WithStack(fmt.Errorf("%s", common.GetCompositeError(common.ConfigValidateMessage, res)))
	}

	return nil
}

func (cfg *TelegramServiceConfig) getMcpServerUrl() (string, error) {
	if cfg.Koanf.Exists(McpServerUrl) {
		t := cfg.Koanf.String(McpServerUrl)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get mcp server url")
}

func (cfg *TelegramServiceConfig) getLlamaServerPath() (string, error) {
	if cfg.Koanf.Exists(LlamaServerPath) {
		t := cfg.Koanf.String(LlamaServerPath)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get llama server path")
}

func (cfg *TelegramServiceConfig) getLlamaModelPath() (string, error) {
	if cfg.Koanf.Exists(LlamaModelPath) {
		t := cfg.Koanf.String(LlamaModelPath)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get llama model path")
}

func (cfg *TelegramServiceConfig) getLlamaMMProjPath() string {
	if cfg.Koanf.Exists(LlamaMMProjPath) {
		t := cfg.Koanf.String(LlamaMMProjPath)
		if t != "" {
			return t
		}
	}

	return ""
}

func (cfg *TelegramServiceConfig) getGPULayers() int {
	if cfg.Koanf.Exists(GPULayers) {
		return cfg.Koanf.Int(GPULayers)
	}

	return 0
}

func (cfg *TelegramServiceConfig) getOpenAiApiKey() (string, error) {
	if cfg.Koanf.Exists(OpenAiApiKey) {
		t := cfg.Koanf.String(OpenAiApiKey)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get OpenAi api key")
}

func (cfg *TelegramServiceConfig) getOpenAiModel() (string, error) {
	if cfg.Koanf.Exists(OpenAiModel) {
		t := cfg.Koanf.String(OpenAiModel)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get OpenAi model")
}

func (cfg *TelegramServiceConfig) getDataPath() (string, error) {
	if cfg.Koanf.Exists(DataPath) {
		t := cfg.Koanf.String(DataPath)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get data path")
}

func (cfg *TelegramServiceConfig) getTelegramAppId() (int, error) {
	if cfg.Koanf.Exists(TelegramAppId) {
		t := cfg.Koanf.String(TelegramAppId)
		if t != "" {
			id, err := strconv.ParseInt(string(t), 10, 0)
			if err != nil {
				return 0, errors.New("failed parse telegram app id")
			}
			return int(id), nil
		}
	}

	return 0, errors.New("failed get telegram app id")
}

func (cfg *TelegramServiceConfig) getTelegramAppHash() (string, error) {
	if cfg.Koanf.Exists(TelegramAppHash) {
		t := cfg.Koanf.String(TelegramAppHash)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get telegram app hash")
}
func (cfg *TelegramServiceConfig) getTelegramPhone() (string, error) {
	if cfg.Koanf.Exists(TelegramPhone) {
		t := cfg.Koanf.String(TelegramPhone)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get telegram phone")
}

func (cfg *TelegramServiceConfig) getTelegramCmdBotUsername() (string, error) {
	if cfg.Koanf.Exists(TelegramCmdBotUsername) {
		t := cfg.Koanf.String(TelegramCmdBotUsername)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get telegram cmd bot username")
}

func (cfg *TelegramServiceConfig) getTelegramCmdBotToken() (string, error) {
	if cfg.Koanf.Exists(TelegramCmdBotToken) {
		t := cfg.Koanf.String(TelegramCmdBotToken)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get telegram cmd bot token")
}

func (cfg *TelegramServiceConfig) getTelegramCmdBotAdminId() (int64, error) {
	if cfg.Koanf.Exists(TelegramCmdBotAdminId) {
		t := cfg.Koanf.String(TelegramCmdBotAdminId)
		if t != "" {
			id, err := strconv.ParseInt(t, 10, 64)
			if err != nil {
				return 0, errors.New("failed parse telegram cmd bot admin id")
			}
			return id, nil
		}
	}

	return 0, errors.New("failed get telegram cmd bot admin id")
}

func (cfg *TelegramServiceConfig) getTelegramSessionStorageSecretId() (string, error) {
	if cfg.Koanf.Exists(TelegramSessionStorageSecretId) {
		t := cfg.Koanf.String(TelegramSessionStorageSecretId)
		if t != "" {
			return t, nil
		}
	}

	return "", errors.New("failed get telegram secret id")
}

func (cfg *TelegramServiceConfig) OtlpDsn() string {
	if cfg.Config.OtlpDsn != "" {
		return cfg.Config.OtlpDsn
	}

	if cfg.Koanf.Exists(config.OtlpDsn) {
		t := cfg.Koanf.String(config.OtlpDsn)
		if t != "" {
			return t
		}
	}

	return ""
}

func (cfg *TelegramServiceConfig) Debug() bool {
	return cfg.Config.Debug
}

func (cfg *TelegramServiceConfig) ServiceName() string {
	return cfg.Config.ServiceName
}

func (cfg *TelegramServiceConfig) Environment() string {
	return cfg.Config.Environment
}

func (cfg *TelegramServiceConfig) Version() string {
	return cfg.Config.Vesrsion
}

func (cfg *TelegramServiceConfig) ApiPathPrefix() string {
	return cfg.Http.Api.PathPrefix
}

func (cfg *TelegramServiceConfig) ApiHealthCheckPath() string {
	return cfg.Http.Api.HealthCheckPath
}

func (cfg *TelegramServiceConfig) ListenHTTPAddress() string {
	return fmt.Sprintf("%s:%s", cfg.Http.Host, cfg.Http.Port)
}

func (cfg *TelegramServiceConfig) ListenHTTPReadTimeout() time.Duration {
	return cfg.Http.ReadTimeout
}

func (cfg *TelegramServiceConfig) ListenHTTPWriteTimeout() time.Duration {
	return cfg.Http.WriteTimeout
}

func (cfg *TelegramServiceConfig) ListenHTTPReadHeaderTimeout() time.Duration {
	return cfg.Http.ReadHeaderTimeout
}

func (cfg *TelegramServiceConfig) ListenHTTPCorsAllowOrigin() []string {
	return cfg.Http.Cors.AllowOrigin
}
