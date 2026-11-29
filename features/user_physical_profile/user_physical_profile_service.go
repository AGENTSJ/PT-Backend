package userphysicalprofile

import (
	"context"
	"time"

	. "pt/features/user_physical_profile/models"
)

// UserPhysicalProfileService holds the business logic for a user's physical profile
// history (height, weight, activity level).
type UserPhysicalProfileService struct {
	userPhysicalProfileRepo *UserPhysicalProfileRepository
}

// UserPhysicalProfileServiceInstance is the one UserPhysicalProfileService the app uses; other features
// import it instead of building their own.
var UserPhysicalProfileServiceInstance = &UserPhysicalProfileService{userPhysicalProfileRepo: userPhysicalProfileRepository}

// CreatePhysicalProfile records new measurements and makes them the active profile.
// Earlier profiles are kept as history.
func (s *UserPhysicalProfileService) CreatePhysicalProfile(ctx context.Context, userID int64, req CreatePhysicalProfileRequest) (*UserPhysicalProfile, error) {
	p := &UserPhysicalProfile{
		UserID:        userID,
		Height:        req.Height,
		Weight:        req.Weight,
		ActivityLevel: req.ActivityLevel,
	}
	if err := s.userPhysicalProfileRepo.CreatePhysicalProfile(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

// GetActivePhysicalProfile returns nil if the user has no profile yet.
func (s *UserPhysicalProfileService) GetActivePhysicalProfile(ctx context.Context, userID int64) (*UserPhysicalProfile, error) {
	return s.userPhysicalProfileRepo.GetActivePhysicalProfile(ctx, userID)
}

// GetPhysicalProfileOn returns the profile the user had on date: their latest profile
// created by the end of that day (UTC), or nil if there is none.
func (s *UserPhysicalProfileService) GetPhysicalProfileOn(ctx context.Context, userID int64, date time.Time) (*UserPhysicalProfile, error) {
	return s.userPhysicalProfileRepo.GetPhysicalProfileBefore(ctx, userID, date.AddDate(0, 0, 1))
}

func (s *UserPhysicalProfileService) ListPhysicalProfiles(ctx context.Context, userID int64) ([]*UserPhysicalProfile, error) {
	return s.userPhysicalProfileRepo.ListPhysicalProfiles(ctx, userID)
}
