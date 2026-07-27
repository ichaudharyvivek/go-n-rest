package config

import (
	"time"
)

type Config struct {
	Base          Base                `mapstructure:"base" validate:"required"`
	Server        ServerConfig        `mapstructure:"server" validate:"required"`
	Database      DatabaseConfig      `mapstructure:"database" validate:"required"`
	Observability ObservabilityConfig `mapstructure:"observability"`
}

type Base struct {
	LogLevel    string `mapstructure:"log_level" validate:"required,oneof=trace debug info warn error fatal panic"`
	Environment string `mapstructure:"environment" validate:"required"`
	ServiceName string `mapstructure:"service_name" validate:"required"`
}

type ServerConfig struct {
	Port               string        `mapstructure:"port" validate:"required"`
	ReadTimeout        time.Duration `mapstructure:"read_timeout" validate:"required"`
	WriteTimeout       time.Duration `mapstructure:"write_timeout" validate:"required"`
	IdleTimeout        time.Duration `mapstructure:"idle_timeout" validate:"required"`
	CORSAllowedOrigins []string      `mapstructure:"cors_allowed_origins" validate:"required"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host" validate:"required"`
	Port     int    `mapstructure:"port" validate:"required"`
	User     string `mapstructure:"user" validate:"required"`
	Password string `mapstructure:"password" validate:"required"`
	DBName   string `mapstructure:"db_name" validate:"required"`
	SSLMode  string `mapstructure:"ssl_mode" validate:"required"`
}

type ObservabilityConfig struct {
	OTLP      *OTLPConfig      `mapstructure:"otlp"`
	Tracing   *TracingConfig   `mapstructure:"tracing"`
	Metrics   *MetricsConfig   `mapstructure:"metrics"`
	Profiling *ProfilingConfig `mapstructure:"profiling"`
}

type OTLPConfig struct {
	Endpoint string `mapstructure:"endpoint"`
}

type TracingConfig struct {
	Enabled     bool     `mapstructure:"enabled"`
	SampleRatio *float64 `mapstructure:"sample_ratio" validate:"omitempty,gte=0,lte=1"`
}

type MetricsConfig struct {
	Enabled bool `mapstructure:"enabled"`
}

type ProfilingConfig struct {
	Enabled       bool   `mapstructure:"enabled"`
	BasicAuthUser string `mapstructure:"basic_auth_user" validate:"required_if=Enabled true"`
	BasicAuthPass string `mapstructure:"basic_auth_pass" validate:"required_if=Enabled true"`
}
