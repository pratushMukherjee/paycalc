package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pratushMukherjee/paycalc/internal/middleware"
	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/services"
)

// LoanHandler handles loan-related endpoints.
type LoanHandler struct {
	loanService *services.LoanService
}

// NewLoanHandler creates a new LoanHandler.
func NewLoanHandler(ls *services.LoanService) *LoanHandler {
	return &LoanHandler{loanService: ls}
}

// CreateLoan handles POST /api/v1/loans
func (h *LoanHandler) CreateLoan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	var req models.CreateLoanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	result, err := h.loanService.CreateLoan(userID, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusCreated, result)
}

// ListLoans handles GET /api/v1/loans
func (h *LoanHandler) ListLoans(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	loans, err := h.loanService.ListLoans(userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list loans"})
		return
	}

	if loans == nil {
		loans = []models.Loan{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"loans": loans})
}

// GetLoan handles GET /api/v1/loans/{id}
func (h *LoanHandler) GetLoan(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	loanID := chi.URLParam(r, "id")
	if loanID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "loan ID required"})
		return
	}

	result, err := h.loanService.GetLoan(loanID, userID)
	if err != nil {
		if err.Error() == "loan not found" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		} else if err.Error() == "unauthorized" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// GetSchedule handles GET /api/v1/loans/{id}/schedule
func (h *LoanHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	loanID := chi.URLParam(r, "id")
	if loanID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "loan ID required"})
		return
	}

	schedule, err := h.loanService.GetSchedule(loanID, userID)
	if err != nil {
		if err.Error() == "loan not found" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		} else if err.Error() == "unauthorized" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, schedule)
}

// GetSummary handles GET /api/v1/loans/{id}/summary
func (h *LoanHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	loanID := chi.URLParam(r, "id")
	if loanID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "loan ID required"})
		return
	}

	summary, err := h.loanService.GetSummary(loanID, userID)
	if err != nil {
		if err.Error() == "loan not found" {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		} else if err.Error() == "unauthorized" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusOK, summary)
}
