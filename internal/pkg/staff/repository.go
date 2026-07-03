package staff

import (
	"context"

	"agnos_backend_test/internal/repositories"

	"gorm.io/gorm"
)

type Repository interface {
	Create(ctx context.Context, s *Staff) error
	FindByUsernameAndHospitalID(ctx context.Context, username string, hospitalID uint) (*Staff, error)
}

type repository struct {
	repositories.Base
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{Base: repositories.NewBase(db)}
}

func (r *repository) Create(ctx context.Context, s *Staff) error {
	return r.DB.WithContext(ctx).Create(s).Error
}

func (r *repository) FindByUsernameAndHospitalID(ctx context.Context, username string, hospitalID uint) (*Staff, error) {
	var s Staff
	if err := r.DB.WithContext(ctx).Where("username = ? AND hospital_id = ?", username, hospitalID).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}
