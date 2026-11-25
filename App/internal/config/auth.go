package config

type AuthConfig struct {
	StrKey string `env:"AUTH_KEY,required"`
}
