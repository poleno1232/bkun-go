package responses

import (
	"App/internal/models"
	"time"
)

type QuestResponse struct {
	ID          uint       `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	IsLive      *bool      `json:"is_live"`
	NextLiveAt  *time.Time `json:"next_live_at"`
	Status      string     `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
}

func MakeQuestResponse(quest *models.Quest) *QuestResponse {
	return &QuestResponse{
		ID:          quest.ID,
		Title:       quest.Title,
		Description: *quest.Description,
		IsLive:      quest.IsLive,
		NextLiveAt:  quest.NextLiveAt,
		Status:      string(quest.Status),
		CreatedAt:   quest.CreatedAt,
	}
}
