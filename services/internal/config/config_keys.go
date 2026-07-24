package config

type Key = string

const (
	Delimiter       Key = "."
	EnvPrefix       Key = "APP"
	SharedAwsSecret Key = "shared"
	Debug           Key = "debug"
	LoggingLevel    Key = "logging.level"
	Environment     Key = "environment"
)
