package patient

import (
	"context"

	"agnos_backend_test/internal/core/apperror"
)

type Service interface {
	GetFromHIS(ctx context.Context, id string) (*HISPatient, error)
	Search(ctx context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error)
}

type service struct {
	repo Repository
	his  HISClient
}

func NewService(repo Repository, his HISClient) Service {
	return &service{repo: repo, his: his}
}

func (s *service) GetFromHIS(ctx context.Context, id string) (*HISPatient, error) {
	return s.his.FetchPatient(ctx, id)
}

func (s *service) Search(ctx context.Context, hospitalID uint, req *SearchRequest) ([]Patient, error) {
	patients, err := s.repo.Search(ctx, hospitalID, req)
	if err != nil {
		return nil, apperror.ErrInternal.Wrap(err)
	}
	return patients, nil
}
