package application

import (
	"context"
	"testing"
	"time"

	"adytum/internal/shared/auth/domain"
)

// In-memory repositories for AuthService unit tests

type memUserRepo struct {
	users map[string]*domain.User
}

func newMemUserRepo() *memUserRepo {
	return &memUserRepo{users: make(map[string]*domain.User)}
}

func (r *memUserRepo) Create(ctx context.Context, u *domain.User) error {
	r.users[u.ID] = u
	return nil
}
func (r *memUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, domain.ErrUserNotFound
	}
	return u, nil
}
func (r *memUserRepo) GetByUsername(ctx context.Context, username string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}
func (r *memUserRepo) Update(ctx context.Context, u *domain.User) error {
	r.users[u.ID] = u
	return nil
}
func (r *memUserRepo) Count(ctx context.Context) (int, error) {
	return len(r.users), nil
}

type memDeviceRepo struct {
	devices map[string]*domain.Device
}

func newMemDeviceRepo() *memDeviceRepo {
	return &memDeviceRepo{devices: make(map[string]*domain.Device)}
}

func (r *memDeviceRepo) Create(ctx context.Context, d *domain.Device) error {
	r.devices[d.ID] = d
	return nil
}
func (r *memDeviceRepo) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	d, ok := r.devices[id]
	if !ok {
		return nil, domain.ErrDeviceNotFound
	}
	return d, nil
}
func (r *memDeviceRepo) GetByKeyHash(ctx context.Context, keyHash string) (*domain.Device, error) {
	for _, d := range r.devices {
		if d.DeviceKeyHash == keyHash {
			return d, nil
		}
	}
	return nil, domain.ErrDeviceNotFound
}
func (r *memDeviceRepo) Update(ctx context.Context, d *domain.Device) error {
	r.devices[d.ID] = d
	return nil
}
func (r *memDeviceRepo) UpdateLastSeen(ctx context.Context, id string, lastSeen time.Time) error {
	if d, ok := r.devices[id]; ok {
		d.LastSeenAt = &lastSeen
	}
	return nil
}
func (r *memDeviceRepo) Count(ctx context.Context) (int, error) {
	return len(r.devices), nil
}
func (r *memDeviceRepo) List(ctx context.Context) ([]domain.Device, error) {
	var list []domain.Device
	for _, d := range r.devices {
		list = append(list, *d)
	}
	return list, nil
}

type memSessionRepo struct {
	sessions map[string]*domain.Session
}

func newMemSessionRepo() *memSessionRepo {
	return &memSessionRepo{sessions: make(map[string]*domain.Session)}
}

func (r *memSessionRepo) Create(ctx context.Context, s *domain.Session) error {
	r.sessions[s.ID] = s
	return nil
}
func (r *memSessionRepo) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	s, ok := r.sessions[id]
	if !ok {
		return nil, domain.ErrSessionNotFound
	}
	return s, nil
}
func (r *memSessionRepo) Delete(ctx context.Context, id string) error {
	delete(r.sessions, id)
	return nil
}
func (r *memSessionRepo) DeleteExpired(ctx context.Context, now time.Time) error {
	for id, s := range r.sessions {
		if s.IsExpired(now) {
			delete(r.sessions, id)
		}
	}
	return nil
}
func (r *memSessionRepo) DeleteByUserID(ctx context.Context, userID string) error {
	for id, s := range r.sessions {
		if s.UserID == userID {
			delete(r.sessions, id)
		}
	}
	return nil
}

func TestAuthService(t *testing.T) {
	ctx := context.Background()
	userRepo := newMemUserRepo()
	devRepo := newMemDeviceRepo()
	sessRepo := newMemSessionRepo()
	svc := NewAuthService(userRepo, devRepo, sessRepo)

	// 1. Bootstrap Device and Admin
	dev, err := svc.BootstrapDevice(ctx, "secret-device-key", "Laptop Bruno")
	if err != nil || dev == nil {
		t.Fatalf("bootstrap device: %v", err)
	}

	admin, err := svc.BootstrapAdmin(ctx, "bruno", "supersecret123")
	if err != nil || admin == nil {
		t.Fatalf("bootstrap admin: %v", err)
	}

	// 2. Authenticate with valid credentials and valid device
	sess, u, d, err := svc.Authenticate(ctx, "bruno", "supersecret123", "secret-device-key")
	if err != nil {
		t.Fatalf("authenticate valid: %v", err)
	}
	if u.ID != admin.ID || d.ID != dev.ID {
		t.Fatalf("mismatched user or device on authenticate: %+v, %+v", u, d)
	}
	if sess.DeviceID != dev.ID || sess.UserID != admin.ID {
		t.Fatalf("mismatched session bindings: %+v", sess)
	}
	if sess.ExpiresAt.Before(time.Now().Add(1 * time.Hour)) {
		t.Fatalf("session should expire in ~2 hours, got: %v", sess.ExpiresAt)
	}

	// 3. Authenticate with invalid password
	_, _, _, err = svc.Authenticate(ctx, "bruno", "wrongpassword", "secret-device-key")
	if err != domain.ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got: %v", err)
	}

	// 4. Authenticate with unknown machine
	_, _, _, err = svc.Authenticate(ctx, "bruno", "supersecret123", "unknown-device-key")
	if err != domain.ErrDeviceUnauthorized {
		t.Fatalf("expected ErrDeviceUnauthorized, got: %v", err)
	}

	// 5. Authenticate with untrusted machine
	_, _ = svc.BootstrapDevice(ctx, "untrusted-key", "Rogue Machine")
	untrustedHash := HashDeviceKey("untrusted-key")
	untrustedDev, _ := devRepo.GetByKeyHash(ctx, untrustedHash)
	untrustedDev.IsTrusted = false

	_, _, _, err = svc.Authenticate(ctx, "bruno", "supersecret123", "untrusted-key")
	if err != domain.ErrDeviceUnauthorized {
		t.Fatalf("expected ErrDeviceUnauthorized for untrusted device, got: %v", err)
	}

	// 6. ValidateSession valid
	valUser, valDev, err := svc.ValidateSession(ctx, sess.ID, "secret-device-key")
	if err != nil {
		t.Fatalf("validate session valid: %v", err)
	}
	if valUser.ID != admin.ID || valDev.ID != dev.ID {
		t.Fatalf("mismatched validated user/dev: %+v, %+v", valUser, valDev)
	}

	// 7. ValidateSession with expired session
	sess.ExpiresAt = time.Now().Add(-10 * time.Minute)
	_, _, err = svc.ValidateSession(ctx, sess.ID, "secret-device-key")
	if err != domain.ErrSessionExpired {
		t.Fatalf("expected ErrSessionExpired, got: %v", err)
	}

	// 8. Logout
	newSess, _, _, _ := svc.Authenticate(ctx, "bruno", "supersecret123", "secret-device-key")
	if err := svc.Logout(ctx, newSess.ID); err != nil {
		t.Fatalf("logout: %v", err)
	}
	_, _, err = svc.ValidateSession(ctx, newSess.ID, "secret-device-key")
	if err != domain.ErrSessionNotFound {
		t.Fatalf("expected ErrSessionNotFound after logout, got: %v", err)
	}
}
