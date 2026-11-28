package middlewares

import (
	"App/internal/db"
	"App/internal/http/local_err"
	"App/internal/models"
	"App/internal/services"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type TokenParser interface {
	ValidateToken(string) (*services.CustomClaims, error)
}

func AuthMiddleware(service TokenParser, db *db.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		token := parts[1]

		claims, err := service.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		// TODO: implement caching
		var user models.User
		if err := db.DB(c.Request.Context()).Select("id, email").Where("id = ?", claims.UserId).Take(&user).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		c.Set("user", &user)
		c.Next()
	}
}
func GetCurrentUser(c *gin.Context) (*models.User, error) {
	val, exists := c.Get("user")
	if !exists {
		return nil, local_err.ErrUnauthorized
	}

	user, ok := val.(*models.User)
	if !ok || user == nil {
		return nil, local_err.ErrUnauthorized
	}

	return user, nil
}
