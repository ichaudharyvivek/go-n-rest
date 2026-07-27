package config

import "github.com/spf13/viper"

func bindEnv(v *viper.Viper) {
	v.BindEnv("base.environment")
	v.BindEnv("base.service_name")
	v.BindEnv("base.log_level")

	v.BindEnv("server.port")
	v.BindEnv("server.read_timeout")
	v.BindEnv("server.write_timeout")
	v.BindEnv("server.idle_timeout")
	v.BindEnv("server.cors_allowed_origins")

	v.BindEnv("database.host")
	v.BindEnv("database.port")
	v.BindEnv("database.user")
	v.BindEnv("database.password")
	v.BindEnv("database.db_name")
	v.BindEnv("database.ssl_mode")

	v.BindEnv("observability.otlp.endpoint")
	v.BindEnv("observability.tracing.enabled")
	v.BindEnv("observability.tracing.sample_ratio")
	v.BindEnv("observability.metrics.enabled")
	v.BindEnv("observability.profiling.enabled")
	v.BindEnv("observability.profiling.basic_auth_user")
	v.BindEnv("observability.profiling.basic_auth_pass")
}
