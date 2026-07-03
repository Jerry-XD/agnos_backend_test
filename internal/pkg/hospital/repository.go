package hospital

import (
	"context"

	"agnos_backend_test/internal/repositories"

	"gorm.io/gorm"
)

type Repository interface {
	FindByCode(ctx context.Context, code string) (*Hospital, error)
}

type repository struct {
	repositories.Base
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{Base: repositories.NewBase(db)}
}

func (r *repository) FindByCode(ctx context.Context, code string) (*Hospital, error) {
	var h Hospital
	if err := r.DB.WithContext(ctx).Where("code = ?", code).First(&h).Error; err != nil {
		return nil, err
	}
	return &h, nil
}
