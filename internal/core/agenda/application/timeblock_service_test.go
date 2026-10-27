package application_test

import (
	"context"
	"testing"
	"time"

	agendaapp "adytum/internal/core/agenda/application"
	"adytum/internal/core/agenda/domain"
)

type mockRepo struct {
	created *domain.TimeBlock
	updated *domain.TimeBlock
}

func (m *mockRepo) Create(ctx context.Context, tb *domain.TimeBlock) error {
	m.created = tb
	tb.ID = 1
	return nil
}

func (m *mockRepo) GetByID(ctx context.Context, id int64) (*domain.TimeBlock, error) {
	return m.created, nil
}

func (m *mockRepo) List(ctx context.Context) ([]domain.TimeBlock, error) {
	if m.created != nil {
		return []domain.TimeBlock{*m.created}, nil
	}
	return nil, nil
}

func (m *mockRepo) ListByDateRange(ctx context.Context, start, end time.Time) ([]domain.TimeBlock, error) {
	return m.List(ctx)
}

func (m *mockRepo) Update(ctx context.Context, tb *domain.TimeBlock) error {
	m.updated = tb
	return nil
}

func (m *mockRepo) Delete(ctx context.Context, id int64) error {
	m.created = nil
	return nil
}

func TestRoundToQuarter(t *testing.T) {
	tests := []struct {
		input    time.Time
		expected string
	}{
		{time.Date(2026, 10, 27, 14, 0, 0, 0, time.UTC), "14:00"},
		{time.Date(2026, 10, 27, 14, 7, 30, 0, time.UTC), "14:00"},
		{time.Date(2026, 10, 27, 14, 15, 0, 0, time.UTC), "14:15"},
		{time.Date(2026, 10, 27, 14, 29, 59, 0, time.UTC), "14:15"},
		{time.Date(2026, 10, 27, 14, 30, 0, 0, time.UTC), "14:30"},
		{time.Date(2026, 10, 27, 14, 44, 0, 0, time.UTC), "14:30"},
		{time.Date(2026, 10, 27, 14, 45, 0, 0, time.UTC), "14:45"},
		{time.Date(2026, 10, 27, 14, 59, 0, 0, time.UTC), "14:45"},
	}

	for _, tt := range tests {
		res := agendaapp.RoundToQuarter(tt.input)
		formatted := res.Format("15:04")
		if formatted != tt.expected {
			t.Errorf("RoundToQuarter(%v) = %s, expected %s", tt.input, formatted, tt.expected)
		}
		if !agendaapp.IsQuarterAligned(res) {
			t.Errorf("expected %v to be quarter aligned", res)
		}
	}
}

func TestTimeBlockService_Create_AutoRoundQuarter(t *testing.T) {
	repo := &mockRepo{}
	service := agendaapp.NewTimeBlockService(repo)

	tb := &domain.TimeBlock{
		Title:     "Atelier ergonomie",
		StartTime: time.Date(2026, 10, 27, 10, 7, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 10, 27, 11, 23, 0, 0, time.UTC),
		IsAllDay:  false,
	}

	err := service.Create(context.Background(), tb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tb.StartTime.Format("15:04") != "10:00" {
		t.Errorf("expected StartTime rounded to 10:00, got %s", tb.StartTime.Format("15:04"))
	}
	if tb.EndTime.Format("15:04") != "11:15" {
		t.Errorf("expected EndTime rounded to 11:15, got %s", tb.EndTime.Format("15:04"))
	}
}

func TestTimeBlockService_Update_AutoRoundQuarter(t *testing.T) {
	repo := &mockRepo{}
	service := agendaapp.NewTimeBlockService(repo)

	tb := &domain.TimeBlock{
		ID:        1,
		Title:     "Point hebdomadaire",
		StartTime: time.Date(2026, 10, 27, 9, 37, 0, 0, time.UTC),
		EndTime:   time.Date(2026, 10, 27, 10, 52, 0, 0, time.UTC),
		IsAllDay:  false,
	}

	err := service.Update(context.Background(), tb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if tb.StartTime.Format("15:04") != "09:30" {
		t.Errorf("expected StartTime rounded to 09:30, got %s", tb.StartTime.Format("15:04"))
	}
	if tb.EndTime.Format("15:04") != "10:45" {
		t.Errorf("expected EndTime rounded to 10:45, got %s", tb.EndTime.Format("15:04"))
	}
}
