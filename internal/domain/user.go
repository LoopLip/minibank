package domain

import "time"

// User represents a user in the system.
type User struct {
	ID        int64
	CreatedAt time.Time
}
