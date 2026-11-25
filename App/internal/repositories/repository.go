package repositories

import (
	"App/internal/config"
	"App/internal/db"
)

type Repositories struct {
	Users *UserRepository
	Redis *RedisRepository
}

func NewRepositories(db *db.Manager, cfg *config.AppConfig) *Repositories {
	return &Repositories{
		Users: NewUserRepository(db),
		Redis: NewRedisRepository(cfg),
	}
}
