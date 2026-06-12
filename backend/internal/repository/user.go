package repository

import (
	"database/sql"
	"fmt"

	"github.com/durianpay/payment-dashboard/internal/model"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	row := r.db.QueryRow(
		"SELECT id, email, password_hash, role FROM users WHERE email = ?",
		email,
	)

	var user model.User
	var role string
	if err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &role); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	user.Role = model.Role(role)
	return &user, nil
}
