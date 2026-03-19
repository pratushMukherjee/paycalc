package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/pratushMukherjee/paycalc/internal/middleware"
	"github.com/pratushMukherjee/paycalc/internal/services"
)

// PaymentHandler handles payment-related endpoints.
type PaymentHandler struct {
	paymentService *services.PaymentService
}

// NewPaymentHandler creates a new PaymentHandler.
func NewPaymentHandler(ps *services.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: ps}
}

// ProcessPayment handles POST /api/v1/loans/{id}/payments/{payment_id}/pay
func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	loanID := chi.URLParam(r, "id")
	paymentID := chi.URLParam(r, "payment_id")

	if loanID == "" || paymentID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "loan ID and payment ID required"})
		return
	}

	payment, err := h.paymentService.ProcessPayment(loanID, paymentID, userID)
	if err != nil {
		switch err.Error() {
		case "loan not found", "payment not found", "installment not found":
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case "unauthorized":
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
		case "loan is not active", "payment has already been processed":
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		default:
			if len(err.Error()) > 25 && err.Error()[:25] == "payments must be made in " {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			} else {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			}
		}
		return
	}

	writeJSON(w, http.StatusOK, payment)
}
