package services

import (
	"App/internal/config"
	"App/internal/db"
	"App/internal/repositories"
)

type Services struct {
	Auth *AuthService
}

func NewServices(db *db.Manager, repos *repositories.Repositories, cfg *config.AppConfig) *Services {
	return &Services{
		Auth: NewAuthService(db, repos, cfg),
	}
}
