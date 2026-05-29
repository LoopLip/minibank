package usecase

import (
	"context"
	"errors"

	"github.com/LoopLip/minibank/internal/domain"
	"github.com/LoopLip/minibank/internal/repository"
)

// Usecase contains business logic for user and account operations.
type Usecase struct {
	userRepo    repository.UserRepository
	accountRepo repository.AccountRepository
}

// NewUsecase creates a new Usecase instance.
func NewUsecase(ur repository.UserRepository, ar repository.AccountRepository) *Usecase {
	return &Usecase{
		userRepo:    ur,
		accountRepo: ar,
	}
}

// CreateUser creates a new user.
func (u *Usecase) CreateUser(ctx context.Context) (int64, error) {
	return u.userRepo.Create(ctx)
}

// CreateAccount creates a new account for the given user.
func (u *Usecase) CreateAccount(ctx context.Context, userID int64) (int64, error) {
	return u.accountRepo.CreateAccount(ctx, userID)
}

// GetAccountBalance retrieves the current balance of an account.
func (u *Usecase) GetAccountBalance(ctx context.Context, accountID int64) (*domain.Account, error) {
	return u.accountRepo.GetByID(ctx, accountID)
}

// Transfer transfers money from one account to another with validation.
// Returns the transfer ID on success or an error if validation fails or transaction fails.
func (u *Usecase) Transfer(ctx context.Context, fromID, toID, amount int64) (int64, error) {
	// Base validation of business logic
	if amount <= 0 {
		return 0, errors.New("amount must be positive")
	}
	if fromID == toID {
		return 0, errors.New("cannot transfer money to yourself")
	}

	// Call transactional repository method
	result, err := u.accountRepo.TransferTx(ctx, fromID, toID, amount)
	if err != nil {
		return 0, err
	}

	return result.TransferID, nil
}
