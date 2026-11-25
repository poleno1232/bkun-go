package routes

import (
	"App/internal/db"
	"App/internal/http/local_err"
	"App/internal/http/middlewares"
	"App/internal/http/requests"
	"App/internal/http/responses"
	"App/internal/models"
	"App/internal/repositories"
	"App/internal/services"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AuthHandler struct {
	manager   *db.Manager
	repos     *repositories.Repositories
	services2 *services.Services
}

func addAuthRoutes(router *gin.RouterGroup, dbManager *db.Manager, repos *repositories.Repositories, services2 *services.Services) {
	subgroup := router.Group("/auth")
	handler := &AuthHandler{
		manager:   dbManager,
		repos:     repos,
		services2: services2,
	}

	subgroup.POST("/login", handler.login)
	subgroup.POST("/logout", handler.logout).Use(middlewares.AuthMiddleware(services2.Auth, dbManager))
	subgroup.POST("/register", handler.register)
}

func (handler *AuthHandler) login(c *gin.Context) {
	var input requests.LoginRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})

		return
	}

	token, refreshToken, err := handler.services2.Auth.Authenticate(c.Request.Context(), &input)
	if err != nil {
		if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"errors": services.FormatValidationErrors(validationErrors),
			})
			return
		}

		if errors.Is(err, local_err.ErrUnauthorized) || errors.Is(err, local_err.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Incorrect username or password"})

			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, responses.TokenResponse{Token: token, RefreshToken: refreshToken})
}

func (handler *AuthHandler) logout(c *gin.Context) {
	user := c.MustGet("user").(*models.User)
	token, exists := c.Get("refresh_token")
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})

		return
	}

	err := handler.services2.Auth.Logout(c, user, token.(string))
	if err != nil {
		if errors.Is(err, local_err.ErrNotFound) {
			c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"error": "Token not found"})

			return
		}

		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})

		return
	}

	c.JSON(http.StatusNoContent, gin.H{})
}

func (handler *AuthHandler) register(c *gin.Context) {
	var validated requests.RegisterRequest
	err := c.ShouldBindJSON(&validated)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Incorrect body type or no body was supplied"})
		return
	}

	user, err := handler.services2.Auth.Register(c.Request.Context(), &validated)
	if err != nil {
		if validationErrors, ok := errors.AsType[validator.ValidationErrors](err); ok {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"errors": services.FormatValidationErrors(validationErrors),
			})
			return
		}

		if errors.Is(err, local_err.ErrConflict) {
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "User already exists"})

			return
		}
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	token, err := handler.services2.Auth.GenerateToken(user.ID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	refreshToken, err := handler.services2.Auth.GenerateRefreshToken(c, user.ID)
	if err != nil {
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, responses.TokenResponse{Token: token, RefreshToken: refreshToken})
}

func (handler *AuthHandler) refresh(c *gin.Context) {

}
