package sqlite

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"adytum/internal/shared/auth/domain"
	_ "modernc.org/sqlite"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite in memory: %v", err)
	}
	ctx := context.Background()
	if err := EnsureAuthSchema(ctx, db); err != nil {
		t.Fatalf("failed to ensure auth schema: %v", err)
	}
	return db
}

func TestSQLiteUserRepository(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := NewUserRepository(db)

	u := &domain.User{
		ID:           "u-1",
		Username:     "alice",
		PasswordHash: "hashedpwd123",
	}

	if err := repo.Create(ctx, u); err != nil {
		t.Fatalf("create user: %v", err)
	}

	count, err := repo.Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("expected count 1, got %d (err: %v)", count, err)
	}

	byName, err := repo.GetByUsername(ctx, "alice")
	if err != nil {
		t.Fatalf("get by username: %v", err)
	}
	if byName.ID != "u-1" || byName.Username != "alice" {
		t.Fatalf("mismatched user: %+v", byName)
	}

	byID, err := repo.GetByID(ctx, "u-1")
	if err != nil {
		t.Fatalf("get by id: %v", err)
	}
	if byID.Username != "alice" {
		t.Fatalf("expected username alice, got %s", byID.Username)
	}

	byID.PasswordHash = "newhash"
	if err := repo.Update(ctx, byID); err != nil {
		t.Fatalf("update user: %v", err)
	}

	updated, err := repo.GetByID(ctx, "u-1")
	if err != nil || updated.PasswordHash != "newhash" {
		t.Fatalf("expected updated password hash, got %v (err: %v)", updated, err)
	}

	_, err = repo.GetByUsername(ctx, "nonexistent")
	if err != domain.ErrUserNotFound {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}
}

func TestSQLiteDeviceRepository(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	repo := NewDeviceRepository(db)

	now := time.Now()
	dev := &domain.Device{
		ID:            "dev-1",
		Name:          "Laptop Bruno",
		DeviceKeyHash: "sha256_hash_value",
		IsTrusted:     true,
		LastSeenAt:    &now,
	}

	if err := repo.Create(ctx, dev); err != nil {
		t.Fatalf("create device: %v", err)
	}

	count, err := repo.Count(ctx)
	if err != nil || count != 1 {
		t.Fatalf("expected count 1, got %d (err: %v)", count, err)
	}

	byHash, err := repo.GetByKeyHash(ctx, "sha256_hash_value")
	if err != nil {
		t.Fatalf("get by key hash: %v", err)
	}
	if byHash.ID != "dev-1" || !byHash.IsTrusted {
		t.Fatalf("unexpected device: %+v", byHash)
	}

	byID, err := repo.GetByID(ctx, "dev-1")
	if err != nil || byID.Name != "Laptop Bruno" {
		t.Fatalf("unexpected device by id: %+v", byID)
	}

	newSeen := now.Add(time.Hour)
	if err := repo.UpdateLastSeen(ctx, "dev-1", newSeen); err != nil {
		t.Fatalf("update last seen: %v", err)
	}

	list, err := repo.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("expected list of 1, got %d (err: %v)", len(list), err)
	}
}

func TestSQLiteSessionRepository(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	ctx := context.Background()
	userRepo := NewUserRepository(db)
	devRepo := NewDeviceRepository(db)
	sessRepo := NewSessionRepository(db)

	_ = userRepo.Create(ctx, &domain.User{ID: "u-1", Username: "bruno", PasswordHash: "pwd"})
	_ = devRepo.Create(ctx, &domain.Device{ID: "d-1", Name: "PC", DeviceKeyHash: "hash", IsTrusted: true})

	exp := time.Now().Add(2 * time.Hour)
	sess := &domain.Session{
		ID:        "s-1",
		UserID:    "u-1",
		DeviceID:  "d-1",
		ExpiresAt: exp,
	}

	if err := sessRepo.Create(ctx, sess); err != nil {
		t.Fatalf("create session: %v", err)
	}

	got, err := sessRepo.GetByID(ctx, "s-1")
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if got.UserID != "u-1" || got.DeviceID != "d-1" {
		t.Fatalf("unexpected session: %+v", got)
	}

	// Delete expired
	if err := sessRepo.DeleteExpired(ctx, exp.Add(time.Minute)); err != nil {
		t.Fatalf("delete expired: %v", err)
	}

	_, err = sessRepo.GetByID(ctx, "s-1")
	if err != domain.ErrSessionNotFound {
		t.Fatalf("expected ErrSessionNotFound, got %v", err)
	}
}
