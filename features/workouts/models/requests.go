package models

// WorkoutRequest creates a custom workout, or replaces one's definition
// (including all its volumes) on update.
type WorkoutRequest struct {
	Name        string                 `json:"name"        validate:"notblank,max=100"`
	Description string                 `json:"description" validate:"max=5000"`
	ImageURL    *string                `json:"imageUrl"`
	Volumes     []WorkoutVolumeRequest `json:"volumes"     validate:"unique=MuscleCode,dive"`
}

type WorkoutVolumeRequest struct {
	MuscleCode Muscle  `json:"muscleCode" validate:"oneof=chest back frontDeltoid medialDeltoid rearDeltoid biceps triceps forearms abdominals obliques glutes quadriceps hamstrings calves traps lats neck lowerBack hipFlexors adductors abductors"`
	Volume     float64 `json:"volume"     validate:"gt=0,lte=100"`
}

// WorkoutNoteRequest: a blank note removes the note.
type WorkoutNoteRequest struct {
	Note string `json:"note" validate:"max=5000"`
}

type PercentageDropRequest struct {
	PercentageDrop float64 `json:"percentageDrop" validate:"gte=0,lt=100"`
}

// CreateWorkoutSetRequest: Value is the weight in kg.
type CreateWorkoutSetRequest struct {
	WorkoutID int64   `json:"workoutId" validate:"gt=0"`
	Value     float64 `json:"value"     validate:"gte=0,lte=1000"`
}

type UpdateWorkoutSetRequest struct {
	IsActive *bool `json:"isActive" validate:"required"`
}

// WorkSetLogRequest: Value is the number of reps.
type WorkSetLogRequest struct {
	Value int `json:"value" validate:"gt=0,lte=1000"`
}
