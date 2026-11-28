package repositories

import (
	"App/internal/config"
	"App/internal/db"
)

type Repositories struct {
	Users  *UserRepository
	Quests *QuestRepository
	Redis  *RedisRepository
}

func NewRepositories(db *db.Manager, cfg *config.AppConfig) *Repositories {
	return &Repositories{
		Users:  NewUserRepository(db),
		Quests: NewQuestRepository(db),
		Redis:  NewRedisRepository(cfg),
	}
}
