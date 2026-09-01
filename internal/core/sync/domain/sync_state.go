package domain

import (
	"time"
)

const (
	StateKeyLastSyncedAt = "last_synced_at"
	StateKeyNodeID       = "node_id"
)

type SyncState struct {
	Key       string    `json:"key"`
	Value     string    `json:"value"`
	UpdatedAt time.Time `json:"updated_at"`
}
