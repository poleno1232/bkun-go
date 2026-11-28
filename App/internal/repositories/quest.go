package repositories

import (
	"App/internal/db"
	"App/internal/fields"
	"App/internal/filters"
	errors2 "App/internal/http/local_err"
	"App/internal/models"
	"context"
	"errors"

	"gorm.io/gorm"
)

type QuestRepository struct {
	db *db.Manager
}

func NewQuestRepository(db *db.Manager) *QuestRepository {
	return &QuestRepository{
		db: db,
	}
}

func (r *QuestRepository) Get(ctx context.Context, id int64) (*models.Quest, error) {
	return r.findOne(ctx, "id = ?", id)
}

func (r *QuestRepository) GetByUsername(ctx context.Context, username string) (*models.Quest, error) {
	return r.findOne(ctx, "username = ?", username)
}

func (r *QuestRepository) GetByEmail(ctx context.Context, email string) (*models.Quest, error) {
	return r.findOne(ctx, "email = ?", email)
}

func (r *QuestRepository) GetAll(ctx context.Context, filter filters.QuestFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) ([]models.Quest, error) {
	return r.findAll(ctx, filter, scopes...)
}

func (r *QuestRepository) GetPaginated(ctx context.Context, filter filters.QuestFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) (*models.Page[models.Quest], error) {
	return r.findPaginated(ctx, filter, scopes...)
}

func (r *QuestRepository) Create(ctx context.Context, quest *models.Quest) (*models.Quest, error) {
	err := r.db.DB(ctx).Create(quest).Error
	if err != nil {
		return nil, err
	}

	return quest, nil
}

func (r *QuestRepository) Update(ctx context.Context, quest *models.Quest) (*models.Quest, error) {
	err := r.db.DB(ctx).Save(quest).Error
	if err != nil {
		return nil, err
	}

	return quest, nil
}

func (r *QuestRepository) Delete(ctx context.Context, quest *models.Quest) error {
	if quest.ID == 0 {
		return errors2.ErrForbiddenInternalOperation
	}

	err := r.db.DB(ctx).Delete(quest).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *QuestRepository) findOne(ctx context.Context, query any, args ...any) (*models.Quest, error) {
	quest := &models.Quest{}

	err := r.db.DB(ctx).Where(query, args...).First(quest).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors2.ErrNotFound
		}

		return nil, errors2.ErrInternalServerError
	}

	return quest, nil
}

func (r *QuestRepository) findAll(ctx context.Context, filter filters.QuestFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) ([]models.Quest, error) {
	var quests []models.Quest

	builder := r.db.DB(ctx).Model(&models.Quest{}).Scopes(scopes...)

	builder = filters.ApplyBaseFilter(builder, filter.BaseFilter)
	builder = filter.ApplyFilter(builder)

	err := builder.Find(&quests).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors2.ErrNotFound
		}

		return nil, errors2.ErrInternalServerError
	}

	return quests, nil
}

func (r *QuestRepository) findPaginated(ctx context.Context, filter filters.QuestFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) (*models.Page[models.Quest], error) {
	builder := r.db.DB(ctx).Model(&models.Quest{}).Scopes(scopes...)
	builder = filter.ApplyFilter(builder)

	data, err := paginate[models.Quest](builder, filter.BaseFilter)
	if err != nil {
		return nil, err
	}

	return &data, nil
}

func ScopeAvailable(db *gorm.DB) *gorm.DB {
	return db.Where("status NOT IN (?, ?)", fields.QuestStatusHidden, fields.QuestStatusUnlisted)
}
