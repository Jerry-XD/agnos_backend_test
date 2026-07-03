// Package repositories provides a base repository with common CRUD and
// pagination helpers. The *gorm.DB handle is injected at construction, so
// modules never reach for a global — which is what makes them unit-testable.
package repositories

import (
	"math"
	"strings"

	"agnos_backend_test/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PageForm interface {
	GetPage() int
	GetSize() int
	GetSort() string
	GetReverse() bool
	GetOrderBy() string
}

// Base is embedded by module repositories for common data access.
type Base struct {
	DB *gorm.DB
}

func NewBase(db *gorm.DB) Base {
	return Base{DB: db}
}

func (b Base) Create(i interface{}) error {
	return b.DB.Omit(clause.Associations).Create(i).Error
}

func (b Base) Update(i interface{}) error {
	return b.DB.Omit(clause.Associations).Save(i).Error
}

func (b Base) Delete(i interface{}) error {
	return b.DB.Omit(clause.Associations).Delete(i).Error
}

func (b Base) FindByID(id uint, i interface{}) error {
	return b.DB.First(i, id).Error
}

func (b Base) FindAllAndPageInformation(query *gorm.DB, pageForm PageForm, entities interface{}) (*models.PageInformation, error) {
	page := pageForm.GetPage()
	if page < 1 {
		page = models.DefaultPage
	}
	size := pageForm.GetSize()
	if size < 1 {
		size = models.DefaultSize
	}

	var count int64
	if err := query.Model(entities).Count(&count).Error; err != nil {
		return nil, err
	}

	if pageForm.GetOrderBy() != "" {
		query = query.Order(pageForm.GetOrderBy())
	} else if pageForm.GetSort() != "" {
		order := pageForm.GetSort()
		if pageForm.GetReverse() && len(strings.Split(order, " ")) == 1 {
			order += " desc"
		}
		query = query.Order(order)
	} else {
		query = query.Order("id DESC")
	}

	offset := (page - 1) * size
	if err := query.Limit(size).Offset(offset).Find(entities).Error; err != nil {
		return nil, err
	}

	totalPages := 0
	if count > 0 {
		totalPages = int(math.Ceil(float64(count) / float64(size)))
	}

	return &models.PageInformation{
		Page:                  page,
		Size:                  size,
		TotalNumberOfEntities: count,
		TotalNumberOfPages:    totalPages,
	}, nil
}
