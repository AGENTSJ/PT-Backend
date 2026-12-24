package routinesandsessions

import (
	"context"
	"database/sql"
	"errors"
	"time"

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
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`INSERT INTO routines (user_id, name, description, position)
		 OUTPUT inserted.id, inserted.position, inserted.created_at
		 SELECT @p1, @p2, @p3, COALESCE(MAX(position) + 1, 0) FROM routines WHERE user_id = @p1`,
		rt.UserID, rt.Name, rt.Description,
	).Scan(&rt.ID, &rt.Position, &rt.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Routine with this name")
	}
	if err := saveRoutineWorkouts(ctx, tx, rt); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(), "Routine")
}

// UpdateRoutine saves rt's name, description and ordered rt.WorkoutIDs,
// replacing the old list, and fills in Position and CreatedAt. Workouts kept
// in the routine keep the time they were added.
func (r *RoutinesAndSessionsRepository) UpdateRoutine(ctx context.Context, rt *Routine) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`UPDATE routines SET name = @p3, description = @p4, updated_at = SYSUTCDATETIME()
		 OUTPUT inserted.position, inserted.created_at
		 WHERE id = @p1 AND user_id = @p2 AND active = 1`,
		rt.ID, rt.UserID, rt.Name, rt.Description,
	).Scan(&rt.Position, &rt.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Routine not found")
	}
	if err != nil {
		return apperror.FromDB(err, "Routine with this name")
	}

	_, err = tx.ExecContext(ctx,
		`DELETE FROM workouts_in_routine
		 WHERE routine_id = @p1 AND workout_id NOT IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p2))`,
		rt.ID, db.IDsJSON(rt.WorkoutIDs))
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	if err := saveRoutineWorkouts(ctx, tx, rt); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(), "Routine")
}

// saveRoutineWorkouts adds rt.WorkoutIDs to the routine at their index as
// position, or moves them there if already in it.
func saveRoutineWorkouts(ctx context.Context, tx *sql.Tx, rt *Routine) error {
	if len(rt.WorkoutIDs) == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`MERGE workouts_in_routine WITH (HOLDLOCK) AS t
		 USING (SELECT CAST(value AS BIGINT) AS workout_id, CAST([key] AS INT) AS position FROM OPENJSON(@p2)) AS s
		    ON t.routine_id = @p1 AND t.workout_id = s.workout_id
		 WHEN MATCHED THEN UPDATE SET position = s.position, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (routine_id, workout_id, position) VALUES (@p1, s.workout_id, s.position);`,
		rt.ID, db.IDsJSON(rt.WorkoutIDs))
	return apperror.FromDB(err, "Routine")
}

// ListRoutines returns all userID's routines in their order, each with its
// WorkoutIDs.
func (r *RoutinesAndSessionsRepository) ListRoutines(ctx context.Context, userID int64) ([]*Routine, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+routineColumns+` FROM routines WHERE user_id = @p1 AND active = 1 ORDER BY position, id`, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	return collectRoutines(ctx, rows)
}

// GetRoutine returns userID's routine with its WorkoutIDs. Another user's
// routine is NotFound.
func (r *RoutinesAndSessionsRepository) GetRoutine(ctx context.Context, userID, id int64) (*Routine, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+routineColumns+` FROM routines WHERE id = @p1 AND user_id = @p2 AND active = 1`, id, userID)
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

// collectRoutines reads and closes routine rows, then loads all their
// workout IDs in one more query.
func collectRoutines(ctx context.Context, rows *sql.Rows) ([]*Routine, error) {
	defer rows.Close()
	routines := []*Routine{}
	for rows.Next() {
		rt := &Routine{WorkoutIDs: []int64{}}
		if err := rows.Scan(&rt.ID, &rt.UserID, &rt.Name, &rt.Description, &rt.Position, &rt.CreatedAt); err != nil {
			return nil, apperror.FromDB(err, "Routine")
		}
		routines = append(routines, rt)
	}
	if err := rows.Err(); err != nil {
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

	linkRows, err := db.Main.QueryContext(ctx,
		`SELECT routine_id, workout_id FROM workouts_in_routine
		 WHERE routine_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY routine_id, position`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	defer linkRows.Close()
	for linkRows.Next() {
		var routineID, workoutID int64
		if err := linkRows.Scan(&routineID, &workoutID); err != nil {
			return nil, apperror.FromDB(err, "Routine")
		}
		byID[routineID].WorkoutIDs = append(byID[routineID].WorkoutIDs, workoutID)
	}
	if err := linkRows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	return routines, nil
}

// ReorderRoutines sets the order of userID's routines to routineIDs, which
// must list each of them exactly once.
func (r *RoutinesAndSessionsRepository) ReorderRoutines(ctx context.Context, userID int64, routineIDs []int64) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	var total int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM routines WHERE user_id = @p1 AND active = 1`, userID).Scan(&total); err != nil {
		return apperror.FromDB(err, "Routine")
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE r SET position = CAST(t.[key] AS INT), updated_at = SYSUTCDATETIME()
		 FROM routines r
		 JOIN OPENJSON(@p2) t ON r.id = CAST(t.value AS BIGINT)
		 WHERE r.user_id = @p1 AND r.active = 1`,
		userID, db.IDsJSON(routineIDs))
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	n, _ := res.RowsAffected()
	if total != len(routineIDs) || n != int64(total) {
		return apperror.Validation(map[string]string{"routineIds": "must list each of your routines exactly once"})
	}
	return apperror.FromDB(tx.Commit(), "Routine")
}

// DeleteRoutine soft-deletes userID's routine (active = 0), so sync can tell
// other devices to drop it. Its workouts_in_routine rows stay, hidden with it,
// and its name is free for a new routine.
func (r *RoutinesAndSessionsRepository) DeleteRoutine(ctx context.Context, userID, id int64) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE routines SET active = 0, updated_at = SYSUTCDATETIME()
		 WHERE id = @p1 AND user_id = @p2 AND active = 1`,
		id, userID)
	if err != nil {
		return apperror.FromDB(err, "Routine")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Routine not found")
	}
	return nil
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

// CountSessions returns how many stored sessions userID has between from and
// to (inclusive).
func (r *RoutinesAndSessionsRepository) CountSessions(ctx context.Context, userID int64, from, to time.Time) (int, error) {
	var total int
	err := db.Main.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM session_history
		 WHERE user_id = @p1 AND date_key BETWEEN CAST(@p2 AS DATE) AND CAST(@p3 AS DATE)`,
		userID, from, to).Scan(&total)
	if err != nil {
		return 0, apperror.FromDB(err, "Session")
	}
	return total, nil
}

// ListSessions returns userID's stored sessions between from and to
// (inclusive), sorted by date (newest first when desc), skipping offset and
// returning at most limit. Each has its WorkoutIDs in the order added.
func (r *RoutinesAndSessionsRepository) ListSessions(ctx context.Context, userID int64, from, to time.Time, offset, limit int, desc bool) ([]*Session, error) {
	order := "ASC"
	if desc {
		order = "DESC"
	}
	rows, err := db.Main.QueryContext(ctx,
		`SELECT id, user_id, date_key FROM session_history
		 WHERE user_id = @p1 AND date_key BETWEEN CAST(@p2 AS DATE) AND CAST(@p3 AS DATE)
		 ORDER BY date_key `+order+`
		 OFFSET @p4 ROWS FETCH NEXT @p5 ROWS ONLY`,
		userID, from, to, offset, limit)
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	defer rows.Close()

	sessions := []*Session{}
	for rows.Next() {
		s := &Session{WorkoutIDs: []int64{}}
		if err := rows.Scan(&s.ID, &s.UserID, &s.DateKey); err != nil {
			return nil, apperror.FromDB(err, "Session")
		}
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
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

	linkRows, err := db.Main.QueryContext(ctx,
		`SELECT session_history_id, workout_id FROM workouts_in_session
		 WHERE session_history_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY id`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	defer linkRows.Close()
	for linkRows.Next() {
		var sessionID, workoutID int64
		if err := linkRows.Scan(&sessionID, &workoutID); err != nil {
			return nil, apperror.FromDB(err, "Session")
		}
		byID[sessionID].WorkoutIDs = append(byID[sessionID].WorkoutIDs, workoutID)
	}
	if err := linkRows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	return sessions, nil
}

// AddSessionWorkouts appends workoutIDs, in order, to userID's session on
// date, creating the session first if needed. Workouts already in it are
// skipped.
func (r *RoutinesAndSessionsRepository) AddSessionWorkouts(ctx context.Context, userID int64, date time.Time, workoutIDs []int64) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	// The UPDATE bumps an existing session's updated_at (sync sends it again
	// with its workouts), makes OUTPUT give its id, and locks the row until
	// commit, so concurrent adds to the same session run one after the other.
	var sessionID int64
	err = tx.QueryRowContext(ctx,
		`MERGE session_history WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, CAST(@p2 AS DATE))) AS s (user_id, date_key)
		    ON t.user_id = s.user_id AND t.date_key = s.date_key
		 WHEN MATCHED THEN UPDATE SET updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, date_key) VALUES (s.user_id, s.date_key)
		 OUTPUT inserted.id;`,
		userID, date,
	).Scan(&sessionID)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}

	// Identity values follow the ORDER BY of an INSERT ... SELECT, so the
	// workouts keep their order (ListSessions sorts by id).
	_, err = tx.ExecContext(ctx,
		`INSERT INTO workouts_in_session (session_history_id, workout_id)
		 SELECT @p1, w.workout_id
		 FROM (SELECT CAST(value AS BIGINT) AS workout_id, MIN(CAST([key] AS INT)) AS ord
		       FROM OPENJSON(@p2) GROUP BY CAST(value AS BIGINT)) w
		 WHERE NOT EXISTS (SELECT 1 FROM workouts_in_session
		                   WHERE session_history_id = @p1 AND workout_id = w.workout_id)
		 ORDER BY w.ord`,
		sessionID, db.IDsJSON(workoutIDs))
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	return apperror.FromDB(tx.Commit(), "Session")
}

// RemoveSessionWorkout takes a workout out of userID's session on date and
// bumps the session's updated_at. The session itself stays, even if now
// empty.
func (r *RoutinesAndSessionsRepository) RemoveSessionWorkout(ctx context.Context, userID int64, date time.Time, workoutID int64) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	res, err := tx.ExecContext(ctx,
		`DELETE ws
		 FROM workouts_in_session ws
		 JOIN session_history sh ON sh.id = ws.session_history_id
		 WHERE sh.user_id = @p1 AND sh.date_key = CAST(@p2 AS DATE) AND ws.workout_id = @p3`,
		userID, date, workoutID)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Workout is not in this session")
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE session_history SET updated_at = SYSUTCDATETIME()
		 WHERE user_id = @p1 AND date_key = CAST(@p2 AS DATE)`,
		userID, date)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	return apperror.FromDB(tx.Commit(), "Session")
}
