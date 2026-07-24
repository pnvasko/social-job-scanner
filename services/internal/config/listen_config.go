package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"socialScanner/internal/common"

	"github.com/knadh/koanf/v2"
	"github.com/pkg/errors"
)

type ListenConfig struct {
	config       *Config
	listenPrefix string

	Host              string        `json:"host"`
	Port              string        `json:"port"`
	ReadTimeout       time.Duration `json:"read_timeout"`
	WriteTimeout      time.Duration `json:"write_timeout"`
	ReadHeaderTimeout time.Duration `json:"read_header_timeout"`

	Cors struct {
		AllowOrigin []string `json:"allow_origin"`
	} `json:"cors"`

	Api struct {
		PathPrefix      string `json:"path_prefix"`
		HealthCheckPath string `json:"health_check_path"`
		ReadyCheckPath  string `json:"ready_check_path"`
		VersionPath     string `json:"version_path"`
	} `json:"api"`
}

func defaultListenConfig() *ListenConfig {
	lc := &ListenConfig{}

	lc.Host = defaultListenConfigValues[ListenHost].(string)
	lc.Port = defaultListenConfigValues[ListenPort].(string)
	lc.ReadTimeout = defaultListenConfigValues[ReadTimeout].(time.Duration)
	lc.WriteTimeout = defaultListenConfigValues[WriteTimeout].(time.Duration)
	lc.ReadHeaderTimeout = defaultListenConfigValues[ReadHeaderTimeout].(time.Duration)
	lc.Api.PathPrefix = defaultListenConfigValues[ApiPathPrefix].(string)
	lc.Api.HealthCheckPath = defaultListenConfigValues[ApiHealthCheckPath].(string)
	lc.Api.ReadyCheckPath = defaultListenConfigValues[ApiReadyCheckPath].(string)
	lc.Api.VersionPath = defaultListenConfigValues[ApiVersionPath].(string)

	return lc
}

func NewListenConfig(prefix string, cfg *Config) (*ListenConfig, error) {
	lc := defaultListenConfig()
	lc.config = cfg
	lc.listenPrefix = prefix

	if err := lc.loadListenConfig(); err != nil {
		return nil, err
	}

	if err := lc.validateListenConfig(); err != nil {
		return nil, err
	}

	return lc, nil
}

func (lc *ListenConfig) Addr() string {
	return fmt.Sprintf("%s:%s", lc.Host, lc.Port)
}

func (lc *ListenConfig) Koanf() *koanf.Koanf {
	return lc.config.Koanf
}

func (lc *ListenConfig) loadListenConfig() error {

	fkCors := fmt.Sprintf("%s.%s", lc.listenPrefix, ListenCorsAllowOrigin)
	lc.Cors.AllowOrigin = []string{"*"}
	if lc.Koanf().Exists(fkCors) {
		cors := lc.Koanf().String(fkCors)
		lc.Cors.AllowOrigin = strings.Split(cors, ",")
	}

	fkHost := fmt.Sprintf("%s.%s", lc.listenPrefix, ListenHost)
	if lc.Koanf().Exists(fkHost) {
		lc.Host = lc.Koanf().String(fkHost)
	}

	fkPort := fmt.Sprintf("%s.%s", lc.listenPrefix, ListenPort)
	if lc.Koanf().Exists(fkPort) {
		lc.Port = lc.Koanf().String(fkPort)
	}

	fkReadTimeout := fmt.Sprintf("%s.%s", lc.listenPrefix, ReadTimeout)
	if lc.Koanf().Exists(fkReadTimeout) {
		lc.ReadTimeout = lc.Koanf().Duration(fkReadTimeout)
	}

	fkWriteTimeout := fmt.Sprintf("%s.%s", lc.listenPrefix, WriteTimeout)
	if lc.Koanf().Exists(fkWriteTimeout) {
		lc.WriteTimeout = lc.Koanf().Duration(fkWriteTimeout)
	}

	fkReadHeaderTimeout := fmt.Sprintf("%s.%s", lc.listenPrefix, ReadHeaderTimeout)
	if lc.Koanf().Exists(fkWriteTimeout) {
		lc.ReadHeaderTimeout = lc.Koanf().Duration(fkReadHeaderTimeout)
	}

	fkPathPrefix := fmt.Sprintf("%s.%s", lc.listenPrefix, ApiPathPrefix)
	if lc.Koanf().Exists(fkPathPrefix) {
		lc.Api.PathPrefix = lc.Koanf().String(fkPathPrefix)
	}

	fkHealthCheckPath := fmt.Sprintf("%s.%s", lc.listenPrefix, ApiHealthCheckPath)
	if lc.Koanf().Exists(fkHealthCheckPath) {
		lc.Api.HealthCheckPath = lc.Koanf().String(fkHealthCheckPath)
	}

	fkReadyCheckPath := fmt.Sprintf("%s.%s", lc.listenPrefix, ApiReadyCheckPath)
	if lc.Koanf().Exists(fkHealthCheckPath) {
		lc.Api.ReadyCheckPath = lc.Koanf().String(fkReadyCheckPath)
	}

	fkVersionPath := fmt.Sprintf("%s.%s", lc.listenPrefix, ApiVersionPath)
	if lc.Koanf().Exists(fkHealthCheckPath) {
		lc.Api.VersionPath = lc.Koanf().String(fkVersionPath)
	}

	return nil
}

func (lc *ListenConfig) validateListenConfig() error {
	var res []error

	if len(lc.Host) == 0 {
		res = append(res, fmt.Errorf("http host is empty"))
	}

	port, err := strconv.Atoi(lc.Port)
	if err != nil || port <= 0 {
		res = append(res, fmt.Errorf("http port is empty"))
	}

	if len(res) > 0 {
		return errors.WithStack(fmt.Errorf("%s", common.GetCompositeError(common.ConfigValidateMessage, res)))
	}

	return nil
}
