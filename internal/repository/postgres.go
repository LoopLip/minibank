package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/LoopLip/minibank/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type pgRepository struct {
	db *pgxpool.Pool
}

// NewPostgresRepository creates a new PostgreSQL repository instance.
func NewPostgresRepository(db *pgxpool.Pool) *pgRepository {
	return &pgRepository{db: db}
}

// Create creates a new user and returns the ID.
func (r *pgRepository) Create(ctx context.Context) (int64, error) {
	const query = `INSERT INTO users DEFAULT VALUES RETURNING id`

	var id int64
	err := r.db.QueryRow(ctx, query).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create user: %w", err)
	}
	return id, nil
}

// CreateAccount creates a new account for a user with initial balance of 0.
func (r *pgRepository) CreateAccount(ctx context.Context, userID int64) (int64, error) {
	const query = `INSERT INTO accounts (user_id, balance) VALUES ($1, 0) RETURNING id`

	var id int64
	err := r.db.QueryRow(ctx, query, userID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to create account: %w", err)
	}
	return id, nil
}

// GetByID retrieves an account by its ID.
func (r *pgRepository) GetByID(ctx context.Context, id int64) (*domain.Account, error) {
	const query = `SELECT id, user_id, balance, created_at FROM accounts WHERE id = $1`

	var acc domain.Account
	err := r.db.QueryRow(ctx, query, id).Scan(&acc.ID, &acc.UserID, &acc.Balance, &acc.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to get account: %w", err)
	}
	return &acc, nil
}

// TransferTx transfers money from one account to another within a transaction.
// It acquires row-level locks on both accounts (in sorted order to prevent deadlocks),
// validates balance, updates accounts, and creates a transfer record.
func (r *pgRepository) TransferTx(ctx context.Context, fromID, toID, amount int64) (*TransferResult, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	// 1. Prevent deadlocks by acquiring locks in consistent order (sorted by ID).
	// This ensures two concurrent transactions always lock accounts in the same order.
	firstID, secondID := fromID, toID
	if firstID > secondID {
		firstID, secondID = secondID, firstID
	}

	// blocking rows
	const lockQuery = `SELECT id FROM accounts WHERE id = $1 FOR UPDATE`

	_, err = tx.Exec(ctx, lockQuery, firstID)
	if err != nil {
		return nil, fmt.Errorf("failed to lock account %d: %w", firstID, err)
	}
	_, err = tx.Exec(ctx, lockQuery, secondID)
	if err != nil {
		return nil, fmt.Errorf("failed to lock account %d: %w", secondID, err)
	}

	// 2. Getting current account balance sender
	var fromBalance int64
	err = tx.QueryRow(ctx, `SELECT balance FROM accounts WHERE id = $1`, fromID).Scan(&fromBalance)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("source account not found")
		}
		return nil, fmt.Errorf("failed to get source balance: %w", err)
	}

	// 3. validation
	if fromBalance < amount {
		return nil, fmt.Errorf("insufficient funds")
	}

	// 4. Updating account balance
	const updateQuery = `UPDATE accounts SET balance = balance + $1 WHERE id = $2`

	// Debiting funds
	_, err = tx.Exec(ctx, updateQuery, -amount, fromID)
	if err != nil {
		return nil, fmt.Errorf("failed to update source account: %w", err)
	}
	// Crediting funds
	_, err = tx.Exec(ctx, updateQuery, amount, toID)
	if err != nil {
		return nil, fmt.Errorf("failed to update destination account: %w", err)
	}

	// 5. Creating transfer record
	const insertTransfer = `INSERT INTO transfers (from_account_id, to_account_id, amount, status) VALUES ($1, $2, $3, 'completed') RETURNING id`
	var transferID int64
	err = tx.QueryRow(ctx, insertTransfer, fromID, toID, amount).Scan(&transferID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transfer transaction: %w", err)
	}

	// 6. Get updated recipient balance
	var toBalance int64
	err = tx.QueryRow(ctx, `SELECT balance FROM accounts WHERE id = $1`, toID).Scan(&toBalance)
	if err != nil {
		return nil, fmt.Errorf("failed to get recipient balance: %w", err)
	}

	// 7. Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Returning new balances
	return &TransferResult{
		TransferID:  transferID,
		FromBalance: fromBalance - amount,
		ToBalance:   toBalance,
	}, nil
}
