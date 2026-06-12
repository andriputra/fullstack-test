package repository

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/durianpay/payment-dashboard/internal/model"
)

type PaymentRepository struct {
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) List(status *model.PaymentStatus) ([]model.Payment, error) {
	var rows *sql.Rows
	var err error

	if status != nil {
		rows, err = r.db.Query(
			"SELECT id, merchant_name, date, amount, status FROM payments WHERE status = ? ORDER BY date DESC",
			string(*status),
		)
	} else {
		rows, err = r.db.Query(
			"SELECT id, merchant_name, date, amount, status FROM payments ORDER BY date DESC",
		)
	}
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	var payments []model.Payment
	for rows.Next() {
		var p model.Payment
		var dateStr string
		var statusStr string
		if err := rows.Scan(&p.ID, &p.MerchantName, &dateStr, &p.Amount, &statusStr); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		p.Date, err = time.Parse(time.RFC3339, dateStr)
		if err != nil {
			return nil, fmt.Errorf("parse payment date: %w", err)
		}
		p.Status = model.PaymentStatus(statusStr)
		payments = append(payments, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}
	if payments == nil {
		payments = []model.Payment{}
	}
	return payments, nil
}

func (r *PaymentRepository) Summary() (model.PaymentSummary, error) {
	row := r.db.QueryRow(`
		SELECT
			COUNT(*) AS total,
			COALESCE(SUM(CASE WHEN status = 'completed' THEN 1 ELSE 0 END), 0) AS completed,
			COALESCE(SUM(CASE WHEN status = 'processing' THEN 1 ELSE 0 END), 0) AS processing,
			COALESCE(SUM(CASE WHEN status = 'failed' THEN 1 ELSE 0 END), 0) AS failed
		FROM payments
	`)

	var summary model.PaymentSummary
	if err := row.Scan(&summary.Total, &summary.Completed, &summary.Processing, &summary.Failed); err != nil {
		return summary, fmt.Errorf("payment summary: %w", err)
	}
	return summary, nil
}
