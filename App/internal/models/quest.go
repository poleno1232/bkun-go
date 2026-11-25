package models

import (
	"time"

	"gorm.io/gorm"
)

type Quest struct {
	gorm.Model
	ID          uint `gorm:"primary_key"`
	UserID      uint
	Title       string
	Description string
	IsLive      bool
	NextLiveAt  time.Time
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	User        User
}
