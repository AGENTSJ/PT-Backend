package workouts

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pt/core/apperror"
	. "pt/features/workouts/models"
)

// WorkoutsService holds the business logic for the workout catalog and the
// user's sets, logs and fatigue. Fatigue-adjusted reps and progression stay
// in the app. The routines_and_sessions feature uses it to check and load
// the workouts it points at.
type WorkoutsService struct {
	workoutsRepo *WorkoutsRepository
}

// WorkoutsServiceInstance is the one WorkoutsService the app uses; other features
// import it instead of building their own.
var WorkoutsServiceInstance = &WorkoutsService{workoutsRepo: workoutsRepository}

// CreateWorkout adds a custom workout of userID to the catalog.
func (s *WorkoutsService) CreateWorkout(ctx context.Context, userID int64, req WorkoutRequest) (*WorkoutDetails, error) {
	w := newWorkout(userID, req)
	if err := s.workoutsRepo.CreateWorkout(ctx, w); err != nil {
		return nil, err
	}
	return &WorkoutDetails{Workout: *w}, nil
}

// ListWorkouts returns the active catalog, or only the workouts matching search.
func (s *WorkoutsService) ListWorkouts(ctx context.Context, userID int64, search string) ([]*Workout, error) {
	return s.workoutsRepo.ListWorkouts(ctx, userID, strings.TrimSpace(search))
}

func (s *WorkoutsService) GetWorkout(ctx context.Context, userID, id int64) (*WorkoutDetails, error) {
	return s.workoutsRepo.GetWorkoutDetails(ctx, userID, id)
}

// UpdateWorkout replaces the definition of one of the user's custom
// workouts. Default workouts can't be edited by users.
func (s *WorkoutsService) UpdateWorkout(ctx context.Context, userID, id int64, req WorkoutRequest) (*WorkoutDetails, error) {
	w := newWorkout(userID, req)
	w.ID = id
	if err := s.workoutsRepo.UpdateWorkout(ctx, w); err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetWorkoutDetails(ctx, userID, id)
}

// DeleteWorkout removes a custom workout from the catalog. Routines stop
// showing it; sessions and logged sets keep it.
func (s *WorkoutsService) DeleteWorkout(ctx context.Context, userID, id int64) error {
	return s.workoutsRepo.DeactivateWorkout(ctx, userID, id)
}

func newWorkout(userID int64, req WorkoutRequest) *Workout {
	w := &Workout{
		UserID:      &userID,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		ImageURL:    req.ImageURL,
		Active:      true,
		Volumes:     make([]WorkoutVolume, 0, len(req.Volumes)),
	}
	for _, v := range req.Volumes {
		w.Volumes = append(w.Volumes, WorkoutVolume{MuscleCode: v.MuscleCode, Volume: v.Volume})
	}
	return w
}

// SaveNote sets the user's note on a workout; a blank note removes it.
func (s *WorkoutsService) SaveNote(ctx context.Context, userID, workoutID int64, req WorkoutNoteRequest) (*WorkoutDetails, error) {
	if _, err := s.GetActiveWorkout(ctx, userID, workoutID); err != nil {
		return nil, err
	}
	note := strings.TrimSpace(req.Note)
	var err error
	if note == "" {
		err = s.workoutsRepo.DeleteNote(ctx, userID, workoutID)
	} else {
		err = s.workoutsRepo.UpsertNote(ctx, userID, workoutID, note)
	}
	if err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetWorkoutDetails(ctx, userID, workoutID)
}

func (s *WorkoutsService) SetPercentageDrop(ctx context.Context, userID, workoutID int64, req PercentageDropRequest) (*WorkoutDetails, error) {
	if _, err := s.GetActiveWorkout(ctx, userID, workoutID); err != nil {
		return nil, err
	}
	if err := s.workoutsRepo.UpsertPercentageDrop(ctx, userID, workoutID, req.PercentageDrop); err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetWorkoutDetails(ctx, userID, workoutID)
}

// ResetPercentageDrop removes the user's percentage drop so the app default
// applies again.
func (s *WorkoutsService) ResetPercentageDrop(ctx context.Context, userID, workoutID int64) (*WorkoutDetails, error) {
	if _, err := s.workoutsRepo.GetWorkout(ctx, userID, workoutID); err != nil {
		return nil, err
	}
	if err := s.workoutsRepo.DeletePercentageDrop(ctx, userID, workoutID); err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetWorkoutDetails(ctx, userID, workoutID)
}

// ---------------------------------------------------------------------------
// Sets, logs and fatigue
// ---------------------------------------------------------------------------

// maxFatigueRange is the widest from..to range for fatigue, in days.
const maxFatigueRange = 366

// CreateSet adds an active set to a workout still in the catalog. Several
// sets can share a weight.
func (s *WorkoutsService) CreateSet(ctx context.Context, userID int64, req CreateWorkoutSetRequest) (*WorkoutSet, error) {
	if _, err := s.GetActiveWorkout(ctx, userID, req.WorkoutID); err != nil {
		return nil, err
	}
	set := &WorkoutSet{
		UserID:    userID,
		WorkoutID: req.WorkoutID,
		Value:     req.Value,
		IsActive:  true,
		Logs:      []WorkSetLog{},
	}
	if err := s.workoutsRepo.CreateSet(ctx, set); err != nil {
		return nil, err
	}
	return set, nil
}

// ListSets returns the user's sets of a workout with their logs and PR.
// ListSets returns the user's sets of workoutID, or all their sets when
// workoutID is nil.
func (s *WorkoutsService) ListSets(ctx context.Context, userID int64, workoutID *int64) ([]*WorkoutSet, error) {
	return s.workoutsRepo.ListSets(ctx, userID, workoutID)
}

// UpdateSet enables or disables a set. Disabled sets keep their logs but
// can't be logged.
func (s *WorkoutsService) UpdateSet(ctx context.Context, userID, id int64, req UpdateWorkoutSetRequest) (*WorkoutSet, error) {
	if err := s.workoutsRepo.UpdateSetActive(ctx, userID, id, *req.IsActive); err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetSet(ctx, userID, id)
}

// DeleteSet removes a set; its logs are hidden with it (soft delete).
func (s *WorkoutsService) DeleteSet(ctx context.Context, userID, id int64) error {
	return s.workoutsRepo.DeleteSet(ctx, userID, id)
}

// LogSet records the reps done on a set on date, replacing that date's log
// if there is one. It returns the set with its updated logs and PR.
func (s *WorkoutsService) LogSet(ctx context.Context, userID, setID int64, date time.Time, req WorkSetLogRequest) (*WorkoutSet, error) {
	set, err := s.workoutsRepo.GetSet(ctx, userID, setID)
	if err != nil {
		return nil, err
	}
	if !set.IsActive {
		return nil, apperror.Conflict("Set is disabled")
	}
	l := &WorkSetLog{WorkoutSetID: setID, LogDate: date, Value: req.Value}
	if err := s.workoutsRepo.UpsertLog(ctx, l); err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetSet(ctx, userID, setID)
}

// DeleteSetLog undoes the log of a set on date and returns the set with its
// updated logs and PR.
func (s *WorkoutsService) DeleteSetLog(ctx context.Context, userID, setID int64, date time.Time) (*WorkoutSet, error) {
	if err := s.workoutsRepo.DeleteLog(ctx, userID, setID, date); err != nil {
		return nil, err
	}
	return s.workoutsRepo.GetSet(ctx, userID, setID)
}

// ListDailyFatigue returns per-muscle fatigue for each date from from to to
// (inclusive) that has logged sets, oldest first.
func (s *WorkoutsService) ListDailyFatigue(ctx context.Context, userID int64, from, to time.Time) ([]*DailyFatigue, error) {
	if to.Before(from) {
		return nil, apperror.BadRequest("to must not be before from")
	}
	if to.Sub(from) >= maxFatigueRange*24*time.Hour {
		return nil, apperror.BadRequest(fmt.Sprintf("Date range must be at most %d days", maxFatigueRange))
	}
	return s.workoutsRepo.ListDailyFatigue(ctx, userID, from, to)
}

// ---------------------------------------------------------------------------
// Used by other features
// ---------------------------------------------------------------------------

// GetWorkoutsByIDs returns the workouts among ids the user can see, active or
// not, keyed by ID.
func (s *WorkoutsService) GetWorkoutsByIDs(ctx context.Context, userID int64, ids []int64) (map[int64]*Workout, error) {
	return s.workoutsRepo.GetWorkoutsByIDs(ctx, userID, ids)
}

// GetActiveWorkout returns the workout if the user can see it and it is
// still in the catalog.
func (s *WorkoutsService) GetActiveWorkout(ctx context.Context, userID, id int64) (*Workout, error) {
	w, err := s.workoutsRepo.GetWorkout(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if !w.Active {
		return nil, apperror.Conflict("Workout has been removed")
	}
	return w, nil
}

// GetActiveWorkouts returns the workouts of ids, in that order. Each must be
// an active workout the user can see; otherwise the failing positions of the
// request field are reported, e.g. "workoutIds[2]".
func (s *WorkoutsService) GetActiveWorkouts(ctx context.Context, userID int64, ids []int64, field string) ([]*Workout, error) {
	byID, err := s.workoutsRepo.GetWorkoutsByIDs(ctx, userID, ids)
	if err != nil {
		return nil, err
	}
	workouts := make([]*Workout, 0, len(ids))
	fields := map[string]string{}
	for i, id := range ids {
		w, ok := byID[id]
		if !ok || !w.Active {
			fields[fmt.Sprintf("%s[%d]", field, i)] = "is not an available workout"
			continue
		}
		workouts = append(workouts, w)
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}
	return workouts, nil
}
