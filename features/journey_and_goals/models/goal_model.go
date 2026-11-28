package models

import "time"

// UserGoal is one entry in a user's goal history. CalorieChangeGoal is the
// daily kcal deficit (cutting) or surplus (bulking); 0 means maintenance.
// TargetWeight is in kg. Goals are never edited: a change adds a new goal and
// makes it the active one, so journeys keep the goal they started with.
type UserGoal struct {
	ID                int64     `json:"id"`
	UserID            int64     `json:"userId"`
	CalorieChangeGoal float64   `json:"calorieChangeGoal"`
	StepGoal          int64     `json:"stepGoal"`
	TargetWeight      float64   `json:"targetWeight"`
	CreatedAt         time.Time `json:"createdAt"`
}
