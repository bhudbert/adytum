package domain

import (
	"context"
	"time"
)

// Session représente une session utilisateur éphémère (durée max 2 heures).
type Session struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	DeviceID  string    `json:"device_id,omitempty"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// IsExpired indique si la session a dépassé son échéance par rapport au temps de référence.
func (s *Session) IsExpired(now time.Time) bool {
	return now.After(s.ExpiresAt) || now.Equal(s.ExpiresAt)
}

// SessionRepository définit les opérations de persistance des sessions utilisateurs.
type SessionRepository interface {
	Create(ctx context.Context, session *Session) error
	GetByID(ctx context.Context, id string) (*Session, error)
	Delete(ctx context.Context, id string) error
	DeleteExpired(ctx context.Context, now time.Time) error
	DeleteByUserID(ctx context.Context, userID string) error
}
