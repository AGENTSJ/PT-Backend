package models

import "time"

// WorkoutSet is a user's set of a workout at Value kg. PR is the most reps
// ever logged on it (0 if never logged). Logs are oldest first.
type WorkoutSet struct {
	ID        int64        `json:"id"`
	UserID    int64        `json:"userId"`
	WorkoutID int64        `json:"workoutId"`
	Value     float64      `json:"value"`
	IsActive  bool         `json:"isActive"`
	PR        int          `json:"pr"`
	Logs      []WorkSetLog `json:"logs"`
}

// WorkSetLog is Value reps done on a set on LogDate (the user's local date,
// at midnight UTC). A set has at most one log per date.
type WorkSetLog struct {
	ID           int64     `json:"id"`
	WorkoutSetID int64     `json:"workoutSetId"`
	LogDate      time.Time `json:"logDate"`
	Value        int       `json:"value"`
	CreatedAt    time.Time `json:"createdAt"`
}

// DailyFatigue is, per muscle, the total volume of the sets logged on Date:
// every log adds its workout's current volumes. Computed, never stored.
type DailyFatigue struct {
	Date    time.Time          `json:"date"`
	Muscles map[Muscle]float64 `json:"muscles"`
}
