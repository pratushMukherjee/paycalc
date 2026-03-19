package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/pratushMukherjee/paycalc/internal/middleware"
	"github.com/pratushMukherjee/paycalc/internal/models"
	"github.com/pratushMukherjee/paycalc/internal/services"
	"github.com/pratushMukherjee/paycalc/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testJWTSecret = "test-secret-key-for-unit-tests"

func setupTestRouter(t *testing.T) (*chi.Mux, store.Store) {
	t.Helper()
	s, err := store.NewSQLiteStore(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { s.Close() })

	authHandler := NewAuthHandler(s, testJWTSecret)
	loanService := services.NewLoanService(s)
	loanHandler := NewLoanHandler(loanService)

	r := chi.NewRouter()

	r.Post("/api/v1/auth/register", authHandler.Register)
	r.Post("/api/v1/auth/login", authHandler.Login)

	r.Group(func(r chi.Router) {
		r.Use(middleware.JWTAuth(testJWTSecret))
		r.Get("/api/v1/loans", loanHandler.ListLoans)
		r.Post("/api/v1/loans", loanHandler.CreateLoan)
	})

	return r, s
}

func registerUser(t *testing.T, router *chi.Mux, email, name, password string) models.AuthResponse {
	t.Helper()
	body, _ := json.Marshal(models.RegisterRequest{
		Email:    email,
		Name:     name,
		Password: password,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	var resp models.AuthResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))
	return resp
}

func TestRegisterHandler(t *testing.T) {
	router, _ := setupTestRouter(t)

	body, _ := json.Marshal(models.RegisterRequest{
		Email:    "alice@example.com",
		Name:     "Alice",
		Password: "password123",
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var resp models.AuthResponse
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&resp))

	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, "alice@example.com", resp.User.Email)
	assert.Equal(t, "Alice", resp.User.Name)
	assert.NotEmpty(t, resp.User.ID)

	// Duplicate registration should fail
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()

	router.ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusConflict, rec2.Code)
}

func TestLoginHandler(t *testing.T) {
	router, s := setupTestRouter(t)

	// First register a user directly in the store
	user := &models.User{
		ID:    "test-login-user",
		Email: "login@example.com",
		Name:  "Login Test",
		// bcrypt hash of "mypassword"
		CreatedAt: time.Now().UTC(),
	}

	// Register via the API so password hash is correct
	regBody, _ := json.Marshal(models.RegisterRequest{
		Email:    "login@example.com",
		Name:     "Login Test",
		Password: "mypassword",
	})
	regReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(regBody))
	regReq.Header.Set("Content-Type", "application/json")
	regRec := httptest.NewRecorder()
	router.ServeHTTP(regRec, regReq)
	require.Equal(t, http.StatusCreated, regRec.Code)

	_ = user
	_ = s

	// Now login
	loginBody, _ := json.Marshal(models.LoginRequest{
		Email:    "login@example.com",
		Password: "mypassword",
	})
	loginReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()

	router.ServeHTTP(loginRec, loginReq)

	assert.Equal(t, http.StatusOK, loginRec.Code)

	var resp models.AuthResponse
	require.NoError(t, json.NewDecoder(loginRec.Body).Decode(&resp))
	assert.NotEmpty(t, resp.Token)
	assert.Equal(t, "login@example.com", resp.User.Email)

	// Invalid password should fail
	badBody, _ := json.Marshal(models.LoginRequest{
		Email:    "login@example.com",
		Password: "wrongpassword",
	})
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(badBody))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()

	router.ServeHTTP(badRec, badReq)
	assert.Equal(t, http.StatusUnauthorized, badRec.Code)
}

func TestProtectedEndpointWithoutAuth(t *testing.T) {
	router, _ := setupTestRouter(t)

	// Try to access loans without a token
	req := httptest.NewRequest(http.MethodGet, "/api/v1/loans", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)

	// Try with an invalid token
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/loans", nil)
	req2.Header.Set("Authorization", "Bearer invalid-token-here")
	rec2 := httptest.NewRecorder()

	router.ServeHTTP(rec2, req2)
	assert.Equal(t, http.StatusUnauthorized, rec2.Code)

	// Register and use a valid token
	auth := registerUser(t, router, "auth-test@example.com", "Auth Test", "pass123")

	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/loans", nil)
	req3.Header.Set("Authorization", "Bearer "+auth.Token)
	rec3 := httptest.NewRecorder()

	router.ServeHTTP(rec3, req3)
	assert.Equal(t, http.StatusOK, rec3.Code)
}
