package auth

import (
	"context"
	"errors"
	"strings"

	"github.com/Levisogembo/flowforge/internal/user"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailExists        = errors.New("email already exists")
)

type Service struct {
	userRepo user.Repository
}

func NewService(userRepo user.Repository) *Service {
	return &Service{userRepo: userRepo}
}

func (s *Service) Register(ctx context.Context, email, password, fullName string) (*user.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)

	//check for duplicate emails
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return nil, ErrEmailExists
	}

	if !errors.Is(err, user.ErrUserNotFound) {
		return nil, err
	}

	//hash users password
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}

	//create the user
	u := &user.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}

	return u, nil
}
