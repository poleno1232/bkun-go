package routes

import (
	"App/internal/db"
	"App/internal/http/responses"
	"App/internal/models"
	"App/internal/repositories"
	"App/internal/services"
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type UserHandler struct {
	manager   *db.Manager
	repos     *repositories.Repositories
	services2 *services.Services
}

func addUserRoutes(rg *gin.RouterGroup, dbManager *db.Manager, repos *repositories.Repositories, services2 *services.Services) {
	h := &UserHandler{
		manager:   dbManager,
		repos:     repos,
		services2: services2,
	}

	subgroup := rg.Group("/users")
	subgroup.GET("/:id", h.show)
}

func (handler *UserHandler) show(c *gin.Context) {
	userId, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{})

		return
	}

	var user models.User
	if err := handler.manager.DB(c).Where("id = ?", userId).Take(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.AbortWithStatus(404)
			return
		}
		c.AbortWithStatus(500)

		return
	}

	c.JSON(
		200, responses.UserResponse{ID: user.ID, Username: user.Username, Email: user.Email, CreatedAt: user.CreatedAt},
	)
}
