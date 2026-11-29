package routinesandsessions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pt/core/apperror"
	. "pt/features/routines_and_sessions/models"
	"pt/features/workouts"
	workoutsmodels "pt/features/workouts/models"
)

// maxSessionRange is the widest from..to range ListSessions accepts, in days.
const maxSessionRange = 366

// RoutinesAndSessionsService holds the business logic for a user's custom
// routines and session history.
type RoutinesAndSessionsService struct {
	routinesAndSessionsRepo *RoutinesAndSessionsRepository
	workoutsService         *workouts.WorkoutsService
}

// RoutinesAndSessionsServiceInstance is the one RoutinesAndSessionsService the
// app uses. It reads workouts through the shared workouts service.
var RoutinesAndSessionsServiceInstance = &RoutinesAndSessionsService{routinesAndSessionsRepo: routinesAndSessionsRepository, workoutsService: workouts.WorkoutsServiceInstance}

// ---------------------------------------------------------------------------
// Routines
// ---------------------------------------------------------------------------

// CreateRoutine adds a routine at the end of the user's routines. Routine
// names are unique per user.
func (s *RoutinesAndSessionsService) CreateRoutine(ctx context.Context, userID int64, req CreateRoutineRequest) (*Routine, error) {
	workoutList, err := s.workoutsService.GetActiveWorkouts(ctx, userID, req.WorkoutIDs, "workoutIds")
	if err != nil {
		return nil, err
	}
	rt := &Routine{
		UserID:      userID,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		WorkoutIDs:  req.WorkoutIDs,
		Workouts:    workoutList,
	}
	if err := s.routinesAndSessionsRepo.CreateRoutine(ctx, rt); err != nil {
		return nil, err
	}
	return rt, nil
}

func (s *RoutinesAndSessionsService) ListRoutines(ctx context.Context, userID int64) ([]*Routine, error) {
	routines, err := s.routinesAndSessionsRepo.ListRoutines(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.loadRoutineWorkouts(ctx, userID, routines); err != nil {
		return nil, err
	}
	return routines, nil
}

func (s *RoutinesAndSessionsService) GetRoutine(ctx context.Context, userID, id int64) (*Routine, error) {
	rt, err := s.routinesAndSessionsRepo.GetRoutine(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if err := s.loadRoutineWorkouts(ctx, userID, []*Routine{rt}); err != nil {
		return nil, err
	}
	return rt, nil
}

// UpdateRoutine replaces a routine's name, description and ordered workouts.
func (s *RoutinesAndSessionsService) UpdateRoutine(ctx context.Context, userID, id int64, req UpdateRoutineRequest) (*Routine, error) {
	workoutList, err := s.workoutsService.GetActiveWorkouts(ctx, userID, req.WorkoutIDs, "workoutIds")
	if err != nil {
		return nil, err
	}
	rt := &Routine{
		ID:          id,
		UserID:      userID,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		WorkoutIDs:  req.WorkoutIDs,
		Workouts:    workoutList,
	}
	if err := s.routinesAndSessionsRepo.UpdateRoutine(ctx, rt); err != nil {
		return nil, err
	}
	return rt, nil
}

// ReorderRoutines sets the order of all the user's routines and returns them
// in it.
func (s *RoutinesAndSessionsService) ReorderRoutines(ctx context.Context, userID int64, req ReorderRoutinesRequest) ([]*Routine, error) {
	if err := s.routinesAndSessionsRepo.ReorderRoutines(ctx, userID, req.RoutineIDs); err != nil {
		return nil, err
	}
	return s.ListRoutines(ctx, userID)
}

// DeleteRoutine removes a routine. Its workouts stay in the catalog.
func (s *RoutinesAndSessionsService) DeleteRoutine(ctx context.Context, userID, id int64) error {
	return s.routinesAndSessionsRepo.DeleteRoutine(ctx, userID, id)
}

// loadRoutineWorkouts fills each routine's Workouts from its WorkoutIDs, with one
// lookup for all routines. Workouts removed from the catalog are left out;
// the next update of the routine drops them for good.
func (s *RoutinesAndSessionsService) loadRoutineWorkouts(ctx context.Context, userID int64, routines []*Routine) error {
	var ids []int64
	for _, rt := range routines {
		ids = append(ids, rt.WorkoutIDs...)
	}
	byID, err := s.workoutsService.GetWorkoutsByIDs(ctx, userID, ids)
	if err != nil {
		return err
	}
	for _, rt := range routines {
		rt.Workouts = make([]*workoutsmodels.Workout, 0, len(rt.WorkoutIDs))
		for _, id := range rt.WorkoutIDs {
			if w, ok := byID[id]; ok && w.Active {
				rt.Workouts = append(rt.Workouts, w)
			}
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

// GetSession returns the session for date. A date with nothing trained yet
// gets an unsaved empty session (ID 0); it is stored when a workout is first
// added to it.
func (s *RoutinesAndSessionsService) GetSession(ctx context.Context, userID int64, date time.Time) (*Session, error) {
	sessions, err := s.routinesAndSessionsRepo.ListSessions(ctx, userID, date, date)
	if err != nil {
		return nil, err
	}
	if len(sessions) == 0 {
		return &Session{UserID: userID, DateKey: date, Workouts: []*workoutsmodels.Workout{}}, nil
	}
	if err := s.loadSessionWorkouts(ctx, userID, sessions); err != nil {
		return nil, err
	}
	return sessions[0], nil
}

// ListSessions returns the stored sessions from from to to (inclusive),
// newest first.
func (s *RoutinesAndSessionsService) ListSessions(ctx context.Context, userID int64, from, to time.Time) ([]*Session, error) {
	if to.Before(from) {
		return nil, apperror.BadRequest("to must not be before from")
	}
	if to.Sub(from) >= maxSessionRange*24*time.Hour {
		return nil, apperror.BadRequest(fmt.Sprintf("Date range must be at most %d days", maxSessionRange))
	}
	sessions, err := s.routinesAndSessionsRepo.ListSessions(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	if err := s.loadSessionWorkouts(ctx, userID, sessions); err != nil {
		return nil, err
	}
	return sessions, nil
}

// AddSessionWorkouts appends workouts to the session on date, e.g. the ones
// picked or all of a routine's. Workouts already in it are skipped.
func (s *RoutinesAndSessionsService) AddSessionWorkouts(ctx context.Context, userID int64, date time.Time, req AddSessionWorkoutsRequest) (*Session, error) {
	if _, err := s.workoutsService.GetActiveWorkouts(ctx, userID, req.WorkoutIDs, "workoutIds"); err != nil {
		return nil, err
	}
	if err := s.routinesAndSessionsRepo.AddSessionWorkouts(ctx, userID, date, req.WorkoutIDs); err != nil {
		return nil, err
	}
	return s.GetSession(ctx, userID, date)
}

// RemoveSessionWorkout takes a workout out of the session on date. Sets the
// user logged that day stay logged.
func (s *RoutinesAndSessionsService) RemoveSessionWorkout(ctx context.Context, userID int64, date time.Time, workoutID int64) (*Session, error) {
	if err := s.routinesAndSessionsRepo.RemoveSessionWorkout(ctx, userID, date, workoutID); err != nil {
		return nil, err
	}
	return s.GetSession(ctx, userID, date)
}

// loadSessionWorkouts fills each session's Workouts from its WorkoutIDs, with one
// lookup for all sessions. Removed workouts are kept: a session is history.
func (s *RoutinesAndSessionsService) loadSessionWorkouts(ctx context.Context, userID int64, sessions []*Session) error {
	var ids []int64
	for _, session := range sessions {
		ids = append(ids, session.WorkoutIDs...)
	}
	byID, err := s.workoutsService.GetWorkoutsByIDs(ctx, userID, ids)
	if err != nil {
		return err
	}
	for _, session := range sessions {
		session.Workouts = make([]*workoutsmodels.Workout, 0, len(session.WorkoutIDs))
		for _, id := range session.WorkoutIDs {
			if w, ok := byID[id]; ok {
				session.Workouts = append(session.Workouts, w)
			}
		}
	}
	return nil
}
