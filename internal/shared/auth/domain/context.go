package domain

import "context"

type contextKey string

const (
	userContextKey   contextKey = "adytum_auth_user"
	deviceContextKey contextKey = "adytum_auth_device"
)

// WithUser injecte l'utilisateur authentifié dans le contexte.
func WithUser(ctx context.Context, user *User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext récupère l'utilisateur depuis le contexte.
func UserFromContext(ctx context.Context) (*User, bool) {
	u, ok := ctx.Value(userContextKey).(*User)
	return u, ok && u != nil
}

// WithDevice injecte la machine autorisée dans le contexte.
func WithDevice(ctx context.Context, device *Device) context.Context {
	return context.WithValue(ctx, deviceContextKey, device)
}

// DeviceFromContext récupère la machine depuis le contexte.
func DeviceFromContext(ctx context.Context) (*Device, bool) {
	d, ok := ctx.Value(deviceContextKey).(*Device)
	return d, ok && d != nil
}
