package user

import (
	"context"
	"strings"

	"pt/core/auth"
	. "pt/features/user/models"
)

// UserService holds the user business logic.
type UserService struct {
	userRepo *UserRepository
}

func NewUserService(userRepo *UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// Create registers a regular user (auth.RoleUser). Emails are stored in lower
// case, so the same address can't be registered twice with different casing.
func (s *UserService) Create(ctx context.Context, req CreateUserRequest) (*User, error) {
	u := &User{
		Name:   strings.TrimSpace(req.Name),
		Email:  strings.ToLower(strings.TrimSpace(req.Email)),
		AuthID: strings.TrimSpace(req.AuthID),
		Role:   auth.RoleUser,
		Gender: req.Gender,
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*User, error) {
	return s.userRepo.GetByID(ctx, id)
}
