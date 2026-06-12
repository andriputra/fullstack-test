package auth

import (
	"testing"
	"time"

	"github.com/durianpay/payment-dashboard/internal/model"
)

func TestTokenService_GenerateAndParse(t *testing.T) {
	svc := NewTokenService("test-secret-key", time.Hour)
	user := &model.User{
		ID:    1,
		Email: "cs@durianpay.id",
		Role:  model.RoleCS,
	}

	token, err := svc.Generate(user)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	claims, err := svc.Parse(token)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if claims.UserID != user.ID {
		t.Errorf("expected user id %d, got %d", user.ID, claims.UserID)
	}
	if claims.Email != user.Email {
		t.Errorf("expected email %s, got %s", user.Email, claims.Email)
	}
	if claims.Role != user.Role {
		t.Errorf("expected role %s, got %s", user.Role, claims.Role)
	}
}

func TestTokenService_ParseInvalidToken(t *testing.T) {
	svc := NewTokenService("test-secret-key", time.Hour)
	_, err := svc.Parse("not-a-valid-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}
