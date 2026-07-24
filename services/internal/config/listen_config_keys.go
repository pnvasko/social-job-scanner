package config

const (
	ListenCorsAllowOrigin Key = "listen.cors.allow.origin"
	ListenHost            Key = "listen.host"
	ListenPort            Key = "listen.port"
	ReadTimeout           Key = "read.timeout"
	WriteTimeout          Key = "write.timeout"
	ReadHeaderTimeout     Key = "read.header.timeout"

	ApiPathPrefix      Key = "api.path.prefix"
	ApiHealthCheckPath Key = "api.health.check.path"
	ApiReadyCheckPath  Key = "api.ready.check.path"
	ApiVersionPath     Key = "api.version.path"
)
