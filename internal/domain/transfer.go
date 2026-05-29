package domain

import "time"

// TransferStatus represents the status of a transfer.
type TransferStatus string

const (
	StatusPending   TransferStatus = "pending"
	StatusCompleted TransferStatus = "completed"
	StatusFailed    TransferStatus = "failed"
)

// Transfer represents a money transfer between accounts.
type Transfer struct {
	ID            int64
	FromAccountID int64
	ToAccountID   int64
	Amount        int64 // Amount in the smallest currency unit (e.g., cents)
	Status        TransferStatus
	CreatedAt     time.Time
}
