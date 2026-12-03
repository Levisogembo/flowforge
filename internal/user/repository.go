package user

import "context"

// implementing interfaces separately allows to mock the db for unit tests easily
type Repository interface {
	Create(ctx context.Context, u *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetById(ctx context.Context, id string) (*User, error)
}
