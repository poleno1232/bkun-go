package filters

import (
	"slices"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var defaultForbiddenColumns = map[string]struct{}{
	"deleted_at": {},
}

type BaseFilter struct {
	OrderBy          string `form:"orderBy"`
	OrderByDirection string `form:"orderByDirection" binding:"omitempty,oneof=asc desc ASC DESC"`

	Limit  int `form:"limit" binding:"omitempty,min=1,max=100"`
	Offset int `form:"offset" binding:"omitempty,min=0"`

	WithTrashed bool `form:"withTrashed"`
}

func ApplyBaseFilter(db *gorm.DB, base BaseFilter, forbiddenColumns ...string) *gorm.DB {
	if base.WithTrashed {
		db = db.Unscoped()
	}

	stmt := &gorm.Statement{DB: db}
	_ = stmt.Parse(db.Statement.Model)

	sortCol := "id"
	if field := stmt.Schema.LookUpField(base.OrderBy); field != nil && field.DBName != "" {
		_, isDefaultForbidden := defaultForbiddenColumns[field.DBName]
		if !isDefaultForbidden && !slices.Contains(forbiddenColumns, field.DBName) {
			sortCol = field.DBName
		}
	}

	isDesc := strings.EqualFold(base.OrderByDirection, "DESC")

	db = db.Order(clause.OrderByColumn{
		Column: clause.Column{Name: sortCol},
		Desc:   isDesc,
	})

	if base.Limit > 0 {
		db = db.Limit(base.Limit)
	}
	if base.Offset > 0 {
		db = db.Offset(base.Offset)
	}

	return db
}
