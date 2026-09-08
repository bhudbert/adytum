package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"adytum/internal/shared/auth/domain"
	"adytum/internal/shared/sqlite"
)

// EnsureAuthSchema applique le schéma SQLite pour l'authentification et les appareils.
func EnsureAuthSchema(ctx context.Context, db *sql.DB) error {
	const schema = `
CREATE TABLE IF NOT EXISTS user_accounts (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS authorized_devices (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    device_key_hash TEXT NOT NULL,
    is_trusted BOOLEAN NOT NULL DEFAULT 1,
    last_seen_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_sessions (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES user_accounts(id) ON DELETE CASCADE,
    device_id TEXT REFERENCES authorized_devices(id) ON DELETE SET NULL,
    expires_at DATETIME NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON user_sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON user_sessions(expires_at);
CREATE INDEX IF NOT EXISTS idx_devices_key_hash ON authorized_devices(device_key_hash);
`
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("ensure auth schema sqlite: %w", err)
	}
	return nil
}

// UserRepository implémente domain.UserRepository pour SQLite.
type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	const query = `
INSERT INTO user_accounts (id, username, password_hash, created_at, updated_at)
VALUES (?, ?, ?, ?, ?);
`
	now := time.Now()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = now
	}
	_, err := r.db.ExecContext(ctx, query, user.ID, user.Username, user.PasswordHash, user.CreatedAt.Format(time.RFC3339), user.UpdatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("sqlite create user: %w", err)
	}
	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	const query = `
SELECT id, username, password_hash, created_at, updated_at
FROM user_accounts
WHERE id = ?;
`
	var u domain.User
	var createdAtRaw, updatedAtRaw any
	err := r.db.QueryRowContext(ctx, query, id).Scan(&u.ID, &u.Username, &u.PasswordHash, &createdAtRaw, &updatedAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("sqlite get user by id: %w", err)
	}
	u.CreatedAt = sqlite.ParseTime(createdAtRaw)
	u.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	return &u, nil
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	const query = `
SELECT id, username, password_hash, created_at, updated_at
FROM user_accounts
WHERE username = ?;
`
	var u domain.User
	var createdAtRaw, updatedAtRaw any
	err := r.db.QueryRowContext(ctx, query, username).Scan(&u.ID, &u.Username, &u.PasswordHash, &createdAtRaw, &updatedAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("sqlite get user by username: %w", err)
	}
	u.CreatedAt = sqlite.ParseTime(createdAtRaw)
	u.UpdatedAt = sqlite.ParseTime(updatedAtRaw)
	return &u, nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	const query = `
UPDATE user_accounts
SET username = ?, password_hash = ?, updated_at = ?
WHERE id = ?;
`
	user.UpdatedAt = time.Now()
	res, err := r.db.ExecContext(ctx, query, user.Username, user.PasswordHash, user.UpdatedAt.Format(time.RFC3339), user.ID)
	if err != nil {
		return fmt.Errorf("sqlite update user: %w", err)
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
		return 0, fmt.Errorf("sqlite count users: %w", err)
	}
	return count, nil
}

// DeviceRepository implémente domain.DeviceRepository pour SQLite.
type DeviceRepository struct {
	db *sql.DB
}

func NewDeviceRepository(db *sql.DB) *DeviceRepository {
	return &DeviceRepository{db: db}
}

func (r *DeviceRepository) Create(ctx context.Context, device *domain.Device) error {
	const query = `
INSERT INTO authorized_devices (id, name, device_key_hash, is_trusted, last_seen_at, created_at)
VALUES (?, ?, ?, ?, ?, ?);
`
	if device.CreatedAt.IsZero() {
		device.CreatedAt = time.Now()
	}
	var lastSeen any
	if device.LastSeenAt != nil {
		lastSeen = device.LastSeenAt.Format(time.RFC3339)
	}
	isTrustedInt := 0
	if device.IsTrusted {
		isTrustedInt = 1
	}
	_, err := r.db.ExecContext(ctx, query, device.ID, device.Name, device.DeviceKeyHash, isTrustedInt, lastSeen, device.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("sqlite create device: %w", err)
	}
	return nil
}

func (r *DeviceRepository) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	const query = `
SELECT id, name, device_key_hash, is_trusted, last_seen_at, created_at
FROM authorized_devices
WHERE id = ?;
`
	var d domain.Device
	var lastSeenRaw, createdAtRaw any
	var isTrustedInt int
	err := r.db.QueryRowContext(ctx, query, id).Scan(&d.ID, &d.Name, &d.DeviceKeyHash, &isTrustedInt, &lastSeenRaw, &createdAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDeviceNotFound
		}
		return nil, fmt.Errorf("sqlite get device by id: %w", err)
	}
	d.IsTrusted = isTrustedInt != 0
	d.CreatedAt = sqlite.ParseTime(createdAtRaw)
	if lastSeenRaw != nil {
		t := sqlite.ParseTime(lastSeenRaw)
		d.LastSeenAt = &t
	}
	return &d, nil
}

func (r *DeviceRepository) GetByKeyHash(ctx context.Context, keyHash string) (*domain.Device, error) {
	const query = `
SELECT id, name, device_key_hash, is_trusted, last_seen_at, created_at
FROM authorized_devices
WHERE device_key_hash = ?;
`
	var d domain.Device
	var lastSeenRaw, createdAtRaw any
	var isTrustedInt int
	err := r.db.QueryRowContext(ctx, query, keyHash).Scan(&d.ID, &d.Name, &d.DeviceKeyHash, &isTrustedInt, &lastSeenRaw, &createdAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrDeviceNotFound
		}
		return nil, fmt.Errorf("sqlite get device by key hash: %w", err)
	}
	d.IsTrusted = isTrustedInt != 0
	d.CreatedAt = sqlite.ParseTime(createdAtRaw)
	if lastSeenRaw != nil {
		t := sqlite.ParseTime(lastSeenRaw)
		d.LastSeenAt = &t
	}
	return &d, nil
}

func (r *DeviceRepository) Update(ctx context.Context, device *domain.Device) error {
	const query = `
UPDATE authorized_devices
SET name = ?, is_trusted = ?, last_seen_at = ?
WHERE id = ?;
`
	var lastSeen any
	if device.LastSeenAt != nil {
		lastSeen = device.LastSeenAt.Format(time.RFC3339)
	}
	isTrustedInt := 0
	if device.IsTrusted {
		isTrustedInt = 1
	}
	res, err := r.db.ExecContext(ctx, query, device.Name, isTrustedInt, lastSeen, device.ID)
	if err != nil {
		return fmt.Errorf("sqlite update device: %w", err)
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
SET last_seen_at = ?
WHERE id = ?;
`
	_, err := r.db.ExecContext(ctx, query, lastSeen.Format(time.RFC3339), id)
	if err != nil {
		return fmt.Errorf("sqlite update device last seen: %w", err)
	}
	return nil
}

func (r *DeviceRepository) Count(ctx context.Context) (int, error) {
	const query = `SELECT COUNT(*) FROM authorized_devices;`
	var count int
	if err := r.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, fmt.Errorf("sqlite count devices: %w", err)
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
		return nil, fmt.Errorf("sqlite list devices: %w", err)
	}
	defer rows.Close()

	var devices []domain.Device
	for rows.Next() {
		var d domain.Device
		var lastSeenRaw, createdAtRaw any
		var isTrustedInt int
		if err := rows.Scan(&d.ID, &d.Name, &d.DeviceKeyHash, &isTrustedInt, &lastSeenRaw, &createdAtRaw); err != nil {
			return nil, fmt.Errorf("scan device sqlite: %w", err)
		}
		d.IsTrusted = isTrustedInt != 0
		d.CreatedAt = sqlite.ParseTime(createdAtRaw)
		if lastSeenRaw != nil {
			t := sqlite.ParseTime(lastSeenRaw)
			d.LastSeenAt = &t
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// SessionRepository implémente domain.SessionRepository pour SQLite.
type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(ctx context.Context, session *domain.Session) error {
	const query = `
INSERT INTO user_sessions (id, user_id, device_id, expires_at, created_at)
VALUES (?, ?, NULLIF(?, ''), ?, ?);
`
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now()
	}
	_, err := r.db.ExecContext(ctx, query, session.ID, session.UserID, session.DeviceID, session.ExpiresAt.Format(time.RFC3339), session.CreatedAt.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("sqlite create session: %w", err)
	}
	return nil
}

func (r *SessionRepository) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	const query = `
SELECT id, user_id, COALESCE(device_id, ''), expires_at, created_at
FROM user_sessions
WHERE id = ?;
`
	var s domain.Session
	var expiresAtRaw, createdAtRaw any
	err := r.db.QueryRowContext(ctx, query, id).Scan(&s.ID, &s.UserID, &s.DeviceID, &expiresAtRaw, &createdAtRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrSessionNotFound
		}
		return nil, fmt.Errorf("sqlite get session: %w", err)
	}
	s.ExpiresAt = sqlite.ParseTime(expiresAtRaw)
	s.CreatedAt = sqlite.ParseTime(createdAtRaw)
	return &s, nil
}

func (r *SessionRepository) Delete(ctx context.Context, id string) error {
	const query = `DELETE FROM user_sessions WHERE id = ?;`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("sqlite delete session: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	const query = `DELETE FROM user_sessions WHERE expires_at <= ?;`
	_, err := r.db.ExecContext(ctx, query, now.Format(time.RFC3339))
	if err != nil {
		return fmt.Errorf("sqlite delete expired sessions: %w", err)
	}
	return nil
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, userID string) error {
	const query = `DELETE FROM user_sessions WHERE user_id = ?;`
	_, err := r.db.ExecContext(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("sqlite delete sessions by user: %w", err)
	}
	return nil
}
