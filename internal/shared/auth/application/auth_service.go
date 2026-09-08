package application

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"adytum/internal/shared/auth/domain"
)

const (
	// SessionDuration représente la durée de vie maximale d'une session (2 heures).
	SessionDuration = 2 * time.Hour
)

// AuthService orchestre les règles métier d'authentification, de contrôle des terminaux et de gestion des sessions.
type AuthService struct {
	userRepo    domain.UserRepository
	deviceRepo  domain.DeviceRepository
	sessionRepo domain.SessionRepository
}

func NewAuthService(
	userRepo domain.UserRepository,
	deviceRepo domain.DeviceRepository,
	sessionRepo domain.SessionRepository,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		deviceRepo:  deviceRepo,
		sessionRepo: sessionRepo,
	}
}

// HashDeviceKey calcule le hash SHA-256 hexadécimal de la clé d'appareil brute.
func HashDeviceKey(rawKey string) string {
	cleaned := strings.TrimSpace(rawKey)
	sum := sha256.Sum256([]byte(cleaned))
	return hex.EncodeToString(sum[:])
}

// HashPassword calcule le hash bcrypt du mot de passe.
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(bytes), nil
}

// VerifyPassword vérifie la concordance entre un hash bcrypt et un mot de passe en clair.
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func generateSecureToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		// En cas d'erreur de source d'entropie système, repli sur UUID v4
		return uuid.NewString()
	}
	return hex.EncodeToString(b)
}

// Authenticate vérifie la clé machine, l'identité de l'utilisateur et génère une session éphémère de 2h.
func (s *AuthService) Authenticate(ctx context.Context, username, password, rawDeviceKey string) (*domain.Session, *domain.User, *domain.Device, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, nil, nil, domain.ErrEmptyUsername
	}
	if password == "" {
		return nil, nil, nil, domain.ErrEmptyPassword
	}

	// 1. Validation de la machine autorisée
	device, err := s.ValidateDevice(ctx, rawDeviceKey)
	if err != nil {
		return nil, nil, nil, err
	}

	// 2. Recherche et vérification de l'utilisateur
	user, err := s.userRepo.GetByUsername(ctx, username)
	if err != nil {
		return nil, nil, nil, domain.ErrInvalidCredentials
	}

	if !VerifyPassword(user.PasswordHash, password) {
		return nil, nil, nil, domain.ErrInvalidCredentials
	}

	// 3. Création de la session éphémère (2 heures)
	now := time.Now()
	session := &domain.Session{
		ID:        generateSecureToken(),
		UserID:    user.ID,
		DeviceID:  device.ID,
		ExpiresAt: now.Add(SessionDuration),
		CreatedAt: now,
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, nil, nil, fmt.Errorf("create session: %w", err)
	}

	// 4. Mise à jour de l'horodatage d'activité de la machine
	_ = s.deviceRepo.UpdateLastSeen(ctx, device.ID, now)
	device.LastSeenAt = &now

	return session, user, device, nil
}

// ValidateSession vérifie la validité d'une session, l'échéance des 2h et la concordance avec l'appareil.
func (s *AuthService) ValidateSession(ctx context.Context, sessionID, rawDeviceKey string) (*domain.User, *domain.Device, error) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, nil, domain.ErrSessionNotFound
	}

	// 1. Contrôle préalable de la machine
	device, err := s.ValidateDevice(ctx, rawDeviceKey)
	if err != nil {
		return nil, nil, err
	}

	// 2. Récupération de la session
	session, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return nil, nil, domain.ErrSessionNotFound
	}

	// 3. Vérification de la durée de vie (2h max)
	now := time.Now()
	if session.IsExpired(now) {
		_ = s.sessionRepo.Delete(ctx, sessionID)
		return nil, nil, domain.ErrSessionExpired
	}

	// 4. Vérification de la liaison session / machine
	if session.DeviceID != "" && session.DeviceID != device.ID {
		return nil, nil, domain.ErrDeviceMismatch
	}

	// 5. Récupération du profil utilisateur
	user, err := s.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, nil, domain.ErrUserNotFound
	}

	// 6. Rafraîchissement du last_seen de la machine
	_ = s.deviceRepo.UpdateLastSeen(ctx, device.ID, now)
	device.LastSeenAt = &now

	return user, device, nil
}

// ValidateDevice vérifie qu'une clé d'appareil correspond à une machine enregistrée et active (is_trusted = true).
func (s *AuthService) ValidateDevice(ctx context.Context, rawDeviceKey string) (*domain.Device, error) {
	rawDeviceKey = strings.TrimSpace(rawDeviceKey)
	if rawDeviceKey == "" {
		return nil, domain.ErrEmptyDeviceKey
	}

	keyHash := HashDeviceKey(rawDeviceKey)
	device, err := s.deviceRepo.GetByKeyHash(ctx, keyHash)
	if err != nil {
		return nil, domain.ErrDeviceUnauthorized
	}

	if !device.IsTrusted {
		return nil, domain.ErrDeviceUnauthorized
	}

	return device, nil
}

// Logout supprime la session spécifiée.
func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return nil
	}
	return s.sessionRepo.Delete(ctx, sessionID)
}

// BootstrapAdmin initialise le compte administrateur initial si absent.
func (s *AuthService) BootstrapAdmin(ctx context.Context, username, password string) (*domain.User, error) {
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		return nil, nil
	}

	existing, err := s.userRepo.GetByUsername(ctx, username)
	if err == nil && existing != nil {
		return existing, nil
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash admin password: %w", err)
	}

	now := time.Now()
	user := &domain.User{
		ID:           uuid.NewString(),
		Username:     username,
		PasswordHash: hash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create initial admin user: %w", err)
	}

	return user, nil
}

// BootstrapDevice enregistre la première machine autorisée si configurée.
func (s *AuthService) BootstrapDevice(ctx context.Context, rawDeviceKey, deviceName string) (*domain.Device, error) {
	rawDeviceKey = strings.TrimSpace(rawDeviceKey)
	if rawDeviceKey == "" {
		return nil, nil
	}

	deviceName = strings.TrimSpace(deviceName)
	if deviceName == "" {
		deviceName = "Machine Principale"
	}

	keyHash := HashDeviceKey(rawDeviceKey)
	existing, err := s.deviceRepo.GetByKeyHash(ctx, keyHash)
	if err == nil && existing != nil {
		return existing, nil
	}

	device := &domain.Device{
		ID:            uuid.NewString(),
		Name:          deviceName,
		DeviceKeyHash: keyHash,
		IsTrusted:     true,
		CreatedAt:     time.Now(),
	}

	if err := s.deviceRepo.Create(ctx, device); err != nil {
		return nil, fmt.Errorf("create initial authorized device: %w", err)
	}

	return device, nil
}
