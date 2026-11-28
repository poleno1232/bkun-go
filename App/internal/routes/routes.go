package routes

import (
	"App/internal/db"
	"App/internal/repositories"
	"App/internal/services"

	"github.com/gin-gonic/gin"
)

var router *gin.Engine

func InitializeRouter(env string, dbManager *db.Manager, repos *repositories.Repositories, services2 *services.Services) *gin.Engine {
	SetupEnvironment(env)
	return GetRouter(dbManager, repos, services2)
}

func GetRouter(dbManager *db.Manager, repos *repositories.Repositories, services2 *services.Services) *gin.Engine {
	if router != nil {
		return router
	}

	router = gin.Default()
	v1 := router.Group("/api/v1")

	addUserRoutes(v1, dbManager, repos, services2)
	addAuthRoutes(v1, dbManager, repos, services2)
	addQuestRoutes(v1, dbManager, repos, services2)

	return router
}

func SetupEnvironment(env string) {
	switch env {
	case "production", "prod":
		gin.SetMode(gin.ReleaseMode)
	case "test":
		gin.SetMode(gin.TestMode)
	default:
		gin.SetMode(gin.DebugMode)
	}
}
