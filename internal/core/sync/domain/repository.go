package domain

import (
	"context"
	"time"
)

type SyncLogRepository interface {
	Create(ctx context.Context, log *SyncLog) error
	List(ctx context.Context, limit int) ([]SyncLog, error)
	GetLatest(ctx context.Context) (*SyncLog, error)
}

type SyncStateRepository interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string) error
	GetLastSyncedAt(ctx context.Context) (time.Time, error)
	SetLastSyncedAt(ctx context.Context, t time.Time) error
}

type SyncDataRepository interface {
	ExportChangesSince(ctx context.Context, since time.Time) (*SyncPayload, error)
	ApplyIncomingChanges(ctx context.Context, payload *SyncPayload) (int, error)
}
