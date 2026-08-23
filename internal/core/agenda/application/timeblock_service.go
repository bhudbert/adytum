package application

import (
	"context"
	"fmt"
	"time"

	"adytum/internal/core/agenda/domain"
)

type TimeBlockService struct {
	repo domain.TimeBlockRepository
}

func NewTimeBlockService(repo domain.TimeBlockRepository) *TimeBlockService {
	return &TimeBlockService{repo: repo}
}

func (s *TimeBlockService) Create(ctx context.Context, tb *domain.TimeBlock) error {
	if tb.Title == "" {
		return fmt.Errorf("timeblock service create: title is required")
	}
	if tb.EndTime.Before(tb.StartTime) {
		return fmt.Errorf("timeblock service create: end time must be after start time")
	}
	if err := s.repo.Create(ctx, tb); err != nil {
		return fmt.Errorf("timeblock service create: %w", err)
	}
	return nil
}

func (s *TimeBlockService) GetByID(ctx context.Context, id int64) (*domain.TimeBlock, error) {
	tb, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("timeblock service get: %w", err)
	}
	return tb, nil
}

func (s *TimeBlockService) List(ctx context.Context) ([]domain.TimeBlock, error) {
	tbs, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("timeblock service list: %w", err)
	}
	return tbs, nil
}

func (s *TimeBlockService) ListByDateRange(ctx context.Context, start, end time.Time) ([]domain.TimeBlock, error) {
	tbs, err := s.repo.ListByDateRange(ctx, start, end)
	if err != nil {
		return nil, fmt.Errorf("timeblock service list_by_date: %w", err)
	}
	return tbs, nil
}

func (s *TimeBlockService) Update(ctx context.Context, tb *domain.TimeBlock) error {
	if tb.Title == "" {
		return fmt.Errorf("timeblock service update: title is required")
	}
	if tb.EndTime.Before(tb.StartTime) {
		return fmt.Errorf("timeblock service update: end time must be after start time")
	}
	if err := s.repo.Update(ctx, tb); err != nil {
		return fmt.Errorf("timeblock service update: %w", err)
	}
	return nil
}

func (s *TimeBlockService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("timeblock service delete: %w", err)
	}
	return nil
}
