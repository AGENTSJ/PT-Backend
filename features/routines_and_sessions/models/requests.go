package models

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
