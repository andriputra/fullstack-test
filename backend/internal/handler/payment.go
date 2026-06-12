package handler

import (
	"net/http"

	"github.com/durianpay/payment-dashboard/internal/middleware"
	"github.com/durianpay/payment-dashboard/internal/model"
	"github.com/durianpay/payment-dashboard/internal/service"
)

type PaymentHandler struct {
	payments *service.PaymentService
}

func NewPaymentHandler(payments *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

func (h *PaymentHandler) List(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	resp, err := h.payments.List(status)
	if err != nil {
		if status != "" {
			middleware.WriteJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
			return
		}
		middleware.WriteJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
		return
	}

	middleware.WriteJSON(w, http.StatusOK, resp)
}
