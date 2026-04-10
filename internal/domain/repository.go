package domain

import "context"

// UserRepository defines the persistence contract for the User aggregate.
// The concrete implementation lives in internal/repository/mysql.
type UserRepository interface {
	FindByID(ctx context.Context, id string) (*User, error)
	Save(ctx context.Context, user *User) error
}
