package repositories

import (
	"App/internal/filters"
	"App/internal/http/local_err"
	"App/internal/models"
	"fmt"

	"gorm.io/gorm"
)

func paginate[T any](db *gorm.DB, base filters.BaseFilter) (models.Page[T], error) {
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return models.Page[T]{}, fmt.Errorf("%w: count records: %v", local_err.ErrInternalServerError, err)
	}

	db = filters.ApplyBaseFilter(db, base)

	if total == 0 {
		return models.NewPage[T](nil, 0, base.Limit, base.Offset), nil
	}

	var items []T
	if err := db.Find(&items).Error; err != nil {
		return models.Page[T]{}, fmt.Errorf("%w: find records: %v", local_err.ErrInternalServerError, err)
	}

	return models.NewPage(items, total, base.Limit, base.Offset), nil
}
