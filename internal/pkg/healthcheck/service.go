package healthcheck

import (
	"context"

	"gorm.io/gorm"
)

type Status struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

type Service interface {
	Check(ctx context.Context) (*Status, error)
}

type service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) Service {
	return &service{db: db}
}

func (s *service) Check(ctx context.Context) (*Status, error) {
	status := &Status{Status: "ok", Database: "ok"}

	sqlDB, err := s.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		status.Status = "degraded"
		status.Database = "down"
	}

	return status, nil
}
