package service

import (
	"fmt"

	"github.com/durianpay/payment-dashboard/internal/model"
	"github.com/durianpay/payment-dashboard/internal/repository"
)

type PaymentService struct {
	payments *repository.PaymentRepository
}

func NewPaymentService(payments *repository.PaymentRepository) *PaymentService {
	return &PaymentService{payments: payments}
}

func (s *PaymentService) List(statusFilter string) (*model.PaymentListResponse, error) {
	var status *model.PaymentStatus
	if statusFilter != "" {
		parsed := model.PaymentStatus(statusFilter)
		switch parsed {
		case model.StatusCompleted, model.StatusProcessing, model.StatusFailed:
			status = &parsed
		default:
			return nil, fmt.Errorf("invalid status filter: %s", statusFilter)
		}
	}

	payments, err := s.payments.List(status)
	if err != nil {
		return nil, err
	}

	summary, err := s.payments.Summary()
	if err != nil {
		return nil, err
	}

	return &model.PaymentListResponse{
		Payments: payments,
		Summary:  summary,
	}, nil
}

func BuildSummary(payments []model.Payment) model.PaymentSummary {
	summary := model.PaymentSummary{Total: len(payments)}
	for _, p := range payments {
		switch p.Status {
		case model.StatusCompleted:
			summary.Completed++
		case model.StatusProcessing:
			summary.Processing++
		case model.StatusFailed:
			summary.Failed++
		}
	}
	return summary
}
