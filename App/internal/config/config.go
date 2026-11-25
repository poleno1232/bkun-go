package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type AppConfig struct {
	Environment string `env:"APP_ENVIRONMENT" envDefault:"development"`
	DB          *DBConfig
	Auth        *AuthConfig
	Redis       *RedisConfig
}

func InitConfiguration() (*AppConfig, error) {
	cfg := new(AppConfig)
	cfg.DB = new(DBConfig)
	cfg.Auth = new(AuthConfig)
	cfg.Redis = new(RedisConfig)

	if err := env.Parse(cfg); err != nil {
		return nil, err
	}
	fmt.Println("[CONFIGURATION] [INFO] Configuration loaded")

	return cfg, nil
}

func (cfg *AppConfig) SetEnvironment(appEnv string) {
	cfg.Environment = appEnv
}

func (cfg *AppConfig) GetDB() *DBConfig {
	return cfg.DB
}
