package service

import (
	"testing"

	"github.com/durianpay/payment-dashboard/internal/model"
)

func TestBuildSummary(t *testing.T) {
	payments := []model.Payment{
		{Status: model.StatusCompleted},
		{Status: model.StatusCompleted},
		{Status: model.StatusProcessing},
		{Status: model.StatusFailed},
	}

	summary := BuildSummary(payments)

	if summary.Total != 4 {
		t.Errorf("expected total 4, got %d", summary.Total)
	}
	if summary.Completed != 2 {
		t.Errorf("expected completed 2, got %d", summary.Completed)
	}
	if summary.Processing != 1 {
		t.Errorf("expected processing 1, got %d", summary.Processing)
	}
	if summary.Failed != 1 {
		t.Errorf("expected failed 1, got %d", summary.Failed)
	}
}

func TestBuildSummaryEmpty(t *testing.T) {
	summary := BuildSummary(nil)

	if summary.Total != 0 || summary.Completed != 0 || summary.Processing != 0 || summary.Failed != 0 {
		t.Errorf("expected zero summary, got %+v", summary)
	}
}
