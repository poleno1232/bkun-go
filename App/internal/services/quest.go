package services

import (
	"App/internal/config"
	"App/internal/db"
	"App/internal/http/local_err"
	"App/internal/http/requests"
	"App/internal/models"
	"App/internal/repositories"
	"context"
	"log/slog"
	"strings"
)

type QuestService struct {
	manager *db.Manager
	repos   *repositories.Repositories
	cfg     *config.AppConfig
}

func NewQuestService(manager *db.Manager, repos *repositories.Repositories, cfg *config.AppConfig) *QuestService {
	return &QuestService{
		manager: manager,
		repos:   repos,
		cfg:     cfg,
	}
}

func (q *QuestService) Create(ctx context.Context, req *requests.QuestRequest) (*models.Quest, error) {
	err := validate(req)
	if err != nil {
		return nil, err
	}

	quest := models.QuestFromValidated(req)
	if quest == nil {
		return nil, local_err.ErrUnauthorized
	}

	quest, err = q.repos.Quests.Create(ctx, quest)
	if err != nil {
		return nil, err
	}

	return quest, nil
}

func (s *QuestService) Update(ctx context.Context, questID uint, userID uint, req *requests.QuestUpdateRequest) (*models.Quest, error) {
	if err := validate(req); err != nil {
		return nil, err
	}

	quest, err := s.repos.Quests.Get(ctx, int64(questID))
	if err != nil {
		return nil, err
	}

	if quest.UserID != userID {
		return nil, local_err.ErrForbidden
	}

	if req.Title != nil {
		quest.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		quest.Description = new(strings.TrimSpace(*req.Description))
	}
	if req.IsLive != nil {
		quest.IsLive = req.IsLive
	}
	if req.NextLiveAt != nil {
		quest.NextLiveAt = req.NextLiveAt
	}
	if req.Status != nil {
		quest.Status = *req.Status
	}

	updatedQuest, err := s.repos.Quests.Update(ctx, quest)
	if err != nil {
		slog.Error("failed to update quest", "error", err, "questID", questID)
		return nil, local_err.ErrInternalServerError
	}

	return updatedQuest, nil
}
