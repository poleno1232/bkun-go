package services

import (
	"github.com/golang-jwt/jwt/v5"
)

type CustomClaims struct {
	UserId uint `json:"user_id"`
	jwt.RegisteredClaims
}
