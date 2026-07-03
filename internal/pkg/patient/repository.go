package patient

import (
	"context"

	"agnos_backend_test/internal/repositories"

	"gorm.io/gorm"
)

type Repository interface {
	Search(ctx context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error)
}

type repository struct {
	repositories.Base
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{Base: repositories.NewBase(db)}
}

// Search: ids/email/phone/dob match exactly; names match partially and
// case-insensitively against either the Thai or English column.
func (r *repository) Search(ctx context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error) {
	q := r.DB.WithContext(ctx).Where("hospital_id = ?", hospitalID)

	if req.NationalID != "" {
		q = q.Where("national_id = ?", req.NationalID)
	}
	if req.PassportID != "" {
		q = q.Where("passport_id = ?", req.PassportID)
	}
	if req.FirstName != "" {
		like := "%" + req.FirstName + "%"
		q = q.Where("(first_name_th ILIKE ? OR first_name_en ILIKE ?)", like, like)
	}
	if req.MiddleName != "" {
		like := "%" + req.MiddleName + "%"
		q = q.Where("(middle_name_th ILIKE ? OR middle_name_en ILIKE ?)", like, like)
	}
	if req.LastName != "" {
		like := "%" + req.LastName + "%"
		q = q.Where("(last_name_th ILIKE ? OR last_name_en ILIKE ?)", like, like)
	}
	if req.DateOfBirth != "" {
		// Cast the text param to date so it compares against the DATE column.
		q = q.Where("date_of_birth = ?::date", req.DateOfBirth)
	}
	if req.PhoneNumber != "" {
		q = q.Where("phone_number = ?", req.PhoneNumber)
	}
	if req.Email != "" {
		q = q.Where("email = ?", req.Email)
	}

	var patients []Patient
	if err := q.Order("id DESC").Find(&patients).Error; err != nil {
		return nil, err
	}
	return patients, nil
}
