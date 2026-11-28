package models

// Workout is an entry in a user's workout catalog: an app default (UserID
// nil, read-only) or one of the user's custom workouts. ActiveSetCount is the
// number of the caller's active sets of it, so the app can total routine
// volume (Σ volume × active sets) without loading every set.
type Workout struct {
	ID             int64           `json:"id"`
	UserID         *int64          `json:"userId"` // nil for an app default workout
	Name           string          `json:"name"`
	Description    string          `json:"description"`
	ImageURL       *string         `json:"imageUrl"`
	Active         bool            `json:"active"`
	Volumes        []WorkoutVolume `json:"volumes"`
	ActiveSetCount int             `json:"activeSetCount"`
}

// WorkoutVolume is how much one set of a workout trains a muscle.
type WorkoutVolume struct {
	MuscleCode Muscle  `json:"muscleCode"`
	Volume     float64 `json:"volume"`
}

// WorkoutDetails is a Workout with the caller's own note and percentage drop
// on it. PercentageDrop nil means the app default.
type WorkoutDetails struct {
	Workout
	Note           *string  `json:"note"`
	PercentageDrop *float64 `json:"percentageDrop"`
}
