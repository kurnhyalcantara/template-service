package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/koer/template-service/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

// Compile-time check that userRepository satisfies domain.UserRepository.
var _ domain.UserRepository = (*userRepository)(nil)

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	const query = `
		SELECT id, email, name, created_at, updated_at
		FROM users
		WHERE id = ?
		LIMIT 1`

	var u domain.User
	err := r.db.QueryRowContext(ctx, query, id).
		Scan(&u.ID, &u.Email, &u.Name, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("user id=%s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("query user by id: %w", err)
	}
	return &u, nil
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) error {
	const query = `
		INSERT INTO users (id, email, name, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`

	if _, err := r.db.ExecContext(ctx, query,
		user.ID, user.Email, user.Name, user.CreatedAt, user.UpdatedAt,
	); err != nil {
		return fmt.Errorf("insert user: %w", err)
	}
	return nil
}
