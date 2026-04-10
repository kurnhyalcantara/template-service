package domain

import "time"

// User is the domain entity for this bounded context.
type User struct {
	ID        string
	Email     string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
