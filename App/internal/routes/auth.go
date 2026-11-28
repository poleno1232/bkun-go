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
	subgroup.Group("/").POST("/logout", handler.logout).Use(middlewares.AuthMiddleware(services2.Auth, dbManager))
	subgroup.POST("/register", handler.register)
	subgroup.POST("/refresh", handler.refresh)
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
	var req requests.LogoutRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})

		return
	}

	user := c.MustGet("user").(*models.User)

	err := handler.services2.Auth.Logout(c, user, req.RefreshToken)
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
	var req requests.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "refresh_token is required"})
		return
	}

	accessToken, refreshToken, err := handler.services2.Auth.RefreshTokens(c.Request.Context(), req.RefreshToken)
	if err != nil {
		if errors.Is(err, local_err.ErrUnauthorized) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired refresh token"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusOK, responses.TokenResponse{Token: accessToken, RefreshToken: refreshToken})
}
