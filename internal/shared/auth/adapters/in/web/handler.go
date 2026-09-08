package web

import (
	"net/http"
	"strings"

	"adytum/internal/shared/auth/application"
	"adytum/internal/shared/auth/domain"
)

// AuthHandler gère les requêtes HTTP de connexion, déconnexion et enrôlement de machine.
type AuthHandler struct {
	authService *application.AuthService
	renderer    ViewRenderer
}

func NewAuthHandler(authService *application.AuthService, renderer ViewRenderer) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		renderer:    renderer,
	}
}

// LoginPage affiche la mire de connexion si la machine est autorisée.
func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	// Vérifier si une session est déjà valide
	rawDeviceKey := ExtractDeviceKey(r)
	if sessionCookie, err := r.Cookie(SessionCookieName); err == nil && sessionCookie.Value != "" {
		if _, _, err := h.authService.ValidateSession(r.Context(), sessionCookie.Value, rawDeviceKey); err == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
	}

	device, _ := domain.DeviceFromContext(r.Context())
	data := map[string]any{
		"Title":  "Connexion - Adytum",
		"Device": device,
		"Error":  "",
	}

	if h.renderer != nil {
		if err := h.renderer.Render(w, "login", data); err == nil {
			return
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!DOCTYPE html><html><body><h1>Connexion</h1><form method="POST" action="/login"><input name="username" placeholder="Identifiant"/><input type="password" name="password" placeholder="Mot de passe"/><button type="submit">Se connecter</button></form></body></html>`))
}

// LoginSubmit valide les identifiants et installe le cookie de session éphémère (sans Max-Age ni Expires).
func (h *AuthHandler) LoginSubmit(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")
	rawDeviceKey := ExtractDeviceKey(r)

	session, _, device, err := h.authService.Authenticate(r.Context(), username, password, rawDeviceKey)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		errorMsg := "Nom d'utilisateur ou mot de passe incorrect."
		if err == domain.ErrDeviceUnauthorized {
			errorMsg = "Machine non reconnue ou non autorisée."
		}

		if h.renderer != nil {
			data := map[string]any{
				"Title":    "Connexion - Adytum",
				"Device":   device,
				"Error":    errorMsg,
				"Username": username,
			}
			if err := h.renderer.Render(w, "login", data); err == nil {
				return
			}
		}

		http.Error(w, errorMsg, http.StatusUnprocessableEntity)
		return
	}

	// Poser le cookie de session éphémère (Cookie de Session pur : PAS de Max-Age, PAS de Expires)
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    session.ID,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	// Si la clé machine a été fournie dans le formulaire et n'était pas en cookie, on l'installe
	if formKey := r.FormValue("device_key"); formKey != "" {
		http.SetCookie(w, &http.Cookie{
			Name:     DeviceCookieName,
			Value:    formKey,
			Path:     "/",
			MaxAge:   365 * 24 * 3600,
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})
	}

	// Redirection plein écran si HTMX, sinon redirection 303 classique
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Logout révoque la session en base et efface le cookie HTTP.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if sessionCookie, err := r.Cookie(SessionCookieName); err == nil && sessionCookie.Value != "" {
		_ = h.authService.Logout(r.Context(), sessionCookie.Value)
	}

	// Effacer le cookie de session
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", "/login")
		w.WriteHeader(http.StatusOK)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// EnrollDevice traite la soumission d'une clé d'appareil depuis l'écran bloquant.
func (h *AuthHandler) EnrollDevice(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	key := strings.TrimSpace(r.FormValue("device_key"))
	if key == "" {
		h.renderEnrollError(w, "Veuillez renseigner une clé d'appareil valide.")
		return
	}

	_, err := h.authService.ValidateDevice(r.Context(), key)
	if err != nil {
		h.renderEnrollError(w, "Clé d'appareil invalide ou machine non approuvée.")
		return
	}

	// Installer le cookie longue durée persistant pour cette machine
	http.SetCookie(w, &http.Cookie{
		Name:     DeviceCookieName,
		Value:    key,
		Path:     "/",
		MaxAge:   365 * 24 * 3600,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (h *AuthHandler) renderEnrollError(w http.ResponseWriter, errMsg string) {
	w.WriteHeader(http.StatusForbidden)
	if h.renderer != nil {
		data := map[string]any{
			"Title": "Machine non reconnue - Adytum",
			"Error": errMsg,
		}
		if err := h.renderer.Render(w, "unauthorized_device", data); err == nil {
			return
		}
	}
	http.Error(w, errMsg, http.StatusForbidden)
}
