package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/durianpay/payment-dashboard/internal/auth"
	"github.com/durianpay/payment-dashboard/internal/database"
	"github.com/durianpay/payment-dashboard/internal/handler"
	appmiddleware "github.com/durianpay/payment-dashboard/internal/middleware"
	"github.com/durianpay/payment-dashboard/internal/repository"
	"github.com/durianpay/payment-dashboard/internal/service"
)

func main() {
	port := envOrDefault("PORT", "8080")
	dbPath := envOrDefault("DB_PATH", "./data/payments.db")
	jwtSecret := envOrDefault("JWT_SECRET", "dev-secret-change-in-production")

	db, err := database.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	if err := database.Migrate(db); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	if err := database.Seed(db); err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)
	tokenService := auth.NewTokenService(jwtSecret, 24*time.Hour)
	authService := service.NewAuthService(userRepo, tokenService)
	paymentService := service.NewPaymentService(paymentRepo)

	authHandler := handler.NewAuthHandler(authService)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:5173", "http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/dashboard/v1", func(r chi.Router) {
		r.Post("/auth/login", authHandler.Login)
		r.Group(func(r chi.Router) {
			r.Use(appmiddleware.Auth(tokenService))
			r.Get("/payments", paymentHandler.List)
		})
	})

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		appmiddleware.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	log.Printf("server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
