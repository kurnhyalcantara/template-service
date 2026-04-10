package usecase

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/koer/template-service/internal/domain"
)

type userUseCase struct {
	userRepo domain.UserRepository
}

// Compile-time check that userUseCase satisfies domain.UserUseCase.
var _ domain.UserUseCase = (*userUseCase)(nil)

func NewUserUseCase(userRepo domain.UserRepository) domain.UserUseCase {
	return &userUseCase{userRepo: userRepo}
}

func (u *userUseCase) GetUser(ctx context.Context, id string) (*domain.User, error) {
	user, err := u.userRepo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (u *userUseCase) CreateUser(ctx context.Context, email, name, password string) (*domain.User, error) {
	user := &domain.User{
		ID:        generateID(),
		Email:     email,
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// TODO: hash password before persisting (e.g. bcrypt)
	_ = password

	if err := u.userRepo.Save(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return user, nil
}

// generateID returns a random 16-byte hex string suitable for use as a record ID.
// Replace with github.com/google/uuid or a ULID library in production.
func generateID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(fmt.Sprintf("failed to generate id: %v", err))
	}
	return fmt.Sprintf("%x", b)
}
