package models

import (
	"App/internal/fields"
	"App/internal/http/requests"
	"time"

	"gorm.io/gorm"
)

type Quest struct {
	gorm.Model
	ID          uint `gorm:"primary_key"`
	UserID      uint
	Title       string
	Description *string
	IsLive      *bool `gorm:"default:false"`
	NextLiveAt  *time.Time
	Status      fields.QuestStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
	User        User
}

func (quest *Quest) BeforeCreate(tx *gorm.DB) (err error) {
	if quest.Status == "" {
		quest.Status = fields.QuestStatusHidden
	}

	return nil
}

func QuestFromValidated(validated *requests.QuestRequest) *Quest {
	if validated.UserID == 0 {
		return nil
	}

	return &Quest{
		Title:       validated.Title,
		Description: &validated.Description,
		UserID:      validated.UserID,
	}
}
