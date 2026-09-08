package domain

import "errors"

var (
	ErrInvalidCredentials = errors.New("identifiants invalides")
	ErrUserNotFound       = errors.New("utilisateur non trouvé")
	ErrDeviceUnauthorized = errors.New("machine non reconnue ou non autorisée")
	ErrDeviceNotFound     = errors.New("appareil non trouvé")
	ErrSessionExpired     = errors.New("session expirée")
	ErrSessionNotFound    = errors.New("session non trouvée")
	ErrDeviceMismatch     = errors.New("la session ne correspond pas à cette machine")
	ErrEmptyUsername      = errors.New("le nom d'utilisateur est requis")
	ErrEmptyPassword      = errors.New("le mot de passe est requis")
	ErrEmptyDeviceKey     = errors.New("la clé d'appareil est requise")
)
