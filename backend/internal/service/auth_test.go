package service

import (
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/durianpay/payment-dashboard/internal/auth"
	"github.com/durianpay/payment-dashboard/internal/database"
	"github.com/durianpay/payment-dashboard/internal/model"
	"github.com/durianpay/payment-dashboard/internal/repository"
)

func setupAuthTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return db
}

func TestAuthService_LoginSuccess(t *testing.T) {
	db := setupAuthTestDB(t)
	defer db.Close()

	svc := NewAuthService(
		repository.NewUserRepository(db),
		auth.NewTokenService("test-secret", 0),
	)

	resp, err := svc.Login(model.LoginRequest{
		Email:    "cs@durianpay.id",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token")
	}
	if resp.Role != model.RoleCS {
		t.Errorf("expected role cs, got %s", resp.Role)
	}
}

func TestAuthService_LoginInvalidCredentials(t *testing.T) {
	db := setupAuthTestDB(t)
	defer db.Close()

	svc := NewAuthService(
		repository.NewUserRepository(db),
		auth.NewTokenService("test-secret", 0),
	)

	_, err := svc.Login(model.LoginRequest{
		Email:    "cs@durianpay.id",
		Password: "wrong-password",
	})
	if err != ErrInvalidCredentials {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}
