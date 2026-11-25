package repositories

import (
	"App/internal/db"
	"App/internal/filters"
	errors2 "App/internal/http/local_err"
	"App/internal/models"
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

type UserRepository struct {
	db *db.Manager
}

func NewUserRepository(db *db.Manager) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Get(ctx context.Context, id int64) (*models.User, error) {
	return r.findOne(ctx, "id = ?", id)
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	return r.findOne(ctx, "username = ?", username)
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.findOne(ctx, "email = ?", email)
}

func (r *UserRepository) GetAll(ctx context.Context, filter filters.UserFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) ([]models.User, error) {
	return r.findAll(ctx, filter, scopes...)
}

func (r *UserRepository) GetPaginated(ctx context.Context, filter filters.UserFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) (*models.Page[models.User], error) {
	return r.findPaginated(ctx, filter, scopes...)
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) (*models.User, error) {
	err := r.db.DB(ctx).Create(user).Error
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *models.User) (*models.User, error) {
	err := r.db.DB(ctx).Save(user).Error
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserRepository) Delete(ctx context.Context, user *models.User) error {
	if user.ID == 0 {
		return errors2.ErrForbiddenInternalOperation
	}

	err := r.db.DB(ctx).Delete(user).Error
	if err != nil {
		return err
	}

	return nil
}

func (r *UserRepository) Exists(ctx context.Context, filter filters.UserFilter) (bool, error) {
	var exists int
	builder := r.db.DB(ctx).Model(&models.User{})

	hasConditions := false
	if filter.ID != nil {
		builder = builder.Where("id = ?", *filter.ID)
		hasConditions = true
	}
	if filter.Username != nil && len(*filter.Username) > 0 {
		builder = builder.Where("username = ?", *filter.Username)
		hasConditions = true
	}
	if filter.Email != nil && len(*filter.Email) > 0 {
		builder = builder.Where("email = ?", *filter.Email)
		hasConditions = true
	}

	if !hasConditions {
		return false, nil
	}

	if filter.WithTrashed {
		builder = builder.Unscoped()
	}

	err := builder.
		Select("1").
		Limit(1).
		Find(&exists).Error

	if err != nil {
		return false, errors2.ErrInternalServerError
	}

	return exists == 1, nil
}

func (r *UserRepository) ExistsByEmailOrUsername(ctx context.Context, email, username string, withTrashed bool) (bool, error) {
	builder := r.db.DB(ctx).Model(&models.User{})

	if withTrashed {
		builder = builder.Unscoped()
	}

	orGroup := r.db.DB(ctx).Where("email = ?", email).Or("username = ?", username)
	builder = builder.Where(orGroup)

	var exists int
	err := builder.
		Select("1").
		Limit(1).
		Find(&exists).Error

	if err != nil {
		return false, fmt.Errorf("%w: check user credentials exist: %v", errors2.ErrInternalServerError, err)
	}

	return exists == 1, nil
}

func (r *UserRepository) findOne(ctx context.Context, query any, args ...any) (*models.User, error) {
	user := &models.User{}

	err := r.db.DB(ctx).Where(query, args...).First(user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors2.ErrNotFound
		}

		return nil, errors2.ErrInternalServerError
	}

	return user, nil
}

func (r *UserRepository) findAll(ctx context.Context, filter filters.UserFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) ([]models.User, error) {
	var users []models.User

	builder := r.db.DB(ctx).Model(&models.User{}).Scopes(scopes...)

	builder = filters.ApplyBaseFilter(builder, filter.BaseFilter)

	if filter.Username != nil && len(*filter.Username) > 0 {
		builder = builder.Where("username = ?", *filter.Username)
	}
	if filter.Email != nil && len(*filter.Email) > 0 {
		builder = builder.Where("email = ?", *filter.Email)
	}

	err := builder.Find(&users).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors2.ErrNotFound
		}

		return nil, errors2.ErrInternalServerError
	}

	return users, nil
}

func (r *UserRepository) findPaginated(ctx context.Context, filter filters.UserFilter, scopes ...func(db2 *gorm.DB) *gorm.DB) (*models.Page[models.User], error) {
	builder := r.db.DB(ctx).Model(&models.User{}).Scopes(scopes...)

	if filter.Username != nil && *filter.Username != "" {
		builder = builder.Where("username = ?", *filter.Username)
	}
	if filter.Email != nil && *filter.Email != "" {
		builder = builder.Where("email = ?", *filter.Email)
	}

	data, err := paginate[models.User](builder, filter.BaseFilter)
	if err != nil {
		return nil, err
	}

	return &data, nil
}
