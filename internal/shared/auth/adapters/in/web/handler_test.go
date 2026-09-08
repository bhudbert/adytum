package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"adytum/internal/shared/auth/application"
	"adytum/internal/shared/auth/domain"
)

type mockRenderer struct{}

func (m *mockRenderer) Render(w http.ResponseWriter, name string, data any) error {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte("rendered: " + name))
	return nil
}

// In-memory repositories
type testUserRepo struct {
	users map[string]*domain.User
}

func (r *testUserRepo) Create(ctx context.Context, u *domain.User) error { r.users[u.ID] = u; return nil }
func (r *testUserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	if u, ok := r.users[id]; ok {
		return u, nil
	}
	return nil, domain.ErrUserNotFound
}
func (r *testUserRepo) GetByUsername(ctx context.Context, un string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Username == un {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}
func (r *testUserRepo) Update(ctx context.Context, u *domain.User) error { r.users[u.ID] = u; return nil }
func (r *testUserRepo) Count(ctx context.Context) (int, error)             { return len(r.users), nil }

type testDeviceRepo struct {
	devices map[string]*domain.Device
}

func (r *testDeviceRepo) Create(ctx context.Context, d *domain.Device) error {
	r.devices[d.ID] = d
	return nil
}
func (r *testDeviceRepo) GetByID(ctx context.Context, id string) (*domain.Device, error) {
	if d, ok := r.devices[id]; ok {
		return d, nil
	}
	return nil, domain.ErrDeviceNotFound
}
func (r *testDeviceRepo) GetByKeyHash(ctx context.Context, kh string) (*domain.Device, error) {
	for _, d := range r.devices {
		if d.DeviceKeyHash == kh {
			return d, nil
		}
	}
	return nil, domain.ErrDeviceNotFound
}
func (r *testDeviceRepo) Update(ctx context.Context, d *domain.Device) error {
	r.devices[d.ID] = d
	return nil
}
func (r *testDeviceRepo) UpdateLastSeen(ctx context.Context, id string, ls time.Time) error {
	return nil
}
func (r *testDeviceRepo) Count(ctx context.Context) (int, error) { return len(r.devices), nil }
func (r *testDeviceRepo) List(ctx context.Context) ([]domain.Device, error) {
	var l []domain.Device
	for _, d := range r.devices {
		l = append(l, *d)
	}
	return l, nil
}

type testSessionRepo struct {
	sessions map[string]*domain.Session
}

func (r *testSessionRepo) Create(ctx context.Context, s *domain.Session) error {
	r.sessions[s.ID] = s
	return nil
}
func (r *testSessionRepo) GetByID(ctx context.Context, id string) (*domain.Session, error) {
	if s, ok := r.sessions[id]; ok {
		return s, nil
	}
	return nil, domain.ErrSessionNotFound
}
func (r *testSessionRepo) Delete(ctx context.Context, id string) error {
	delete(r.sessions, id)
	return nil
}
func (r *testSessionRepo) DeleteExpired(ctx context.Context, now time.Time) error { return nil }
func (r *testSessionRepo) DeleteByUserID(ctx context.Context, uid string) error   { return nil }

func setupTestAuth(t *testing.T) (*application.AuthService, *AuthMiddleware, *AuthHandler) {
	userRepo := &testUserRepo{users: make(map[string]*domain.User)}
	devRepo := &testDeviceRepo{devices: make(map[string]*domain.Device)}
	sessRepo := &testSessionRepo{sessions: make(map[string]*domain.Session)}
	svc := application.NewAuthService(userRepo, devRepo, sessRepo)

	ctx := context.Background()
	_, _ = svc.BootstrapDevice(ctx, "trusted-key-123", "PC Fixe")
	_, _ = svc.BootstrapAdmin(ctx, "bruno", "password123")

	renderer := &mockRenderer{}
	mw := NewAuthMiddleware(svc, renderer)
	h := NewAuthHandler(svc, renderer)
	return svc, mw, h
}

func TestWebAuthFlow(t *testing.T) {
	svc, mw, h := setupTestAuth(t)
	ctx := context.Background()

	// Handler protégé factice
	protectedH := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, ok := domain.UserFromContext(r.Context())
		if !ok || u == nil {
			t.Errorf("expected user in context")
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("protected content"))
	})

	stack := mw.Middleware(protectedH)

	// 1. Accès à une route protégée sans clé machine -> 403 Forbidden
	t.Run("No device key results in 403", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/dashboard", nil)
		w := httptest.NewRecorder()
		stack.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403, got %d", w.Code)
		}
	})

	// 2. Accès avec clé machine valide mais sans session -> Redirection 303 vers /login
	t.Run("Valid device but no session redirects to login", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/dashboard", nil)
		req.AddCookie(&http.Cookie{Name: DeviceCookieName, Value: "trusted-key-123"})
		w := httptest.NewRecorder()
		stack.ServeHTTP(w, req)
		if w.Code != http.StatusSeeOther {
			t.Fatalf("expected 303, got %d", w.Code)
		}
		if loc := w.Header().Get("Location"); loc != "/login" {
			t.Fatalf("expected Location /login, got %s", loc)
		}
	})

	// 3. Requête HTMX sans session -> HX-Redirect: /login
	t.Run("HTMX request without session returns HX-Redirect", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/dashboard", nil)
		req.AddCookie(&http.Cookie{Name: DeviceCookieName, Value: "trusted-key-123"})
		req.Header.Set("HX-Request", "true")
		w := httptest.NewRecorder()
		stack.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		if redir := w.Header().Get("HX-Redirect"); redir != "/login" {
			t.Fatalf("expected HX-Redirect /login, got %s", redir)
		}
	})

	// 4. Soumission Login valide -> Cookie de session posé sans Max-Age ni Expires
	t.Run("Login submit success sets session cookie without Max-Age", func(t *testing.T) {
		form := url.Values{}
		form.Set("username", "bruno")
		form.Set("password", "password123")
		form.Set("device_key", "trusted-key-123")

		req := httptest.NewRequest("POST", "/login", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.LoginSubmit(w, req)

		if w.Code != http.StatusSeeOther {
			t.Fatalf("expected 303, got %d", w.Code)
		}

		cookies := w.Result().Cookies()
		var sessionCookie *http.Cookie
		for _, c := range cookies {
			if c.Name == SessionCookieName {
				sessionCookie = c
				break
			}
		}

		if sessionCookie == nil {
			t.Fatalf("expected session cookie to be set")
		}
		if sessionCookie.MaxAge != 0 {
			t.Errorf("session cookie must NOT have Max-Age, got %d", sessionCookie.MaxAge)
		}
		if !sessionCookie.Expires.IsZero() {
			t.Errorf("session cookie must NOT have Expires, got %v", sessionCookie.Expires)
		}
	})

	// 5. Accès avec session valide -> 200 OK
	t.Run("Access with valid session succeeds", func(t *testing.T) {
		sess, _, _, err := svc.Authenticate(ctx, "bruno", "password123", "trusted-key-123")
		if err != nil {
			t.Fatalf("auth failed: %v", err)
		}

		req := httptest.NewRequest("GET", "/dashboard", nil)
		req.AddCookie(&http.Cookie{Name: DeviceCookieName, Value: "trusted-key-123"})
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: sess.ID})

		w := httptest.NewRecorder()
		stack.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d (body: %s)", w.Code, w.Body.String())
		}
	})

	// 6. Logout efface la session
	t.Run("Logout clears session", func(t *testing.T) {
		sess, _, _, _ := svc.Authenticate(ctx, "bruno", "password123", "trusted-key-123")
		req := httptest.NewRequest("POST", "/logout", nil)
		req.AddCookie(&http.Cookie{Name: SessionCookieName, Value: sess.ID})
		w := httptest.NewRecorder()
		h.Logout(w, req)

		if w.Code != http.StatusSeeOther {
			t.Fatalf("expected 303, got %d", w.Code)
		}

		cookies := w.Result().Cookies()
		var sessionCookie *http.Cookie
		for _, c := range cookies {
			if c.Name == SessionCookieName {
				sessionCookie = c
				break
			}
		}
		if sessionCookie == nil || sessionCookie.MaxAge >= 0 {
			t.Fatalf("session cookie should be deleted (MaxAge < 0)")
		}
	})

	// 7. Enrôlement de machine valide
	t.Run("Enroll device sets persistent cookie", func(t *testing.T) {
		form := url.Values{}
		form.Set("device_key", "trusted-key-123")
		req := httptest.NewRequest("POST", "/auth/device-enroll", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.EnrollDevice(w, req)

		if w.Code != http.StatusSeeOther {
			t.Fatalf("expected 303, got %d", w.Code)
		}

		cookies := w.Result().Cookies()
		var devCookie *http.Cookie
		for _, c := range cookies {
			if c.Name == DeviceCookieName {
				devCookie = c
				break
			}
		}
		if devCookie == nil || devCookie.Value != "trusted-key-123" {
			t.Fatalf("expected persistent device cookie to be set")
		}
	})
}
