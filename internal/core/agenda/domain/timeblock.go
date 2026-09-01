package domain

import (
	"context"
	"time"
)

type TimeBlock struct {
	ID          int64
	Title       string
	Description string
	StartTime   time.Time
	EndTime     time.Time
	IsAllDay    bool
	IsCompleted bool
	ProjectID   int64
	PersonIDs   []int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type TimeBlockRepository interface {
	Create(ctx context.Context, tb *TimeBlock) error
	GetByID(ctx context.Context, id int64) (*TimeBlock, error)
	List(ctx context.Context) ([]TimeBlock, error)
	ListByDateRange(ctx context.Context, start, end time.Time) ([]TimeBlock, error)
	Update(ctx context.Context, tb *TimeBlock) error
	Delete(ctx context.Context, id int64) error
}
