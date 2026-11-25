package config

import (
	"fmt"
	"time"
)

type DBConfig struct {
	Host         string        `env:"DB_HOST"`
	Port         string        `env:"DB_PORT" envDefault:"3306"`
	Username     string        `env:"DB_USERNAME" envDefault:"root"`
	Password     string        `env:"DB_PASSWORD"`
	Database     string        `env:"DB_DATABASE" envDefault:"postgres"`
	MaxIdleConns int           `env:"DB_MAX_IDLE_CONNS" envDefault:"10"`
	MaxOpenConns int           `env:"DB_MAX_OPEN_CONNS" envDefault:"100"`
	ConnLifetime time.Duration `env:"DB_CONN_LIFETIME" envDefault:"10m"`
}

func (conf DBConfig) ConnectionString() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		conf.Host, conf.Port, conf.Password, conf.Username, conf.Database)
}
