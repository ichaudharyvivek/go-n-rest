package config

import (
	"go-boilerplate/pkg/errorsx"
	"strings"

	"github.com/go-playground/validator/v10"
	_ "github.com/joho/godotenv/autoload"
	"github.com/spf13/viper"
)

const (
	EnvPrefix = "APP"
)

func LoadConfig() (*Config, error) {
	// autoload reads .env into the process environment on init; viper then
	// reads those vars via bindEnv. Removing this import disables .env loading.
	v := viper.New()
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	bindEnv(v)

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, errorsx.Wrap(err, "failed to unmarshal config")
	}

	if err := validator.New().Struct(cfg); err != nil {
		return nil, errorsx.Wrap(err, "config validation failed")
	}

	return cfg, nil
}
