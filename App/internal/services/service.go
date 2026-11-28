package services

import (
	"App/internal/config"
	"App/internal/db"
	"App/internal/http/requests"
	"App/internal/repositories"
)

type Services struct {
	Auth  *AuthService
	Quest *QuestService
}

func NewServices(db *db.Manager, repos *repositories.Repositories, cfg *config.AppConfig) *Services {
	return &Services{
		Auth:  NewAuthService(db, repos, cfg),
		Quest: NewQuestService(db, repos, cfg),
	}
}

func validate(request interface{}) error {
	return requests.Get().Struct(request)
}
