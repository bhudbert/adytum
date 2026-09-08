package domain

import (
	"context"
	"time"
)

// Device représente une machine ou un terminal autorisé à accéder à l'application.
type Device struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	DeviceKeyHash string     `json:"-"`
	IsTrusted     bool       `json:"is_trusted"`
	LastSeenAt    *time.Time `json:"last_seen_at,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
}

// DeviceRepository définit les opérations de persistance des machines autorisées.
type DeviceRepository interface {
	Create(ctx context.Context, device *Device) error
	GetByID(ctx context.Context, id string) (*Device, error)
	GetByKeyHash(ctx context.Context, keyHash string) (*Device, error)
	Update(ctx context.Context, device *Device) error
	UpdateLastSeen(ctx context.Context, id string, lastSeen time.Time) error
	Count(ctx context.Context) (int, error)
	List(ctx context.Context) ([]Device, error)
}
