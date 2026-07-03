package staff

import (
	"context"
	"time"

	"agnos_backend_test/internal/core/apperror"
	"agnos_backend_test/internal/core/database"
	"agnos_backend_test/internal/core/token"
	"agnos_backend_test/internal/pkg/hospital"

	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Create(ctx context.Context, req *CreateRequest) error
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)
}

type service struct {
	repo         Repository
	hospitalRepo hospital.Repository
	jwtSecret    string
	jwtExpire    time.Duration
}

func NewService(repo Repository, hospitalRepo hospital.Repository, jwtSecret string, jwtExpire time.Duration) Service {
	return &service{repo: repo, hospitalRepo: hospitalRepo, jwtSecret: jwtSecret, jwtExpire: jwtExpire}
}

func (s *service) Create(ctx context.Context, req *CreateRequest) error {
	h, err := s.hospitalRepo.FindByCode(ctx, req.Hospital)
	if err != nil {
		return apperror.ErrBadRequest.WithMessage("unknown hospital", "ไม่พบโรงพยาบาลนี้")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return apperror.ErrInternal.Wrap(err)
	}

	staff := &Staff{
		HospitalID: h.ID,
		Username:   req.Username,
		Password:   string(hash),
	}
	if err := s.repo.Create(ctx, staff); err != nil {
		if _, ok := database.UniqueViolation(err); ok {
			return apperror.ErrConflict.
				WithMessage("username already exists for this hospital", "มีชื่อผู้ใช้นี้ในโรงพยาบาลนี้แล้ว").
				Wrap(err)
		}
		return apperror.ErrInternal.Wrap(err)
	}
	return nil
}

func (s *service) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Same error whether the user is unknown or the password is wrong.
	invalid := apperror.ErrUnauthorized.WithMessage("invalid username or password", "ชื่อผู้ใช้หรือรหัสผ่านไม่ถูกต้อง")

	h, err := s.hospitalRepo.FindByCode(ctx, req.Hospital)
	if err != nil {
		return nil, invalid
	}

	staff, err := s.repo.FindByUsernameAndHospitalID(ctx, req.Username, h.ID)
	if err != nil {
		return nil, invalid
	}

	if bcrypt.CompareHashAndPassword([]byte(staff.Password), []byte(req.Password)) != nil {
		return nil, invalid
	}

	tokenString, err := token.Generate(s.jwtSecret, s.jwtExpire, staff.ID, h.ID, h.Code)
	if err != nil {
		return nil, apperror.ErrInternal
	}
	return &LoginResponse{Token: tokenString}, nil
}
