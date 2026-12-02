package models

import "pt/core"

// CreateRoutineRequest: WorkoutIDs is optional and in routine order.
type CreateRoutineRequest struct {
	Name        string  `json:"name"        validate:"notblank,max=100"`
	Description string  `json:"description" validate:"max=5000"`
	WorkoutIDs  []int64 `json:"workoutIds"  validate:"max=100,unique,dive,gt=0"`
}

// UpdateRoutineRequest replaces the routine's name, description and its
// full, ordered list of workouts. WorkoutIDs is required (send [] to empty
// it) so a missing field can't clear the routine by accident.
type UpdateRoutineRequest struct {
	Name        string  `json:"name"        validate:"notblank,max=100"`
	Description string  `json:"description" validate:"max=5000"`
	WorkoutIDs  []int64 `json:"workoutIds"  validate:"required,max=100,unique,dive,gt=0"`
}

// ReorderRoutinesRequest lists every one of the user's routine IDs, in the
// new order.
type ReorderRoutinesRequest struct {
	RoutineIDs []int64 `json:"routineIds" validate:"required,unique,dive,gt=0"`
}

type AddSessionWorkoutsRequest struct {
	WorkoutIDs []int64 `json:"workoutIds" validate:"min=1,max=100,unique,dive,gt=0"`
}

// ListSessionsRequest is GET /sessions?year=&month=&day=&desc=&page=&limit=.
// Year, Month and Day narrow the sessions to a year, a month of a year or one
// date; all nil means every session. A month needs a year and a day needs a
// month. Sessions are sorted by date, newest first unless Desc is false.
type ListSessionsRequest struct {
	Year  *int `json:"year"  validate:"required_with=Month,omitempty,min=1,max=9999"`
	Month *int `json:"month" validate:"required_with=Day,omitempty,min=1,max=12"`
	Day   *int `json:"day"   validate:"omitempty,min=1,max=31"`
	Desc  bool `json:"desc"`
	core.PageRequest
}
