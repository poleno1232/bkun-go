package requests

import (
	"App/internal/fields"
	"time"
)

type QuestRequest struct {
	Title       string `json:"title" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"required,max=255"`
	UserID      uint   `json:"-"`
}

type QuestUpdateRequest struct {
	Title       *string             `json:"title" binding:"omitempty,min=3,max=100"`
	Description *string             `json:"description" binding:"omitempty,max=255"`
	IsLive      *bool               `json:"is_live" binding:"omitempty"`
	NextLiveAt  *time.Time          `json:"next_live_at" binding:"omitempty"`
	Status      *fields.QuestStatus `json:"status" binding:"omitempty,quest_status"`
}
