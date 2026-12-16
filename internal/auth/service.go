package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Levisogembo/flowforge/internal/user"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailExists        = errors.New("email already exists")
)

type Service struct {
	userRepo         user.Repository
	refreshTokenRepo RefreshTokenRepository
	tokenManager     *TokenManager
}

func NewService(userRepo user.Repository, refreshRepo RefreshTokenRepository, tm *TokenManager) *Service {
	return &Service{
		userRepo:         userRepo,
		refreshTokenRepo: refreshRepo,
		tokenManager:     tm,
	}
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func (s *Service) Register(ctx context.Context, email, password, fullName string) (*user.User, *TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	fullName = strings.TrimSpace(fullName)

	//check for duplicate emails
	_, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil {
		return nil, nil, ErrEmailExists
	}

	if !errors.Is(err, user.ErrUserNotFound) {
		return nil, nil, err
	}

	//hash users password
	hash, err := HashPassword(password)
	if err != nil {
		return nil, nil, err
	}

	//create the user
	u := &user.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, nil, err
	}

	//issue jwt tokens
	pair, err := s.issueTokens(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}

	return u, pair, nil
}

func (s *Service) Login(ctx context.Context, email, password string) (*user.User, *TokenPair, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			// Deliberately identical to wrong password
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}
	match, err := VerifyPassword(password, u.PasswordHash)
	if err != nil {
		return nil, nil, err
	}
	if !match {
		return nil, nil, ErrInvalidCredentials
	}

	pair, err := s.issueTokens(ctx, u.ID)
	if err != nil {
		return nil, nil, err
	}

	return u, pair, nil
}

func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (*TokenPair, error) {
	//validate token and extract userid
	userID, err := s.refreshTokenRepo.Validate(ctx, rawRefreshToken)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	//revoke the old token
	if err := s.refreshTokenRepo.Revoke(ctx, rawRefreshToken); err != nil {
		return nil, err
	}

	//Generate new tokens
	return s.issueTokens(ctx, userID)
}

func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	return s.refreshTokenRepo.Revoke(ctx, rawRefreshToken)
}

// issueTokens is the shared private helper for Register / Login / Refresh.
func (s *Service) issueTokens(ctx context.Context, userID string) (*TokenPair, error) {
	access, err := s.tokenManager.GenerateAccessToken(userID)
	if err != nil {
		return nil, err
	}

	refresh, err := s.tokenManager.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(s.tokenManager.RefreshTTL())
	if err := s.refreshTokenRepo.Create(ctx, userID, refresh, expiresAt); err != nil {
		return nil, err
	}

	return &TokenPair{AccessToken: access, RefreshToken: refresh}, nil
}
