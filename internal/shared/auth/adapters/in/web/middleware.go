package web

import (
	"net/http"
	"strings"

	"adytum/internal/shared/auth/application"
	"adytum/internal/shared/auth/domain"
)

const (
	SessionCookieName = "adytum_session"
	DeviceCookieName  = "adytum_device"
	DeviceHeaderName  = "X-Device-Key"
)

// ViewRenderer représente l'interface de rendu des vues HTML.
type ViewRenderer interface {
	Render(w http.ResponseWriter, name string, data any) error
}

// AuthMiddleware protège l'ensemble des routes HTTP par contrôle machine (device whitelisting) et session éphémère.
type AuthMiddleware struct {
	authService *application.AuthService
	renderer    ViewRenderer
}

func NewAuthMiddleware(authService *application.AuthService, renderer ViewRenderer) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
		renderer:    renderer,
	}
}

// ExtractDeviceKey extrait la clé brute de machine depuis le cookie, le header ou un paramètre d'URL.
func ExtractDeviceKey(r *http.Request) string {
	// 1. Paramètre de requête explicite (?device_key=...)
	if key := r.URL.Query().Get("device_key"); key != "" {
		return strings.TrimSpace(key)
	}

	// 2. Cookie persistant adytum_device
	if cookie, err := r.Cookie(DeviceCookieName); err == nil && strings.TrimSpace(cookie.Value) != "" {
		return strings.TrimSpace(cookie.Value)
	}

	// 3. Headers HTTP (X-Device-Key ou DEVICE_KEY)
	if h := r.Header.Get(DeviceHeaderName); h != "" {
		return strings.TrimSpace(h)
	}
	if h := r.Header.Get("DEVICE_KEY"); h != "" {
		return strings.TrimSpace(h)
	}

	// 4. Champ de formulaire éventuel
	if r.Method == http.MethodPost {
		if k := r.FormValue("device_key"); k != "" {
			return strings.TrimSpace(k)
		}
	}

	return ""
}

// Middleware retourne le wrapper HTTP de protection.
func (m *AuthMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// 1. Routes publiques exemptées (statiques, healthcheck, synchronisation Hub & Spoke M2M)
		if strings.HasPrefix(path, "/static/") || path == "/healthz" || strings.HasPrefix(path, "/api/v1/sync") {
			next.ServeHTTP(w, r)
			return
		}

		rawDeviceKey := ExtractDeviceKey(r)

		// Si une clé a été passée en query param (?device_key=...), on installe le cookie persistant
		if queryKey := r.URL.Query().Get("device_key"); queryKey != "" {
			http.SetCookie(w, &http.Cookie{
				Name:     DeviceCookieName,
				Value:    queryKey,
				Path:     "/",
				MaxAge:   365 * 24 * 3600,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
		}

		// 2. Contrôle par machine autorisée (Device Whitelisting)
		device, err := m.authService.ValidateDevice(r.Context(), rawDeviceKey)
		if err != nil {
			// Permettre l'accès au formulaire d'enregistrement de la clé machine
			if path == "/auth/device-enroll" {
				next.ServeHTTP(w, r)
				return
			}

			// Machine non reconnue : écran bloquant 403 Forbidden
			w.WriteHeader(http.StatusForbidden)
			if m.renderer != nil {
				data := map[string]any{
					"Title": "Machine non reconnue - Adytum",
					"Error": "Cette machine ou ce terminal n'est pas autorisé(e) à accéder à l'application.",
				}
				if err := m.renderer.Render(w, "unauthorized_device", data); err == nil {
					return
				}
			}
			http.Error(w, "403 Forbidden: Machine non reconnue / Appareil non autorisé", http.StatusForbidden)
			return
		}

		// Injecter l'appareil validé dans le contexte
		ctx := domain.WithDevice(r.Context(), device)
		r = r.WithContext(ctx)

		// 3. Routes d'authentification ouvertes aux machines reconnues (/login, /logout, /auth/device-enroll)
		if path == "/login" || path == "/logout" || path == "/auth/device-enroll" {
			next.ServeHTTP(w, r)
			return
		}

		// 4. Vérification de la session éphémère (durée de vie 2h max)
		sessionCookie, err := r.Cookie(SessionCookieName)
		if err != nil || strings.TrimSpace(sessionCookie.Value) == "" {
			m.handleUnauthenticated(w, r)
			return
		}

		user, _, err := m.authService.ValidateSession(ctx, sessionCookie.Value, rawDeviceKey)
		if err != nil {
			// Session invalide ou expirée : purge du cookie et redirection login
			http.SetCookie(w, &http.Cookie{
				Name:     SessionCookieName,
				Value:    "",
				Path:     "/",
				MaxAge:   -1,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
			m.handleUnauthenticated(w, r)
			return
		}

		// Injecter l'utilisateur dans le contexte et poursuivre
		ctx = domain.WithUser(ctx, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) handleUnauthenticated(w http.ResponseWriter, r *http.Request) {
	// Si requête HTMX : forcer la redirection plein écran via en-tête HX-Redirect
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusOK)
		return
	}

	// Requête classique du navigateur : redirection 303 See Other
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
