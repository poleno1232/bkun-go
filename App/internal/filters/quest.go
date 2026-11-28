package filters

import (
	"App/internal/fields"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type QuestFilter struct {
	BaseFilter
	ID             *int64              `form:"id" binding:"omitempty,min=1"`
	UserID         *int64              `form:"user_id" binding:"omitempty,min=1"`
	Title          *string             `form:"title" binding:"omitempty,min=2,max=64"`
	IsLive         *bool               `form:"is_live" binding:"omitempty"`
	NextLiveAtFrom *time.Time          `form:"next_live_at_from" time_format:"2006-01-02T15:04:05Z07:00" binding:"omitempty"`
	NextLiveAtTo   *time.Time          `form:"next_live_at_at" time_format:"2006-01-02T15:04:05Z07:00" binding:"omitempty"`
	Status         *fields.QuestStatus `form:"status" binding:"omitempty,quest_status"`
	CreatedAt      *time.Time          `form:"created_at" time_format:"2006-01-02T15:04:05Z07:00" binding:"omitempty"`
}

func (filter *QuestFilter) ApplyFilter(builder *gorm.DB) *gorm.DB {
	if filter.UserID != nil {
		builder = builder.Where("user_id = ?", *filter.UserID)
	}
	if filter.Title != nil && len(*filter.Title) > 0 {
		builder = builder.Where("title LIKE ?", fmt.Sprintf("%%%s%%", *filter.Title))
	}
	if filter.IsLive != nil {
		builder = builder.Where("is_like = ?", *filter.IsLive)
	}
	if filter.NextLiveAtFrom != nil {
		builder = builder.Where("next_live_at >= ?", *filter.NextLiveAtFrom)
	}
	if filter.NextLiveAtTo != nil {
		builder = builder.Where("next_live_at <= ?", *filter.NextLiveAtTo)
	}
	if filter.Status != nil {
		builder = builder.Where("status = ?", *filter.Status)
	}

	return builder
}
