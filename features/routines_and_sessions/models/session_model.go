package models

import (
	"time"

	workoutsmodels "pt/features/workouts/models"
)

// Session is what a user trained on one date (DateKey, the user's local date
// at midnight UTC): the workouts in the order they were added, including ones
// since removed from the catalog. The reps lifted are in each set's logs for
// that date. ID is 0 for a date with nothing yet.
type Session struct {
	ID         int64                     `json:"id"`
	UserID     int64                     `json:"userId"`
	DateKey    time.Time                 `json:"dateKey"`
	WorkoutIDs []int64                   `json:"-"`
	Workouts   []*workoutsmodels.Workout `json:"workouts"`
}
