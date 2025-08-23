package domain

import (
	"context"
	"time"
)

type UserService interface {
	GetUserByID(ctx context.Context, userID uint64) (*User, error)

	// Get all events for a user in a time window
	GetUserCalendar(ctx context.Context, userID uint64, tr TimeRange) ([]*Event, error)
}

type User struct {
	ID        uint      `json:"id"        db:"id"`
	Email     string    `json:"email"     db:"email"`
	Name      string    `json:"name"      db:"name"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

type UserFilter struct {
	ID     *uint   `json:"id"     db:"id"`
	Name   *string `json:"name"   db:"name"`
	Offset uint    `json:"offset"`
	Limit  uint    `json:"limit"`
	Sort   string
	Order  string
}
