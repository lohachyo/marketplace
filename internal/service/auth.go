package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"marketplace/internal/model"
	"marketplace/internal/pkg/hash"
	"marketplace/internal/pkg/jwtutil"
	"marketplace/internal/pkg/validator"
	"marketplace/internal/store"
)

type AuthService struct {
	users *store.UserStore
	jwt   *jwtutil.Manager
}

func NewAuthService(users *store.UserStore, jwt *jwtutil.Manager) *AuthService {
	return &AuthService{users: users, jwt: jwt}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (*model.AuthResponse, error) {
	if err := validator.ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := validator.ValidatePassword(password); err != nil {
		return nil, err
	}

	hashed, err := hash.Password(password)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hashed,
	}
	if err := s.users.Create(ctx, user); err != nil {
		if errors.Is(err, store.ErrUserExists) {
			return nil, err
		}
		return nil, err
	}

	access, refresh, err := s.jwt.GeneratePair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}
	return &model.AuthResponse{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*model.AuthResponse, error) {
	if err := validator.ValidateEmail(email); err != nil {
		return nil, err
	}
	if err := validator.ValidatePassword(password); err != nil {
		return nil, err
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, store.ErrUserNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}
	if !hash.ComparePassword(user.PasswordHash, password) {
		return nil, errors.New("invalid credentials")
	}

	access, refresh, err := s.jwt.GeneratePair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}
	return &model.AuthResponse{AccessToken: access, RefreshToken: refresh}, nil
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*model.AuthResponse, error) {
	claims, err := s.jwt.ValidateRefresh(refreshToken)
	if err != nil {
		return nil, errors.New("invalid refresh token")
	}
	user, err := s.users.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, err
	}
	access, refresh, err := s.jwt.GeneratePair(user.ID, user.Email)
	if err != nil {
		return nil, err
	}
	return &model.AuthResponse{AccessToken: access, RefreshToken: refresh}, nil
}