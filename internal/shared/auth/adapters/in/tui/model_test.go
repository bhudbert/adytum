package tui

import (
	"context"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"adytum/internal/shared/auth/application"
	"adytum/internal/shared/auth/domain"
)

type mockUserRepo struct{}

func (m *mockUserRepo) Create(ctx context.Context, u *domain.User) error              { return nil }
func (m *mockUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) { return nil, nil }
func (m *mockUserRepo) GetByUsername(ctx context.Context, un string) (*domain.User, error) {
	if un == "admin" {
		h, _ := application.HashPassword("secret")
		return &domain.User{ID: "u-1", Username: "admin", PasswordHash: h}, nil
	}
	return nil, domain.ErrUserNotFound
}
func (m *mockUserRepo) Update(ctx context.Context, u *domain.User) error { return nil }
func (m *mockUserRepo) Count(ctx context.Context) (int, error)          { return 1, nil }

type mockDeviceRepo struct{}

func (m *mockDeviceRepo) Create(ctx context.Context, d *domain.Device) error { return nil }
func (m *mockDeviceRepo) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	return nil, nil
}
func (m *mockDeviceRepo) GetByKeyHash(ctx context.Context, kh string) (*domain.Device, error) {
	if kh == application.HashDeviceKey("my-device-key") {
		return &domain.Device{ID: "d-1", Name: "My Machine", IsTrusted: true}, nil
	}
	return nil, domain.ErrDeviceNotFound
}
func (m *mockDeviceRepo) Update(ctx context.Context, d *domain.Device) error { return nil }
func (m *mockDeviceRepo) UpdateLastSeen(ctx context.Context, id string, ls time.Time) error {
	return nil
}
func (m *mockDeviceRepo) Count(ctx context.Context) (int, error)            { return 1, nil }
func (m *mockDeviceRepo) List(ctx context.Context) ([]domain.Device, error) { return nil, nil }

type mockSessionRepo struct{}

func (m *mockSessionRepo) Create(ctx context.Context, s *domain.Session) error { return nil }
func (m *mockSessionRepo) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) Delete(ctx context.Context, id string) error               { return nil }
func (m *mockSessionRepo) DeleteExpired(ctx context.Context, now time.Time) error   { return nil }
func (m *mockSessionRepo) DeleteByUserID(ctx context.Context, uid string) error      { return nil }

func TestTUIUnauthorizedModel(t *testing.T) {
	m := NewUnauthorizedDeviceModel()
	m.SetSize(100, 30)

	view := m.View()
	if view == "" {
		t.Fatalf("expected non-empty view")
	}

	shortcuts := m.Shortcuts()
	if len(shortcuts) == 0 {
		t.Errorf("expected shortcuts")
	}

	if m.IsTyping() {
		t.Errorf("expected IsTyping false")
	}

	// Quit on q
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Errorf("expected quit cmd on q")
	}
}

func TestTUILoginModel(t *testing.T) {
	authSvc := application.NewAuthService(&mockUserRepo{}, &mockDeviceRepo{}, &mockSessionRepo{})
	dev := &domain.Device{ID: "d-1", Name: "My Machine", IsTrusted: true}

	m := NewLoginModel(authSvc, "my-device-key", dev)
	m.SetSize(100, 30)

	view := m.View()
	if view == "" {
		t.Fatalf("expected non-empty view")
	}

	if !m.IsTyping() {
		t.Errorf("expected IsTyping true")
	}

	// Switch focus with Tab
	_, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	if m.focusIndex != 1 {
		t.Errorf("expected focus on password input (1), got %d", m.focusIndex)
	}

	m.SetAuthError(domain.ErrInvalidCredentials)
	if m.errMsg != "Identifiants invalides." {
		t.Errorf("expected translated error message, got %s", m.errMsg)
	}
}
