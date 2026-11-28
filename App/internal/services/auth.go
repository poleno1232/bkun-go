package services

import (
	"App/internal/config"
	"App/internal/db"
	"App/internal/filters"
	"App/internal/http/local_err"
	"App/internal/http/requests"
	"App/internal/models"
	"App/internal/repositories"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func ValidateHash(password string, user *models.User) error {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}

func HashPassword(password string) ([]byte, error) {
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

type AuthService struct {
	manager *db.Manager
	repos   *repositories.Repositories
	cfg     *config.AppConfig
}

func NewAuthService(manager *db.Manager, repos *repositories.Repositories, cfg *config.AppConfig) *AuthService {
	return &AuthService{
		manager: manager,
		repos:   repos,
		cfg:     cfg,
	}
}

func (service *AuthService) Authenticate(ctx context.Context, validated *requests.LoginRequest) (string, string, error) {
	err := validate(validated)
	if err != nil {
		return "", "", err
	}

	var user models.User
	if err := service.manager.DB(ctx).Select("id", "password").Where("username = ?", validated.Username).Take(&user).Error; err != nil {
		return "", "", local_err.ErrNotFound
	}

	if ValidateHash(validated.Password, &user) != nil {
		return "", "", local_err.ErrUnauthorized
	}

	token, err := service.GenerateToken(user.ID)
	if err != nil {
		return "", "", local_err.ErrInternalServerError
	}

	refreshToken, err := service.GenerateRefreshToken(ctx, user.ID)

	return token, refreshToken, nil
}

func (service *AuthService) Logout(ctx context.Context, user *models.User, rawRefreshToken string) error {
	tokenHash := hashToken(rawRefreshToken)

	return service.repos.Redis.InvalidateRefreshToken(ctx, user.ID, tokenHash)
}

func (service *AuthService) RefreshTokens(ctx context.Context, rawRefreshToken string) (string, string, error) {
	tokenHash := hashToken(rawRefreshToken)

	userID, err := service.repos.Redis.ConsumeRefreshToken(ctx, tokenHash)
	if err != nil {
		return "", "", err
	}

	exists, err := service.repos.Users.Exists(ctx, filters.UserFilter{
		ID: new(int64(userID)),
	})
	if err != nil {
		slog.Error("failed to check user existence on refresh", "error", err)
		return "", "", local_err.ErrInternalServerError
	}
	if !exists {
		return "", "", local_err.ErrUnauthorized
	}

	accessToken, err := service.GenerateToken(userID)
	if err != nil {
		slog.Error("failed to generate access token", "error", err)
		return "", "", local_err.ErrInternalServerError
	}

	newRefreshToken, err := service.GenerateRefreshToken(ctx, userID)
	if err != nil {
		slog.Error("failed to generate refresh token", "error", err)
		return "", "", local_err.ErrInternalServerError
	}

	return accessToken, newRefreshToken, nil
}

func (service *AuthService) Register(ctx context.Context, validated *requests.RegisterRequest) (*models.User, error) {
	err := validate(validated)
	if err != nil {
		return nil, err
	}

	exists, err := service.repos.Users.ExistsByEmailOrUsername(ctx, validated.Email, validated.Username, true)
	if err != nil {
		slog.Error("failed to register user", "error", err)
		return nil, local_err.ErrInternalServerError
	}

	if exists {
		return nil, local_err.ErrConflict
	}

	user := models.FromValidated(validated)
	hashedPass, err := HashPassword(user.Password)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		return nil, local_err.ErrInternalServerError
	}
	user.Password = string(hashedPass)

	user, err = service.repos.Users.Create(ctx, user)
	if err != nil {
		slog.Error("failed to register user", "error", err)
		return nil, local_err.ErrInternalServerError
	}

	return user, nil
}

func (service *AuthService) ValidateToken(tokenString string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(service.cfg.Auth.StrKey), nil
	})
	if err != nil {
		fmt.Println(err.Error())
		if errors.Is(err, jwt.ErrSignatureInvalid) {
			return nil, fmt.Errorf("invalid token")
		}
		return nil, err
	}

	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func (service *AuthService) GenerateToken(userId uint) (string, error) {
	if userId == 0 {
		return "", local_err.ErrInternalServerError
	}
	claims := CustomClaims{
		UserId: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(5 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(service.cfg.Auth.StrKey))
}

func (service *AuthService) GenerateRefreshToken(ctx context.Context, userId uint) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	rawRefreshToken := base64.URLEncoding.EncodeToString(b)
	encodedToken := hashToken(rawRefreshToken)

	err := service.repos.Redis.SaveRefreshToken(ctx, userId, encodedToken, 7*24*time.Hour)
	if err != nil {
		return "", err
	}

	return rawRefreshToken, nil
}

func hashToken(token string) string {
	tokenHash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(tokenHash[:])
}
