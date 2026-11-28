package models

import (
	"time"

	workoutsmodels "pt/features/workouts/models"
)

// Routine is a user's custom, reusable list of workouts. Routines are ordered
// by Position. WorkoutIDs is the stored order; Workouts are those still in
// the catalog, in that order.
type Routine struct {
	ID          int64                     `json:"id"`
	UserID      int64                     `json:"userId"`
	Name        string                    `json:"name"`
	Description string                    `json:"description"`
	Position    int                       `json:"position"`
	CreatedAt   time.Time                 `json:"createdAt"`
	WorkoutIDs  []int64                   `json:"-"`
	Workouts    []*workoutsmodels.Workout `json:"workouts"`
}
