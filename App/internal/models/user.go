package models

import (
	"App/internal/http/requests"
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID        uint `gorm:"primarykey"`
	Username  string
	Password  string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt gorm.DeletedAt `gorm:"index"`
	BlockedAt time.Time
	Quests    []Quest
}

func FromValidated(validated *requests.RegisterRequest) *User {
	return &User{
		Username:  validated.Username,
		Password:  validated.Password,
		Email:     validated.Email,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}
