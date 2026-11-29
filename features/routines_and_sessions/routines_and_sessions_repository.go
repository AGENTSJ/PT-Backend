package routinesandsessions

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/routines_and_sessions/models"
)

// RoutinesAndSessionsRepository holds all SQL for routines, session history
// and the workouts in each. Every query is scoped to one user. It stores
// workout IDs only; the service loads the workouts.
type RoutinesAndSessionsRepository struct{}

// routinesAndSessionsRepository is the one RoutinesAndSessionsRepository the app uses.
var routinesAndSessionsRepository = &RoutinesAndSessionsRepository{}

// ---------------------------------------------------------------------------
// Routines
// ---------------------------------------------------------------------------

const routineColumns = `id, user_id, name, description, position, created_at`

// CreateRoutine saves rt at the end of the user's routines, with
// rt.WorkoutIDs in order, and fills in its ID, Position and CreatedAt. A name
// the user already has (any case) is a Conflict.
func (r *RoutinesAndSessionsRepository) CreateRoutine(ctx context.Context, rt *Routine) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO routines (user_id, name, description, position)
		 VALUES ($1, $2, $3, (SELECT COALESCE(MAX(position) + 1, 0) FROM routines WHERE user_id = $1))
		 RETURNING id, position, created_at`,
		rt.UserID, rt.Name, rt.Description,
	).Scan(&rt.ID, &rt.Position, &rt.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Routine with this name")
	}
	if err := saveRoutineWorkouts(ctx, tx, rt); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(ctx), "Routine")
}

// UpdateRoutine saves rt's name, description and ordered rt.WorkoutIDs,
// replacing the old list, and fills in Position and CreatedAt. Workouts kept
// in the routine keep the time they were added.
func (r *RoutinesAndSessionsRepository) UpdateRoutine(ctx context.Context, rt *Routine) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`UPDATE routines SET name = $3, description = $4 WHERE id = $1 AND user_id = $2
		 RETURNING position, created_at`,
		rt.ID, rt.UserID, rt.Name, rt.Description,
	).Scan(&rt.Position, &rt.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.NotFound("Routine not found")
	}
	if err != nil {
		return apperror.FromDB(err, "Routine with this name")
	}

	// A nil slice is sent as NULL, and "<> ALL(NULL)" matches nothing.
	keep := rt.WorkoutIDs
	if keep == nil {
		keep = []int64{}
	}
	_, err = tx.Exec(ctx,
		`DELETE FROM workouts_in_routine WHERE routine_id = $1 AND workout_id <> ALL($2)`, rt.ID, keep)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	if err := saveRoutineWorkouts(ctx, tx, rt); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(ctx), "Routine")
}

// saveRoutineWorkouts adds rt.WorkoutIDs to the routine at their index as
// position, or moves them there if already in it.
func saveRoutineWorkouts(ctx context.Context, tx pgx.Tx, rt *Routine) error {
	if len(rt.WorkoutIDs) == 0 {
		return nil
	}
	_, err := tx.Exec(ctx,
		`INSERT INTO workouts_in_routine (routine_id, workout_id, position)
		 SELECT $1::bigint, w, ord - 1 FROM unnest($2::bigint[]) WITH ORDINALITY AS t(w, ord)
		 ON CONFLICT (routine_id, workout_id) DO UPDATE SET position = EXCLUDED.position`,
		rt.ID, rt.WorkoutIDs)
	return apperror.FromDB(err, "Routine")
}

// ListRoutines returns all userID's routines in their order, each with its
// WorkoutIDs.
func (r *RoutinesAndSessionsRepository) ListRoutines(ctx context.Context, userID int64) ([]*Routine, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+routineColumns+` FROM routines WHERE user_id = $1 ORDER BY position, id`, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	return collectRoutines(ctx, rows)
}

// GetRoutine returns userID's routine with its WorkoutIDs. Another user's
// routine is NotFound.
func (r *RoutinesAndSessionsRepository) GetRoutine(ctx context.Context, userID, id int64) (*Routine, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+routineColumns+` FROM routines WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	routines, err := collectRoutines(ctx, rows)
	if err != nil {
		return nil, err
	}
	if len(routines) == 0 {
		return nil, apperror.NotFound("Routine not found")
	}
	return routines[0], nil
}

// collectRoutines reads routine rows and loads all their workout IDs in one
// more query.
func collectRoutines(ctx context.Context, rows pgx.Rows) ([]*Routine, error) {
	routines, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Routine, error) {
		rt := &Routine{WorkoutIDs: []int64{}}
		err := row.Scan(&rt.ID, &rt.UserID, &rt.Name, &rt.Description, &rt.Position, &rt.CreatedAt)
		return rt, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	if len(routines) == 0 {
		return routines, nil
	}

	byID := make(map[int64]*Routine, len(routines))
	ids := make([]int64, len(routines))
	for i, rt := range routines {
		byID[rt.ID] = rt
		ids[i] = rt.ID
	}

	linkRows, err := db.Main.Query(ctx,
		`SELECT routine_id, workout_id FROM workouts_in_routine
		 WHERE routine_id = ANY($1) ORDER BY routine_id, position`,
		ids)
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	var routineID, workoutID int64
	_, err = pgx.ForEachRow(linkRows, []any{&routineID, &workoutID}, func() error {
		byID[routineID].WorkoutIDs = append(byID[routineID].WorkoutIDs, workoutID)
		return nil
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	return routines, nil
}

// ReorderRoutines sets the order of userID's routines to routineIDs, which
// must list each of them exactly once.
func (r *RoutinesAndSessionsRepository) ReorderRoutines(ctx context.Context, userID int64, routineIDs []int64) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	var total int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM routines WHERE user_id = $1`, userID).Scan(&total); err != nil {
		return apperror.FromDB(err, "Routine")
	}
	tag, err := tx.Exec(ctx,
		`UPDATE routines r SET position = t.ord - 1
		 FROM unnest($2::bigint[]) WITH ORDINALITY AS t(id, ord)
		 WHERE r.id = t.id AND r.user_id = $1`,
		userID, routineIDs)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	if total != len(routineIDs) || tag.RowsAffected() != int64(total) {
		return apperror.Validation(map[string]string{"routineIds": "must list each of your routines exactly once"})
	}
	return apperror.FromDB(tx.Commit(ctx), "Routine")
}

func (r *RoutinesAndSessionsRepository) DeleteRoutine(ctx context.Context, userID, id int64) error {
	tag, err := db.Main.Exec(ctx, `DELETE FROM routines WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Routine not found")
	}
	return nil
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

// ListSessions returns userID's stored sessions between from and to
// (inclusive), newest first, each with its WorkoutIDs in the order added.
func (r *RoutinesAndSessionsRepository) ListSessions(ctx context.Context, userID int64, from, to time.Time) ([]*Session, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT id, user_id, date_key FROM session_history
		 WHERE user_id = $1 AND date_key BETWEEN $2 AND $3
		 ORDER BY date_key DESC`,
		userID, from, to)
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	sessions, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Session, error) {
		s := &Session{WorkoutIDs: []int64{}}
		err := row.Scan(&s.ID, &s.UserID, &s.DateKey)
		return s, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	if len(sessions) == 0 {
		return sessions, nil
	}

	byID := make(map[int64]*Session, len(sessions))
	ids := make([]int64, len(sessions))
	for i, s := range sessions {
		byID[s.ID] = s
		ids[i] = s.ID
	}

	linkRows, err := db.Main.Query(ctx,
		`SELECT session_history_id, workout_id FROM workouts_in_session
		 WHERE session_history_id = ANY($1) ORDER BY id`,
		ids)
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	var sessionID, workoutID int64
	_, err = pgx.ForEachRow(linkRows, []any{&sessionID, &workoutID}, func() error {
		byID[sessionID].WorkoutIDs = append(byID[sessionID].WorkoutIDs, workoutID)
		return nil
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	return sessions, nil
}

// AddSessionWorkouts appends workoutIDs, in order, to userID's session on
// date, creating the session first if needed. Workouts already in it are
// skipped.
func (r *RoutinesAndSessionsRepository) AddSessionWorkouts(ctx context.Context, userID int64, date time.Time, workoutIDs []int64) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	// The no-op DO UPDATE makes RETURNING give the id of an existing session too.
	var sessionID int64
	err = tx.QueryRow(ctx,
		`INSERT INTO session_history (user_id, date_key) VALUES ($1, $2)
		 ON CONFLICT (user_id, date_key) DO UPDATE SET date_key = EXCLUDED.date_key
		 RETURNING id`,
		userID, date,
	).Scan(&sessionID)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO workouts_in_session (session_history_id, workout_id)
		 SELECT $1::bigint, w FROM unnest($2::bigint[]) WITH ORDINALITY AS t(w, ord) ORDER BY ord
		 ON CONFLICT (session_history_id, workout_id) DO NOTHING`,
		sessionID, workoutIDs)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	return apperror.FromDB(tx.Commit(ctx), "Session")
}

// RemoveSessionWorkout takes a workout out of userID's session on date. The
// session itself stays, even if now empty.
func (r *RoutinesAndSessionsRepository) RemoveSessionWorkout(ctx context.Context, userID int64, date time.Time, workoutID int64) error {
	tag, err := db.Main.Exec(ctx,
		`DELETE FROM workouts_in_session ws USING session_history sh
		 WHERE ws.session_history_id = sh.id AND sh.user_id = $1 AND sh.date_key = $2 AND ws.workout_id = $3`,
		userID, date, workoutID)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Workout is not in this session")
	}
	return nil
}
