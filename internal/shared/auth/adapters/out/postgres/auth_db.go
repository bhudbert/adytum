package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"adytum/internal/shared/auth/domain"
)

// EnsureAuthSchema applique le schéma PostgreSQL pour l'authentification et les appareils.
func EnsureAuthSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS user_accounts (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS authorized_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    device_key_hash TEXT NOT NULL,
    is_trusted BOOLEAN NOT NULL DEFAULT TRUE,
    last_seen_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
    device_id TEXT REFERENCES authorized_devices(id) ON DELETE SET NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_devices_key_hash ON authorized_devices(device_key_hash);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure auth schema postgres: %w", err)
	}
	return nil
}

// UserRepository implémente domain.UserRepository pour PostgreSQL.
type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `
INSERT INTO user_accounts (id, username, password_hash, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5);
`
	now := time.Now()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = now
	}
	_, err := r.db.ExecContext(ctx, query, user.ID, user.Username, user.PasswordHash, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("postgres create user: %w", err)
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	const query = `
SELECT id, username, password_hash, created_at, updated_at
FROM user_accounts
WHERE id = $1;
`
	var u domain.User
	err := r.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("postgres get user by id: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	const query = `
SELECT id, username, password_hash, created_at, updated_at
FROM user_accounts
WHERE username = $1;
`
	var u domain.User
	err := r.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("postgres get user by username: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	const query = `
UPDATE user_accounts
SET username = $1, password_hash = $2, updated_at = $3
WHERE id = $4;
`
	user.UpdatedAt = time.Now()
	res, err := r.db.ExecContext(ctx, query, user.Username, user.PasswordHash, user.UpdatedAt, user.ID)
	if err != nil {
		return fmt.Errorf("postgres update user: %w", err)
	}
	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

func (r *UserRepository) Count(ctx context.Context) (int, error) {
	const query = `SELECT COUNT(*) FROM user_accounts;`
	var count int
	if err := r.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, fmt.Errorf("postgres count users: %w", err)
	}
	return count, nil
}

// DeviceRepository implémente domain.DeviceRepository pour PostgreSQL.
type DeviceRepository struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (r *DeviceRepository) Create(ctx context.Context, device *domain.Device) error {
	const query = `
INSERT INTO authorized_devices (id, name, device_key_hash, is_trusted, last_seen_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6);
`
	if device.CreatedAt.IsZero() {
		device.CreatedAt = time.Now()
	}
	_, err := r.db.ExecContext(ctx, query, device.ID, device.Name, device.DeviceKeyHash, device.IsTrusted, device.LastSeenAt, device.CreatedAt)
	if err != nil {
		return fmt.Errorf("postgres create device: %w", err)
	}
	return nil
}

func (r *DeviceRepository) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	const query = `
SELECT id, name, device_key_hash, is_trusted, last_seen_at, created_at
FROM authorized_devices
WHERE id = $1;
`
	var d domain.Device
	err := r.db.QueryRowContext(ctx, query, id).Scan(&d.ID, &d.Name, &d.DeviceKeyHash, &d.IsTrusted, &d.LastSeenAt, &d.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDeviceNotFound
		}
		return nil, fmt.Errorf("postgres get device by id: %w", err)
	}
	return &d, nil
}

func (r *DeviceRepository) GetByKeyHash(ctx context.Context, keyHash string) (*domain.Device, error) {
	const query = `
SELECT id, name, device_key_hash, is_trusted, last_seen_at, created_at
FROM authorized_devices
WHERE device_key_hash = $1;
`
	var d domain.Device
	err := r.db.QueryRowContext(ctx, query, keyHash).Scan(&d.ID, &d.Name, &d.DeviceKeyHash, &d.IsTrusted, &d.LastSeenAt, &d.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDeviceNotFound
		}
		return nil, fmt.Errorf("postgres get device by key hash: %w", err)
	}
	return &d, nil
}

func (r *DeviceRepository) Update(ctx context.Context, device *domain.Device) error {
	const query = `
UPDATE authorized_devices
SET name = $1, is_trusted = $2, last_seen_at = $3
WHERE id = $4;
`
	res, err := r.db.ExecContext(ctx, query, device.Name, device.IsTrusted, device.LastSeenAt, device.ID)
	if err != nil {
		return fmt.Errorf("postgres update device: %w", err)
	}
	rows, err := res.RowsAffected()
	if err == nil && rows == 0 {
		return domain.ErrDeviceNotFound
	}
	return nil
}

func (r *DeviceRepository) UpdateLastSeen(ctx context.Context, id string, lastSeen time.Time) error {
	const query = `
UPDATE authorized_devices
SET last_seen_at = $1
WHERE id = $2;
`
	_, err := r.db.ExecContext(ctx, query, lastSeen, id)
	if err != nil {
		return fmt.Errorf("postgres update device last seen: %w", err)
	}
	return nil
}

func (r *DeviceRepository) Count(ctx context.Context) (int, error) {
	const query = `SELECT COUNT(*) FROM authorized_devices;`
	var count int
	if err := r.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, fmt.Errorf("postgres count devices: %w", err)
	}
	return count, nil
}

func (r *DeviceRepository) List(ctx context.Context) ([]domain.Device, error) {
	const query = `
SELECT id, name, device_key_hash, is_trusted, last_seen_at, created_at
FROM authorized_devices
ORDER BY name ASC;
`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("postgres list devices: %w", err)
	}
	defer rows.Close()

	var devices []domain.Device
	for rows.Next() {
		var d domain.Device
		if err := rows.Scan(&d.ID, &d.Name, &d.DeviceKeyHash, &d.IsTrusted, &d.LastSeenAt, &d.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// SessionRepository implémente domain.SessionRepository pour PostgreSQL.
type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, session *domain.Session) error {
	const query = `
INSERT INTO user_sessions (id, user_id, device_id, expires_at, created_at)
VALUES ($1, $2, NULLIF($3, ''), $4, $5);
`
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now()
	}
	_, err := r.db.ExecContext(ctx, query, session.ID, session.UserID, session.DeviceID, session.ExpiresAt, session.CreatedAt)
	if err != nil {
		return fmt.Errorf("postgres create session: %w", err)
	}
	return nil
}

func (r *SessionRepository) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	const query = `
SELECT id, user_id, COALESCE(device_id, ''), expires_at, created_at
FROM user_sessions
WHERE id = $1;
`
	var s domain.Session
	err := r.db.QueryRowContext(ctx, query, id).Scan(&s.ID, &s.UserID, &s.DeviceID, &s.ExpiresAt, &s.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSessionNotFound
		}
		return nil, fmt.Errorf("postgres get session: %w", err)
	}
	return &s, nil
}

func (r *SessionRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM user_sessions WHERE id = $1;`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("postgres delete session: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	const query = `DELETE FROM user_sessions WHERE expires_at <= $1;`
	_, err := r.db.ExecContext(ctx, query, now)
	if err != nil {
		return fmt.Errorf("postgres delete expired sessions: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	const query = `DELETE FROM user_sessions WHERE user_id = $1;`
	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("postgres delete sessions by user: %w", err)
	}
	return nil
}
