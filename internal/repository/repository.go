package repository

import (
	"context"

	"github.com/LoopLip/minibank/internal/domain"
)

// TransferResult contains the result of a successful transfer operation.
type TransferResult struct {
	TransferID  int64
	FromBalance int64 // Sender's balance after transfer
	ToBalance   int64 // Recipient's balance after transfer
}

// UserRepository defines user-related operations.
type UserRepository interface {
	// Create creates a new user and returns its ID.
	Create(ctx context.Context) (int64, error)
}

// AccountRepository defines account-related operations.
type AccountRepository interface {
	// CreateAccount creates a new account for a user.
	CreateAccount(ctx context.Context, userID int64) (int64, error)
	// GetByID retrieves an account by its ID.
	GetByID(ctx context.Context, id int64) (*domain.Account, error)
	// TransferTx transfers money from one account to another within a transaction.
	TransferTx(ctx context.Context, fromID, toID, amount int64) (*TransferResult, error)
}

// TransferRepository defines transfer-related operations.
type TransferRepository interface {
	// Create creates a new transfer record.
	Create(ctx context.Context, transfer *domain.Transfer) error
}
