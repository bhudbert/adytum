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

// RoundToQuarter rounds a given time down to the nearest 15-minute slot (:00, :15, :30, :45).
func RoundToQuarter(t time.Time) time.Time {
	mins := t.Minute()
	roundedMins := mins - (mins % 15)
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), roundedMins, 0, 0, t.Location())
}

// IsQuarterAligned checks whether a given time is aligned on a 15-minute boundary with 0 seconds.
func IsQuarterAligned(t time.Time) bool {
	return t.Minute()%15 == 0 && t.Second() == 0
}

func (s *TimeBlockService) Create(ctx context.Context, tb *domain.TimeBlock) error {
	if tb.Title == "" {
		return fmt.Errorf("timeblock service create: title is required")
	}
	if !tb.IsAllDay {
		tb.StartTime = RoundToQuarter(tb.StartTime)
		tb.EndTime = RoundToQuarter(tb.EndTime)
		if tb.EndTime.Equal(tb.StartTime) {
			tb.EndTime = tb.StartTime.Add(15 * time.Minute)
		}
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
	if !tb.IsAllDay {
		tb.StartTime = RoundToQuarter(tb.StartTime)
		tb.EndTime = RoundToQuarter(tb.EndTime)
		if tb.EndTime.Equal(tb.StartTime) {
			tb.EndTime = tb.StartTime.Add(15 * time.Minute)
		}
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
