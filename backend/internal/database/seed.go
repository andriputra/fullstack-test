package database

import (
	"database/sql"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/durianpay/payment-dashboard/internal/model"
)

func Seed(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count == 0 {
		if err := seedUsers(db); err != nil {
			return err
		}
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM payments").Scan(&count); err != nil {
		return fmt.Errorf("count payments: %w", err)
	}
	if count == 0 {
		if err := seedPayments(db); err != nil {
			return err
		}
	}

	return nil
}

func seedUsers(db *sql.DB) error {
	users := []struct {
		email    string
		password string
		role     model.Role
	}{
		{"cs@durianpay.id", "password123", model.RoleCS},
		{"ops@durianpay.id", "password123", model.RoleOperation},
	}

	for _, u := range users {
		hash, err := bcrypt.GenerateFromPassword([]byte(u.password), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		_, err = db.Exec(
			"INSERT INTO users (email, password_hash, role) VALUES (?, ?, ?)",
			u.email, string(hash), string(u.role),
		)
		if err != nil {
			return fmt.Errorf("insert user %s: %w", u.email, err)
		}
	}
	return nil
}

func seedPayments(db *sql.DB) error {
	merchants := []string{
		"Toko Sejahtera", "Warung Nusantara", "Bakmi Jaya", "Kopi Senja",
		"Fashion Hub", "Gadget Store", "Fresh Mart", "Book Corner",
		"Sport Zone", "Beauty Lane",
	}
	statuses := []model.PaymentStatus{
		model.StatusCompleted, model.StatusCompleted, model.StatusCompleted,
		model.StatusProcessing, model.StatusFailed,
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	baseDate := time.Date(2024, 6, 1, 8, 0, 0, 0, time.UTC)
	for i := 1; i <= 50; i++ {
		id := fmt.Sprintf("PAY-%03d", i)
		merchant := merchants[i%len(merchants)]
		date := baseDate.Add(time.Duration(i*3) * time.Hour)
		amount := int64((i%20+1) * 500000)
		status := statuses[i%len(statuses)]

		_, err := tx.Exec(
			"INSERT INTO payments (id, merchant_name, date, amount, status) VALUES (?, ?, ?, ?, ?)",
			id, merchant, date.Format(time.RFC3339), amount, string(status),
		)
		if err != nil {
			return fmt.Errorf("insert payment %s: %w", id, err)
		}
	}

	return tx.Commit()
}
