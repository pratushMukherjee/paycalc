package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/pratushMukherjee/paycalc/internal/handlers"
	"github.com/pratushMukherjee/paycalc/internal/middleware"
	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
)

func main() {
	dbPath := getEnv("DB_PATH", "paycalc.db")
	jwtSecret := getEnv("JWT_SECRET", "paycalc-dev-secret-change-in-production")
	port := getEnv("PORT", "8080")

	// Initialize store
	sqliteStore, err := store.NewSQLiteStore(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer sqliteStore.Close()

	// Initialize services
	loanService := services.NewLoanService(sqliteStore)
	paymentService := services.NewPaymentService(sqliteStore)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(sqliteStore, jwtSecret)
	loanHandler := handlers.NewLoanHandler(loanService)
	paymentHandler := handlers.NewPaymentHandler(paymentService)

	// Setup router
	r := chi.NewRouter()
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtSecret))

			r.Post("/loans", loanHandler.CreateLoan)
			r.Get("/loans", loanHandler.ListLoans)
			r.Get("/loans/{id}", loanHandler.GetLoan)
			r.Get("/loans/{id}/schedule", loanHandler.GetSchedule)
			r.Get("/loans/{id}/summary", loanHandler.GetSummary)
			r.Post("/loans/{id}/payments/{payment_id}/pay", paymentHandler.ProcessPayment)
		})
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("PayCalc server starting on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
