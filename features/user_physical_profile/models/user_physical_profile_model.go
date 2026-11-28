package models

import "time"

// ActivityLevel is how active a user is day to day.
type ActivityLevel string

const (
	ActivityLevelSedentary        ActivityLevel = "sedentary"
	ActivityLevelLightlyActive    ActivityLevel = "lightlyActive"
	ActivityLevelModeratelyActive ActivityLevel = "moderatelyActive"
	ActivityLevelVeryActive       ActivityLevel = "veryActive"
	ActivityLevelExtraActive      ActivityLevel = "extraActive"
)

// UserPhysicalProfile is one entry in a user's body measurement history.
// Height is in cm, Weight in kg. Profiles are never edited: a change adds a
// new profile and makes it the active one.
type UserPhysicalProfile struct {
	ID            int64         `json:"id"`
	UserID        int64         `json:"userId"`
	Height        float64       `json:"height"`
	Weight        float64       `json:"weight"`
	ActivityLevel ActivityLevel `json:"activityLevel"`
	CreatedAt     time.Time     `json:"createdAt"`
}

type CreatePhysicalProfileRequest struct {
	Height        float64       `json:"height"        validate:"gt=0,lte=300"`
	Weight        float64       `json:"weight"        validate:"gt=0,lte=700"`
	ActivityLevel ActivityLevel `json:"activityLevel" validate:"oneof=sedentary lightlyActive moderatelyActive veryActive extraActive"`
}
