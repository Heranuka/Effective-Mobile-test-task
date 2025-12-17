package service

import (
	"context"
	"effective-test/internal/domain"
	"log/slog"
)

//go:generate mockgen -source=service.go -destination=mocks/mock.go
type SubService interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	Get(ctx context.Context, id int) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id int) error
	List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error)
	SumByPeriod(ctx context.Context, f domain.SumFilter) (int, error)
}
type Service struct {
	repo SubService
	log  *slog.Logger
}

func NewService(repo SubService, log *slog.Logger) *Service {
	return &Service{repo: repo, log: log}
}

func (s *Service) Create(ctx context.Context, sub *domain.Subscription) error {
	return s.repo.Create(ctx, sub)
}

func (s *Service) Get(ctx context.Context, id int) (*domain.Subscription, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, sub *domain.Subscription) error {
	return s.repo.Update(ctx, sub)
}

func (s *Service) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context, f domain.ListFilter) ([]domain.Subscription, error) {
	return s.repo.List(ctx, f)
}

func (s *Service) SumByPeriod(ctx context.Context, f domain.SumFilter) (int, error) {
	return s.repo.SumByPeriod(ctx, f)
}
