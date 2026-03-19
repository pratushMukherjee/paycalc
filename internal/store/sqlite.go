package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/pratushMukherjee/paycalc/internal/models"

	_ "modernc.org/sqlite"
)

// SQLiteStore implements Store using SQLite.
type SQLiteStore struct {
	db *sql.DB
}

// NewSQLiteStore creates a new SQLite store and initializes the schema.
func NewSQLiteStore(dbPath string) (*SQLiteStore, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable WAL mode and foreign keys
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		return nil, fmt.Errorf("failed to set WAL mode: %w", err)
	}
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	store := &SQLiteStore{db: db}
	if err := store.migrate(); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	return store, nil
}

// DB returns the underlying sql.DB for use in tests or seed scripts.
func (s *SQLiteStore) DB() *sql.DB {
	return s.db
}

func (s *SQLiteStore) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		name TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS loans (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id),
		merchant_name TEXT NOT NULL,
		principal_amount TEXT NOT NULL,
		annual_interest_rate TEXT NOT NULL DEFAULT '0.00',
		term_months INTEGER NOT NULL CHECK(term_months IN (3, 6, 12)),
		status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active', 'paid_off', 'defaulted', 'cancelled')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS payments (
		id TEXT PRIMARY KEY,
		loan_id TEXT NOT NULL REFERENCES loans(id),
		installment_number INTEGER NOT NULL,
		amount_due TEXT NOT NULL,
		principal_portion TEXT NOT NULL,
		interest_portion TEXT NOT NULL,
		due_date DATE NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending', 'completed', 'late', 'waived')),
		paid_at TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_loans_user_id ON loans(user_id);
	CREATE INDEX IF NOT EXISTS idx_loans_status ON loans(status);
	CREATE INDEX IF NOT EXISTS idx_payments_loan_id ON payments(loan_id);
	CREATE INDEX IF NOT EXISTS idx_payments_status ON payments(status);
	CREATE INDEX IF NOT EXISTS idx_payments_due_date ON payments(due_date);
	`
	_, err := s.db.Exec(schema)
	return err
}

// ---------- User Operations ----------

func (s *SQLiteStore) CreateUser(user *models.User) error {
	_, err := s.db.Exec(
		`INSERT INTO users (id, email, name, password_hash, created_at) VALUES (?, ?, ?, ?, ?)`,
		user.ID, user.Email, user.Name, user.PasswordHash, user.CreatedAt,
	)
	return err
}

func (s *SQLiteStore) GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := s.db.QueryRow(
		`SELECT id, email, name, password_hash, created_at FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *SQLiteStore) GetUserByID(id string) (*models.User, error) {
	user := &models.User{}
	err := s.db.QueryRow(
		`SELECT id, email, name, password_hash, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Email, &user.Name, &user.PasswordHash, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// ---------- Loan Operations ----------

func (s *SQLiteStore) CreateLoan(loan *models.Loan) error {
	_, err := s.db.Exec(
		`INSERT INTO loans (id, user_id, merchant_name, principal_amount, annual_interest_rate, term_months, status, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		loan.ID, loan.UserID, loan.MerchantName, loan.PrincipalAmount,
		loan.AnnualInterestRate, loan.TermMonths, loan.Status,
		loan.CreatedAt, loan.UpdatedAt,
	)
	return err
}

func (s *SQLiteStore) GetLoanByID(id string) (*models.Loan, error) {
	loan := &models.Loan{}
	err := s.db.QueryRow(
		`SELECT id, user_id, merchant_name, principal_amount, annual_interest_rate, term_months, status, created_at, updated_at
		 FROM loans WHERE id = ?`,
		id,
	).Scan(&loan.ID, &loan.UserID, &loan.MerchantName, &loan.PrincipalAmount,
		&loan.AnnualInterestRate, &loan.TermMonths, &loan.Status,
		&loan.CreatedAt, &loan.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return loan, nil
}

func (s *SQLiteStore) GetLoansByUserID(userID string) ([]models.Loan, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, merchant_name, principal_amount, annual_interest_rate, term_months, status, created_at, updated_at
		 FROM loans WHERE user_id = ? ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var loans []models.Loan
	for rows.Next() {
		var loan models.Loan
		if err := rows.Scan(&loan.ID, &loan.UserID, &loan.MerchantName, &loan.PrincipalAmount,
			&loan.AnnualInterestRate, &loan.TermMonths, &loan.Status,
			&loan.CreatedAt, &loan.UpdatedAt); err != nil {
			return nil, err
		}
		loans = append(loans, loan)
	}
	return loans, rows.Err()
}

func (s *SQLiteStore) UpdateLoanStatus(id string, status string) error {
	_, err := s.db.Exec(
		`UPDATE loans SET status = ?, updated_at = ? WHERE id = ?`,
		status, time.Now().UTC(), id,
	)
	return err
}

// ---------- Payment Operations ----------

func (s *SQLiteStore) CreatePayment(payment *models.Payment) error {
	_, err := s.db.Exec(
		`INSERT INTO payments (id, loan_id, installment_number, amount_due, principal_portion, interest_portion, due_date, status, paid_at, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		payment.ID, payment.LoanID, payment.InstallmentNumber, payment.AmountDue,
		payment.PrincipalPortion, payment.InterestPortion, payment.DueDate,
		payment.Status, payment.PaidAt, payment.CreatedAt,
	)
	return err
}

func (s *SQLiteStore) GetPaymentsByLoanID(loanID string) ([]models.Payment, error) {
	rows, err := s.db.Query(
		`SELECT id, loan_id, installment_number, amount_due, principal_portion, interest_portion, due_date, status, paid_at, created_at
		 FROM payments WHERE loan_id = ? ORDER BY installment_number ASC`,
		loanID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var p models.Payment
		if err := rows.Scan(&p.ID, &p.LoanID, &p.InstallmentNumber, &p.AmountDue,
			&p.PrincipalPortion, &p.InterestPortion, &p.DueDate,
			&p.Status, &p.PaidAt, &p.CreatedAt); err != nil {
			return nil, err
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func (s *SQLiteStore) GetPaymentByID(id string) (*models.Payment, error) {
	p := &models.Payment{}
	err := s.db.QueryRow(
		`SELECT id, loan_id, installment_number, amount_due, principal_portion, interest_portion, due_date, status, paid_at, created_at
		 FROM payments WHERE id = ?`,
		id,
	).Scan(&p.ID, &p.LoanID, &p.InstallmentNumber, &p.AmountDue,
		&p.PrincipalPortion, &p.InterestPortion, &p.DueDate,
		&p.Status, &p.PaidAt, &p.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *SQLiteStore) UpdatePaymentStatus(id string, status string, paidAt *string) error {
	if paidAt != nil {
		_, err := s.db.Exec(
			`UPDATE payments SET status = ?, paid_at = ? WHERE id = ?`,
			status, *paidAt, id,
		)
		return err
	}
	_, err := s.db.Exec(
		`UPDATE payments SET status = ? WHERE id = ?`,
		status, id,
	)
	return err
}

func (s *SQLiteStore) UpdatePaymentDueDate(id string, dueDate string) error {
	_, err := s.db.Exec(
		`UPDATE payments SET due_date = ? WHERE id = ?`,
		dueDate, id,
	)
	return err
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}
