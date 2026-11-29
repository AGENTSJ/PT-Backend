package user

import (
	"context"
	"strings"
	"time"

	"pt/core/apperror"
	"pt/core/auth"
	. "pt/features/user/models"
)

// UserService holds the user business logic.
type UserService struct {
	userRepo *UserRepository
}

// UserServiceInstance is the one UserService the app uses; other features
// import it instead of building their own.
var UserServiceInstance = &UserService{userRepo: userRepository}

// Register creates a regular user (auth.RoleUser) for authID, the verified
// Auth0 subject. Emails are stored in lower case, so the same address can't
// be registered twice with different casing. Registering an authID or email
// that's taken is a Conflict.
func (s *UserService) Register(ctx context.Context, authID string, req RegisterUserRequest) (*User, error) {
	dateOfBirth, err := time.Parse(time.DateOnly, req.DateOfBirth)
	if err != nil || !dateOfBirth.Before(time.Now()) {
		return nil, apperror.Validation(map[string]string{"dateOfBirth": "must be a past date (yyyy-MM-dd)"})
	}

	u := &User{
		Name:        strings.TrimSpace(req.Name),
		Email:       strings.ToLower(strings.TrimSpace(req.Email)),
		AuthID:      strings.TrimSpace(authID),
		Role:        auth.RoleUser,
		Gender:      req.Gender,
		DateOfBirth: &dateOfBirth,
	}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *UserService) GetByID(ctx context.Context, id int64) (*User, error) {
	return s.userRepo.GetByID(ctx, id)
}

func (s *UserService) GetByAuthID(ctx context.Context, authID string) (*User, error) {
	return s.userRepo.GetByAuthID(ctx, authID)
}

// Update changes the signed-in user's name, gender and date of birth.
func (s *UserService) Update(ctx context.Context, id int64, req UpdateUserRequest) (*User, error) {
	dateOfBirth, err := time.Parse(time.DateOnly, req.DateOfBirth)
	if err != nil || !dateOfBirth.Before(time.Now()) {
		return nil, apperror.Validation(map[string]string{"dateOfBirth": "must be a past date (yyyy-MM-dd)"})
	}

	u, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	u.Name = strings.TrimSpace(req.Name)
	u.Gender = req.Gender
	u.DateOfBirth = &dateOfBirth
	if err := s.userRepo.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}
