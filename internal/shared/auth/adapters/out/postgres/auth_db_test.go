package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"adytum/internal/shared/auth/domain"
)

func TestPostgresUserRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	repo := NewUserRepository(db)

	t.Run("Create user", func(t *testing.T) {
		mock.ExpectExec("INSERT INTO user_accounts").
			WithArgs("user-1", "admin", "hash123", sqlmock.AnyArg(), sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		u := &domain.User{ID: "user-1", Username: "admin", PasswordHash: "hash123"}
		if err := repo.Create(ctx, u); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})

	t.Run("GetByUsername found", func(t *testing.T) {
		rows := sqlmock.NewRows([]string{"id", "username", "password_hash", "created_at", "updated_at"}).
			AddRow("user-1", "admin", "hash123", time.Now(), time.Now())
		mock.ExpectQuery("SELECT id, username, password_hash").
			WithArgs("admin").
			WillReturnRows(rows)

		u, err := repo.GetByUsername(ctx, "admin")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if u.Username != "admin" {
			t.Errorf("expected admin, got %s", u.Username)
		}
	})

	t.Run("GetByUsername not found", func(t *testing.T) {
		mock.ExpectQuery("SELECT id, username, password_hash").
			WithArgs("unknown").
			WillReturnError(sqlmock.ErrCancelled)

		_, err := repo.GetByUsername(ctx, "unknown")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}

func TestPostgresDeviceRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	repo := NewDeviceRepository(db)

	t.Run("Create and GetByKeyHash", func(t *testing.T) {
		mock.ExpectExec("INSERT INTO authorized_devices").
			WithArgs("dev-1", "laptop", "hash_key", true, nil, sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		dev := &domain.Device{ID: "dev-1", Name: "laptop", DeviceKeyHash: "hash_key", IsTrusted: true}
		if err := repo.Create(ctx, dev); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		rows := sqlmock.NewRows([]string{"id", "name", "device_key_hash", "is_trusted", "last_seen_at", "created_at"}).
			AddRow("dev-1", "laptop", "hash_key", true, nil, time.Now())
		mock.ExpectQuery("SELECT id, name, device_key_hash").
			WithArgs("hash_key").
			WillReturnRows(rows)

		found, err := repo.GetByKeyHash(ctx, "hash_key")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !found.IsTrusted {
			t.Errorf("expected device to be trusted")
		}
	})
}

func TestPostgresSessionRepository(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to open sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	repo := NewSessionRepository(db)

	t.Run("Create and Delete", func(t *testing.T) {
		exp := time.Now().Add(2 * time.Hour)
		mock.ExpectExec("INSERT INTO user_sessions").
			WithArgs("sess-1", "user-1", "dev-1", exp, sqlmock.AnyArg()).
			WillReturnResult(sqlmock.NewResult(1, 1))

		sess := &domain.Session{ID: "sess-1", UserID: "user-1", DeviceID: "dev-1", ExpiresAt: exp}
		if err := repo.Create(ctx, sess); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		mock.ExpectExec("DELETE FROM user_sessions WHERE id = \\$1").
			WithArgs("sess-1").
			WillReturnResult(sqlmock.NewResult(1, 1))

		if err := repo.Delete(ctx, "sess-1"); err != nil {
			t.Fatalf("unexpected error deleting session: %v", err)
		}
	})
}
