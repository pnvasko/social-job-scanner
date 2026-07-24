package config

import (
	"context"
	"fmt"
	"os"
	"strings"

	"socialScanner/internal/common"

	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
	"github.com/pkg/errors"
)

type AwsSecretProfilesType map[string]map[string]string

func (asp *AwsSecretProfilesType) GetEnvironmentProfile(env string) (map[string]string, bool) {
	p, ok := (*asp)[env]
	if !ok {
		return nil, false
	}
	return p, true
}

type Config struct {
	*koanf.Koanf

	ctx    context.Context
	cancel context.CancelFunc

	EnvPrefix string `json:"env_prefix"`

	Debug        bool   `json:"debug"`
	LoggingLevel string `json:"logging_level"`
	Environment  string `json:"environment"`
	PodName      string `json:"pod_name"`
	OtlpDsn      string `json:"otlp_dsn"`
	ServiceName  string `json:"service_name"`
	Vesrsion     string `json:"vesrsion"`
}

func (cfg *Config) Ctx() context.Context {
	return cfg.ctx
}

func (cfg *Config) loadConfig(envPrefix string) error {
	cfg.Koanf = koanf.NewWithConf(koanf.Conf{Delim: Delimiter, StrictMerge: true})

	prefix := fmt.Sprintf("%s_", EnvPrefix)
	if envPrefix != "" {
		prefix = fmt.Sprintf("%s_", envPrefix)
	}
	cfg.EnvPrefix = prefix

	var envProviderKeyConvertor = func(s string) string {
		return strings.Replace(strings.ToLower(
			strings.TrimPrefix(s, prefix)), "_", ".", -1)
	}

	if err := cfg.Koanf.Load(env.Provider(prefix, ".", envProviderKeyConvertor), nil); err != nil {
		return fmt.Errorf("error load enviroments var [%v]", err)
	}

	if cfg.Koanf.Exists(Debug) {
		cfg.Debug = strings.ToLower(cfg.Koanf.String(Debug)) == "true" || cfg.Koanf.String(Debug) == "1"
	}

	if cfg.Koanf.Exists(Environment) {
		cfg.Environment = strings.ToUpper(cfg.Koanf.String(Environment))
	}

	if cfg.Koanf.Exists(OtlpDsn) {
		cfg.OtlpDsn = cfg.Koanf.String(OtlpDsn)
	}

	return nil
}

func (cfg *Config) validateConfig() error {
	var res []error
	if cfg.Environment == "" {
		res = append(res, common.EnvironmentError)
	}

	if len(res) > 0 {
		return errors.WithStack(fmt.Errorf("%s", common.GetCompositeError(common.ConfigValidateMessage, res)))
	}

	return nil
}

func defaultConfig() *Config {
	cfg := &Config{}
	cfg.Environment = defaultConfigValues[Environment].(string)
	cfg.LoggingLevel = defaultConfigValues[LoggingLevel].(string)

	cfg.PodName = "standalone"
	if n, ok := os.LookupEnv("POD_NAME"); ok {
		cfg.PodName = n
	}
	return cfg
}

func NewConfig(ctx context.Context, prefix, name, version string) (*Config, error) {
	cfg := defaultConfig()
	cfg.ctx, cfg.cancel = context.WithCancel(ctx)
	cfg.ServiceName = name
	cfg.Vesrsion = version

	if err := cfg.loadConfig(prefix); err != nil {
		return nil, err
	}

	if err := cfg.validateConfig(); err != nil {
		return nil, err
	}

	return cfg, nil
}
