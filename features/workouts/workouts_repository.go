package workouts

import (
	"context"
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/workouts/models"
)

// WorkoutsRepository holds all SQL for the workout catalog, volumes, notes,
// percentage drops, sets, logs and fatigue. Each public method is one complete storage operation:
// if it touches several tables it handles the transaction itself.
type WorkoutsRepository struct{}

// workoutsRepository is the one WorkoutsRepository the app uses.
var workoutsRepository = &WorkoutsRepository{}

// likeEscaper escapes LIKE wildcards so a search term matches literally. The
// queries use ESCAPE '\'. "[" is a wildcard in SQL Server too.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`, `[`, `\[`)

const workoutColumns = `id, user_id, name, description, image_url, active`

func scanWorkout(row db.Row) (*Workout, error) {
	w := &Workout{}
	err := row.Scan(&w.ID, &w.UserID, &w.Name, &w.Description, &w.ImageURL, &w.Active)
	return w, err
}

// CreateWorkout saves w and its volumes atomically and fills in its ID.
func (r *WorkoutsRepository) CreateWorkout(ctx context.Context, w *Workout) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`INSERT INTO workouts (user_id, name, description, image_url)
		 OUTPUT inserted.id, inserted.active
		 VALUES (@p1, @p2, @p3, @p4)`,
		w.UserID, w.Name, w.Description, w.ImageURL,
	).Scan(&w.ID, &w.Active)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	if err := insertVolumes(ctx, tx, w); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(), "Workout")
}

// UpdateWorkout replaces the definition and volumes of the user's active
// custom workout w. Default workouts and other users' workouts are NotFound.
func (r *WorkoutsRepository) UpdateWorkout(ctx context.Context, w *Workout) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	res, err := tx.ExecContext(ctx,
		`UPDATE workouts SET name = @p3, description = @p4, image_url = @p5, updated_at = SYSUTCDATETIME()
		 WHERE id = @p1 AND user_id = @p2 AND active = 1`,
		w.ID, w.UserID, w.Name, w.Description, w.ImageURL,
	)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Workout not found")
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM workout_volumes WHERE workout_id = @p1`, w.ID); err != nil {
		return apperror.FromDB(err, "Workout volume")
	}
	if err := insertVolumes(ctx, tx, w); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(), "Workout")
}

func insertVolumes(ctx context.Context, tx *sql.Tx, w *Workout) error {
	if len(w.Volumes) == 0 {
		return nil
	}
	type volumeRow struct {
		Muscle string
		Volume float64
	}
	volumes := make([]volumeRow, len(w.Volumes))
	for i, v := range w.Volumes {
		volumes[i] = volumeRow{Muscle: string(v.MuscleCode), Volume: v.Volume}
	}
	volumesJSON, err := json.Marshal(volumes)
	if err != nil {
		return apperror.Internal(err)
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO workout_volumes (workout_id, muscle_code, volume)
		 SELECT @p1, muscle_code, volume
		 FROM OPENJSON(@p2) WITH (muscle_code NVARCHAR(MAX) '$.Muscle', volume FLOAT '$.Volume')`,
		w.ID, string(volumesJSON),
	)
	return apperror.FromDB(err, "Workout volume")
}

// ListWorkouts returns the active default workouts and userID's active custom
// workouts, sorted by name. With a search term it returns at most 50 matching
// workouts, best first: names starting with the term, then names with a word
// starting with it, then names containing it. Matching ignores case (the
// database collation is case-insensitive).
func (r *WorkoutsRepository) ListWorkouts(ctx context.Context, userID int64, search string) ([]*Workout, error) {
	var rows *sql.Rows
	var err error
	if search == "" {
		rows, err = db.Main.QueryContext(ctx,
			`SELECT `+workoutColumns+` FROM workouts
			 WHERE (user_id = @p1 OR user_id IS NULL) AND active = 1
			 ORDER BY name`,
			userID)
	} else {
		rows, err = db.Main.QueryContext(ctx,
			`SELECT TOP 50 `+workoutColumns+` FROM workouts
			 WHERE (user_id = @p1 OR user_id IS NULL) AND active = 1 AND name LIKE N'%' + @p2 + N'%' ESCAPE N'\'
			 ORDER BY CASE
			              WHEN name LIKE @p2 + N'%' ESCAPE N'\' THEN 0
			              WHEN N' ' + name LIKE N'% ' + @p2 + N'%' ESCAPE N'\' THEN 1
			              ELSE 2
			          END,
			          name`,
			userID, likeEscaper.Replace(search))
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	workouts, err := collectWorkouts(rows)
	if err != nil {
		return nil, err
	}
	if err := r.fillWorkouts(ctx, userID, workouts); err != nil {
		return nil, err
	}
	return workouts, nil
}

// collectWorkouts reads and closes workout rows.
func collectWorkouts(rows *sql.Rows) ([]*Workout, error) {
	defer rows.Close()
	workouts := []*Workout{}
	for rows.Next() {
		w, err := scanWorkout(rows)
		if err != nil {
			return nil, apperror.FromDB(err, "Workout")
		}
		workouts = append(workouts, w)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	return workouts, nil
}

// GetWorkoutsByIDs loads the default and userID's custom workouts among ids,
// active or not, keyed by ID. IDs the user can't see are missing from the map.
func (r *WorkoutsRepository) GetWorkoutsByIDs(ctx context.Context, userID int64, ids []int64) (map[int64]*Workout, error) {
	byID := make(map[int64]*Workout, len(ids))
	if len(ids) == 0 {
		return byID, nil
	}
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+workoutColumns+` FROM workouts
		 WHERE id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) AND (user_id = @p2 OR user_id IS NULL)`,
		db.IDsJSON(ids), userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	workouts, err := collectWorkouts(rows)
	if err != nil {
		return nil, err
	}
	if err := r.fillWorkouts(ctx, userID, workouts); err != nil {
		return nil, err
	}
	for _, w := range workouts {
		byID[w.ID] = w
	}
	return byID, nil
}

// GetWorkout returns a default workout or userID's custom workout, active or
// not. Another user's workout is NotFound.
func (r *WorkoutsRepository) GetWorkout(ctx context.Context, userID, id int64) (*Workout, error) {
	byID, err := r.GetWorkoutsByIDs(ctx, userID, []int64{id})
	if err != nil {
		return nil, err
	}
	w, ok := byID[id]
	if !ok {
		return nil, apperror.NotFound("Workout not found")
	}
	return w, nil
}

// GetWorkoutDetails returns GetWorkout's workout with userID's note and
// percentage drop.
func (r *WorkoutsRepository) GetWorkoutDetails(ctx context.Context, userID, id int64) (*WorkoutDetails, error) {
	w, err := r.GetWorkout(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	d := &WorkoutDetails{Workout: *w}
	err = db.Main.QueryRowContext(ctx,
		`SELECT (SELECT note FROM workout_notes WHERE workout_id = @p1 AND user_id = @p2),
		        (SELECT drop_percent FROM workout_percentage_drops WHERE workout_id = @p1 AND user_id = @p2)`,
		id, userID,
	).Scan(&d.Note, &d.PercentageDrop)
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	return d, nil
}

// DeactivateWorkout soft-deletes userID's custom workout: it leaves the
// catalog, but routines, sessions and sets keep pointing at it. Default
// workouts are NotFound here.
func (r *WorkoutsRepository) DeactivateWorkout(ctx context.Context, userID, id int64) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE workouts SET active = 0, updated_at = SYSUTCDATETIME() WHERE id = @p1 AND user_id = @p2 AND active = 1`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Workout not found")
	}
	return nil
}

// fillWorkouts loads the volumes of workouts and userID's active set count on
// each, with one query each however many workouts there are.
func (r *WorkoutsRepository) fillWorkouts(ctx context.Context, userID int64, workouts []*Workout) error {
	if len(workouts) == 0 {
		return nil
	}
	byID := make(map[int64]*Workout, len(workouts))
	ids := make([]int64, 0, len(workouts))
	for _, w := range workouts {
		w.Volumes = []WorkoutVolume{}
		byID[w.ID] = w
		ids = append(ids, w.ID)
	}
	idsJSON := db.IDsJSON(ids)

	if err := fillVolumes(ctx, byID, idsJSON); err != nil {
		return apperror.FromDB(err, "Workout volume")
	}
	if err := fillActiveSetCounts(ctx, byID, idsJSON, userID); err != nil {
		return apperror.FromDB(err, "Set")
	}
	return nil
}

// fillVolumes appends the volumes of the workouts in idsJSON to byID.
func fillVolumes(ctx context.Context, byID map[int64]*Workout, idsJSON string) error {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT workout_id, muscle_code, volume FROM workout_volumes
		 WHERE workout_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY workout_id, muscle_code`,
		idsJSON)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var workoutID int64
		var v WorkoutVolume
		if err := rows.Scan(&workoutID, &v.MuscleCode, &v.Volume); err != nil {
			return err
		}
		byID[workoutID].Volumes = append(byID[workoutID].Volumes, v)
	}
	return rows.Err()
}

// fillActiveSetCounts sets userID's active set count on the workouts in
// idsJSON.
func fillActiveSetCounts(ctx context.Context, byID map[int64]*Workout, idsJSON string, userID int64) error {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT workout_id, COUNT(*) FROM workout_sets
		 WHERE workout_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) AND user_id = @p2 AND is_active = 1 AND deleted = 0
		 GROUP BY workout_id`,
		idsJSON, userID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var workoutID int64
		var count int
		if err := rows.Scan(&workoutID, &count); err != nil {
			return err
		}
		byID[workoutID].ActiveSetCount = count
	}
	return rows.Err()
}

// ---------------------------------------------------------------------------
// Notes and percentage drops
// ---------------------------------------------------------------------------

func (r *WorkoutsRepository) UpsertNote(ctx context.Context, userID, workoutID int64, note string) error {
	_, err := db.Main.ExecContext(ctx,
		`MERGE workout_notes WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, @p2, @p3)) AS s (workout_id, user_id, note)
		    ON t.workout_id = s.workout_id AND t.user_id = s.user_id
		 WHEN MATCHED THEN UPDATE SET note = s.note, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (workout_id, user_id, note) VALUES (s.workout_id, s.user_id, s.note);`,
		workoutID, userID, note)
	return apperror.FromDB(err, "Note")
}

// DeleteNote clears userID's note on the workout, if there is one. The row
// stays with a NULL note and a new updated_at, so sync can tell devices it was
// cleared; reads treat it like no note.
func (r *WorkoutsRepository) DeleteNote(ctx context.Context, userID, workoutID int64) error {
	_, err := db.Main.ExecContext(ctx,
		`UPDATE workout_notes SET note = NULL, updated_at = SYSUTCDATETIME()
		 WHERE workout_id = @p1 AND user_id = @p2 AND note IS NOT NULL`, workoutID, userID)
	return apperror.FromDB(err, "Note")
}

func (r *WorkoutsRepository) UpsertPercentageDrop(ctx context.Context, userID, workoutID int64, dropPercent float64) error {
	_, err := db.Main.ExecContext(ctx,
		`MERGE workout_percentage_drops WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, @p2, @p3)) AS s (user_id, workout_id, drop_percent)
		    ON t.workout_id = s.workout_id AND t.user_id = s.user_id
		 WHEN MATCHED THEN UPDATE SET drop_percent = s.drop_percent, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, workout_id, drop_percent) VALUES (s.user_id, s.workout_id, s.drop_percent);`,
		userID, workoutID, dropPercent)
	return apperror.FromDB(err, "Percentage drop")
}

// DeletePercentageDrop clears userID's percentage drop on the workout, if
// there is one, so the app default applies again. Like DeleteNote it keeps
// the row with a NULL value and a new updated_at for sync.
func (r *WorkoutsRepository) DeletePercentageDrop(ctx context.Context, userID, workoutID int64) error {
	_, err := db.Main.ExecContext(ctx,
		`UPDATE workout_percentage_drops SET drop_percent = NULL, updated_at = SYSUTCDATETIME()
		 WHERE workout_id = @p1 AND user_id = @p2 AND drop_percent IS NOT NULL`, workoutID, userID)
	return apperror.FromDB(err, "Percentage drop")
}

// ---------------------------------------------------------------------------
// Sets, logs and fatigue
// ---------------------------------------------------------------------------

const setColumns = `id, user_id, workout_id, value, is_active`

// CreateSet saves s and fills in its ID.
func (r *WorkoutsRepository) CreateSet(ctx context.Context, s *WorkoutSet) error {
	err := db.Main.QueryRowContext(ctx,
		`INSERT INTO workout_sets (user_id, workout_id, value, is_active) OUTPUT inserted.id VALUES (@p1, @p2, @p3, @p4)`,
		s.UserID, s.WorkoutID, s.Value, s.IsActive,
	).Scan(&s.ID)
	return apperror.FromDB(err, "Set")
}

// ListSets returns userID's sets of workoutID (all their sets when nil),
// by workout then lightest first (oldest first at the same weight), with
// their logs and PR.
func (r *WorkoutsRepository) ListSets(ctx context.Context, userID int64, workoutID *int64) ([]*WorkoutSet, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+setColumns+` FROM workout_sets
		 WHERE user_id = @p1 AND deleted = 0 AND (@p2 IS NULL OR workout_id = @p2)
		 ORDER BY workout_id, value, id`,
		userID, workoutID)
	if err != nil {
		return nil, apperror.FromDB(err, "Set")
	}
	return collectSets(ctx, rows)
}

// GetSet returns userID's set with its logs and PR. Another user's set is
// NotFound.
func (r *WorkoutsRepository) GetSet(ctx context.Context, userID, id int64) (*WorkoutSet, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+setColumns+` FROM workout_sets WHERE id = @p1 AND user_id = @p2 AND deleted = 0`, id, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Set")
	}
	sets, err := collectSets(ctx, rows)
	if err != nil {
		return nil, err
	}
	if len(sets) == 0 {
		return nil, apperror.NotFound("Set not found")
	}
	return sets[0], nil
}

// collectSets reads and closes set rows, then loads all their logs in one
// more query, setting each set's PR to its best log.
func collectSets(ctx context.Context, rows *sql.Rows) ([]*WorkoutSet, error) {
	defer rows.Close()
	sets := []*WorkoutSet{}
	for rows.Next() {
		s := &WorkoutSet{Logs: []WorkSetLog{}}
		if err := rows.Scan(&s.ID, &s.UserID, &s.WorkoutID, &s.Value, &s.IsActive); err != nil {
			return nil, apperror.FromDB(err, "Set")
		}
		sets = append(sets, s)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Set")
	}
	if len(sets) == 0 {
		return sets, nil
	}

	byID := make(map[int64]*WorkoutSet, len(sets))
	ids := make([]int64, len(sets))
	for i, s := range sets {
		byID[s.ID] = s
		ids[i] = s.ID
	}

	logRows, err := db.Main.QueryContext(ctx,
		`SELECT id, workout_set_id, log_date, value, created_at FROM work_set_logs
		 WHERE workout_set_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY log_date`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	defer logRows.Close()
	for logRows.Next() {
		var l WorkSetLog
		if err := logRows.Scan(&l.ID, &l.WorkoutSetID, &l.LogDate, &l.Value, &l.CreatedAt); err != nil {
			return nil, apperror.FromDB(err, "Log")
		}
		s := byID[l.WorkoutSetID]
		s.Logs = append(s.Logs, l)
		if l.Value > s.PR {
			s.PR = l.Value
		}
	}
	if err := logRows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	return sets, nil
}

func (r *WorkoutsRepository) UpdateSetActive(ctx context.Context, userID, id int64, isActive bool) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE workout_sets SET is_active = @p3, updated_at = SYSUTCDATETIME() WHERE id = @p1 AND user_id = @p2 AND deleted = 0`, id, userID, isActive)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Set not found")
	}
	return nil
}

// DeleteSet soft-deletes userID's set (deleted = 1; is_active is the user's
// enable/disable toggle), so sync can tell other devices to drop it. Its logs
// stay, hidden with it.
func (r *WorkoutsRepository) DeleteSet(ctx context.Context, userID, id int64) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE workout_sets SET deleted = 1, updated_at = SYSUTCDATETIME()
		 WHERE id = @p1 AND user_id = @p2 AND deleted = 0`,
		id, userID)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Set not found")
	}
	return nil
}

// UpsertLog saves l as its set's log for l.LogDate, replacing the value of an
// existing log on that date, and fills in its ID and CreatedAt. It bumps the
// set's updated_at, so sync sends the set with its logs again. The caller
// must have checked the set belongs to the user.
func (r *WorkoutsRepository) UpsertLog(ctx context.Context, l *WorkSetLog) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Log")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	_, err = tx.ExecContext(ctx,
		`UPDATE workout_sets SET updated_at = SYSUTCDATETIME() WHERE id = @p1`, l.WorkoutSetID)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	err = tx.QueryRowContext(ctx,
		`MERGE work_set_logs WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, CAST(@p2 AS DATE), @p3)) AS s (workout_set_id, log_date, value)
		    ON t.workout_set_id = s.workout_set_id AND t.log_date = s.log_date
		 WHEN MATCHED THEN UPDATE SET value = s.value, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (workout_set_id, log_date, value) VALUES (s.workout_set_id, s.log_date, s.value)
		 OUTPUT inserted.id, inserted.created_at;`,
		l.WorkoutSetID, l.LogDate, l.Value,
	).Scan(&l.ID, &l.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Log")
	}
	return apperror.FromDB(tx.Commit(), "Log")
}

// DeleteLog removes the log of userID's set on date and bumps the set's
// updated_at, so sync sends the set without it.
func (r *WorkoutsRepository) DeleteLog(ctx context.Context, userID, setID int64, date time.Time) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Log")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	res, err := tx.ExecContext(ctx,
		`DELETE l
		 FROM work_set_logs l
		 JOIN workout_sets s ON s.id = l.workout_set_id
		 WHERE s.id = @p1 AND s.user_id = @p2 AND s.deleted = 0 AND l.log_date = CAST(@p3 AS DATE)`,
		setID, userID, date)
	if err != nil {
		return apperror.FromDB(err, "Log")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Log not found")
	}
	// The DELETE above found the set as userID's, so no owner check here.
	_, err = tx.ExecContext(ctx,
		`UPDATE workout_sets SET updated_at = SYSUTCDATETIME() WHERE id = @p1`, setID)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	return apperror.FromDB(tx.Commit(), "Log")
}

// ListDailyFatigue returns, for each date between from and to (inclusive)
// with logs, the total per muscle of the logged workouts' current volumes,
// oldest first. Dates with no logs are left out.
func (r *WorkoutsRepository) ListDailyFatigue(ctx context.Context, userID int64, from, to time.Time) ([]*DailyFatigue, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT l.log_date, v.muscle_code, SUM(v.volume)
		 FROM work_set_logs l
		 JOIN workout_sets s    ON s.id = l.workout_set_id
		 JOIN workout_volumes v ON v.workout_id = s.workout_id
		 WHERE s.user_id = @p1 AND s.deleted = 0 AND l.log_date BETWEEN CAST(@p2 AS DATE) AND CAST(@p3 AS DATE)
		 GROUP BY l.log_date, v.muscle_code
		 ORDER BY l.log_date`,
		userID, from, to)
	if err != nil {
		return nil, apperror.FromDB(err, "Fatigue")
	}
	defer rows.Close()

	days := []*DailyFatigue{}
	for rows.Next() {
		var date time.Time
		var muscle Muscle
		var total float64
		if err := rows.Scan(&date, &muscle, &total); err != nil {
			return nil, apperror.FromDB(err, "Fatigue")
		}
		if len(days) == 0 || !days[len(days)-1].Date.Equal(date) {
			days = append(days, &DailyFatigue{Date: date, Muscles: map[Muscle]float64{}})
		}
		days[len(days)-1].Muscles[muscle] = total
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Fatigue")
	}
	return days, nil
}
