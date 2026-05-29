package domain

import "time"

// Account represents a user's bank account.
type Account struct {
	ID        int64
	UserID    int64
	Balance   int64 // Balance in the smallest currency unit (e.g., cents)
	CreatedAt time.Time
}
