package service

import (
	"context"

	"github.com/google/uuid"
	"marketplace/internal/model"
	"marketplace/internal/store"
)

type UserService struct {
	users *store.UserStore
}

func NewUserService(users *store.UserStore) *UserService {
	return &UserService{users: users}
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	return s.users.GetByID(ctx, id)
}