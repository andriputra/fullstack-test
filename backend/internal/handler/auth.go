package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/durianpay/payment-dashboard/internal/middleware"
	"github.com/durianpay/payment-dashboard/internal/model"
	"github.com/durianpay/payment-dashboard/internal/service"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		middleware.WriteJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid request body"})
		return
	}

	resp, err := h.auth.Login(req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			middleware.WriteJSON(w, http.StatusUnauthorized, model.ErrorResponse{Error: "invalid credentials"})
			return
		}
		if req.Email == "" || req.Password == "" {
			middleware.WriteJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: err.Error()})
			return
		}
		middleware.WriteJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal server error"})
		return
	}

	middleware.WriteJSON(w, http.StatusOK, resp)
}
