package domain

import "context"

// UserUseCase defines the application-level operations for User.
// The concrete implementation lives in internal/usecase.
type UserUseCase interface {
	GetUser(ctx context.Context, id string) (*User, error)
	CreateUser(ctx context.Context, email, name, password string) (*User, error)
}
