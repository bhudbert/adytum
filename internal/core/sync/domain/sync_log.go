package domain

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type SyncType string

const (
	SyncTypeManual   SyncType = "MANUAL"
	SyncTypeAuto     SyncType = "AUTO_PERIODIC"
	SyncTypeStartup  SyncType = "STARTUP"
)

type SyncDirection string

const (
	SyncDirectionPush SyncDirection = "PUSH"
	SyncDirectionPull SyncDirection = "PULL"
	SyncDirectionFull SyncDirection = "FULL"
)

type SyncStatus string

const (
	SyncStatusSuccess SyncStatus = "SUCCESS"
	SyncStatusFailed  SyncStatus = "FAILED"
	SyncStatusPartial SyncStatus = "PARTIAL"
)

type SyncLog struct {
	ID                 string        `json:"id"`
	SyncedAt           time.Time     `json:"synced_at"`
	SyncType           SyncType      `json:"sync_type"`
	Direction          SyncDirection `json:"direction"`
	Status             SyncStatus    `json:"status"`
	ItemsSentCount     int           `json:"items_sent_count"`
	ItemsReceivedCount int           `json:"items_received_count"`
	ErrorMessage       string        `json:"error_message,omitempty"`
	DurationMs         int           `json:"duration_ms"`
	CreatedAt          time.Time     `json:"created_at"`
}

func NewSyncLog(syncType SyncType, direction SyncDirection) *SyncLog {
	return &SyncLog{
		ID:        uuid.NewString(),
		SyncedAt:  time.Now().UTC(),
		SyncType:  syncType,
		Direction: direction,
		Status:    SyncStatusSuccess,
		CreatedAt: time.Now().UTC(),
	}
}

func (l *SyncLog) Validate() error {
	if strings.TrimSpace(l.ID) == "" {
		return errors.New("sync log ID is required")
	}
	if l.SyncedAt.IsZero() {
		l.SyncedAt = time.Now().UTC()
	}
	if l.SyncType == "" {
		l.SyncType = SyncTypeManual
	}
	if l.Direction == "" {
		l.Direction = SyncDirectionFull
	}
	if l.Status == "" {
		l.Status = SyncStatusSuccess
	}
	return nil
}

func (l *SyncLog) MarkSuccess(sent, received int, duration time.Duration) {
	l.Status = SyncStatusSuccess
	l.ItemsSentCount = sent
	l.ItemsReceivedCount = received
	l.DurationMs = int(duration.Milliseconds())
	l.ErrorMessage = ""
}

func (l *SyncLog) MarkFailed(err error, duration time.Duration) {
	l.Status = SyncStatusFailed
	l.DurationMs = int(duration.Milliseconds())
	if err != nil {
		l.ErrorMessage = err.Error()
	} else {
		l.ErrorMessage = "Unknown error"
	}
}
