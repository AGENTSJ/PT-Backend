package workouts

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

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

// likeEscaper escapes LIKE wildcards so a search term matches literally.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

const workoutColumns = `id, user_id, name, description, image_url, active`

func scanWorkout(row pgx.Row) (*Workout, error) {
	w := &Workout{}
	err := row.Scan(&w.ID, &w.UserID, &w.Name, &w.Description, &w.ImageURL, &w.Active)
	return w, err
}

// CreateWorkout saves w and its volumes atomically and fills in its ID.
func (r *WorkoutsRepository) CreateWorkout(ctx context.Context, w *Workout) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO workouts (user_id, name, description, image_url) VALUES ($1, $2, $3, $4) RETURNING id, active`,
		w.UserID, w.Name, w.Description, w.ImageURL,
	).Scan(&w.ID, &w.Active)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	if err := insertVolumes(ctx, tx, w); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(ctx), "Workout")
}

// UpdateWorkout replaces the definition and volumes of the user's active
// custom workout w. Default workouts and other users' workouts are NotFound.
func (r *WorkoutsRepository) UpdateWorkout(ctx context.Context, w *Workout) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	tag, err := tx.Exec(ctx,
		`UPDATE workouts SET name = $3, description = $4, image_url = $5
		 WHERE id = $1 AND user_id = $2 AND active`,
		w.ID, w.UserID, w.Name, w.Description, w.ImageURL,
	)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Workout not found")
	}
	if _, err := tx.Exec(ctx, `DELETE FROM workout_volumes WHERE workout_id = $1`, w.ID); err != nil {
		return apperror.FromDB(err, "Workout volume")
	}
	if err := insertVolumes(ctx, tx, w); err != nil {
		return err
	}
	return apperror.FromDB(tx.Commit(ctx), "Workout")
}

func insertVolumes(ctx context.Context, tx pgx.Tx, w *Workout) error {
	if len(w.Volumes) == 0 {
		return nil
	}
	muscles := make([]string, len(w.Volumes))
	volumes := make([]float64, len(w.Volumes))
	for i, v := range w.Volumes {
		muscles[i] = string(v.MuscleCode)
		volumes[i] = v.Volume
	}
	_, err := tx.Exec(ctx,
		`INSERT INTO workout_volumes (workout_id, muscle_code, volume)
		 SELECT $1::bigint, m, v FROM unnest($2::text[], $3::float8[]) AS t(m, v)`,
		w.ID, muscles, volumes,
	)
	return apperror.FromDB(err, "Workout volume")
}

// ListWorkouts returns the active default workouts and userID's active custom
// workouts, sorted by name. With a search term it returns at most 50 matching
// workouts, best first: names starting with the term, then names with a word
// starting with it, then names containing it.
func (r *WorkoutsRepository) ListWorkouts(ctx context.Context, userID int64, search string) ([]*Workout, error) {
	var rows pgx.Rows
	var err error
	if search == "" {
		rows, err = db.Main.Query(ctx,
			`SELECT `+workoutColumns+` FROM workouts
			 WHERE (user_id = $1 OR user_id IS NULL) AND active
			 ORDER BY name`,
			userID)
	} else {
		rows, err = db.Main.Query(ctx,
			`SELECT `+workoutColumns+` FROM workouts
			 WHERE (user_id = $1 OR user_id IS NULL) AND active AND lower(name) LIKE '%' || $2 || '%'
			 ORDER BY CASE
			              WHEN lower(name) LIKE $2 || '%' THEN 0
			              WHEN ' ' || lower(name) LIKE '% ' || $2 || '%' THEN 1
			              ELSE 2
			          END,
			          name
			 LIMIT 50`,
			userID, likeEscaper.Replace(strings.ToLower(search)))
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	workouts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Workout, error) {
		return scanWorkout(row)
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	if err := r.fillWorkouts(ctx, userID, workouts); err != nil {
		return nil, err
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
	rows, err := db.Main.Query(ctx,
		`SELECT `+workoutColumns+` FROM workouts
		 WHERE id = ANY($1) AND (user_id = $2 OR user_id IS NULL)`,
		ids, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	workouts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Workout, error) {
		return scanWorkout(row)
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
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
	err = db.Main.QueryRow(ctx,
		`SELECT (SELECT note FROM workout_notes WHERE workout_id = $1 AND user_id = $2),
		        (SELECT drop_percent FROM workout_percentage_drops WHERE workout_id = $1 AND user_id = $2)`,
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
	tag, err := db.Main.Exec(ctx,
		`UPDATE workouts SET active = FALSE WHERE id = $1 AND user_id = $2 AND active`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Workout")
	}
	if tag.RowsAffected() == 0 {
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

	var workoutID int64

	rows, err := db.Main.Query(ctx,
		`SELECT workout_id, muscle_code, volume FROM workout_volumes
		 WHERE workout_id = ANY($1) ORDER BY workout_id, muscle_code`,
		ids)
	if err != nil {
		return apperror.FromDB(err, "Workout volume")
	}
	var v WorkoutVolume
	_, err = pgx.ForEachRow(rows, []any{&workoutID, &v.MuscleCode, &v.Volume}, func() error {
		byID[workoutID].Volumes = append(byID[workoutID].Volumes, v)
		return nil
	})
	if err != nil {
		return apperror.FromDB(err, "Workout volume")
	}

	rows, err = db.Main.Query(ctx,
		`SELECT workout_id, count(*) FROM workout_sets
		 WHERE workout_id = ANY($1) AND user_id = $2 AND is_active
		 GROUP BY workout_id`,
		ids, userID)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	var count int
	_, err = pgx.ForEachRow(rows, []any{&workoutID, &count}, func() error {
		byID[workoutID].ActiveSetCount = count
		return nil
	})
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	return nil
}

// ---------------------------------------------------------------------------
// Notes and percentage drops
// ---------------------------------------------------------------------------

func (r *WorkoutsRepository) UpsertNote(ctx context.Context, userID, workoutID int64, note string) error {
	_, err := db.Main.Exec(ctx,
		`INSERT INTO workout_notes (workout_id, user_id, note) VALUES ($1, $2, $3)
		 ON CONFLICT (workout_id, user_id) DO UPDATE SET note = EXCLUDED.note`,
		workoutID, userID, note)
	return apperror.FromDB(err, "Note")
}

// DeleteNote removes userID's note on the workout, if there is one.
func (r *WorkoutsRepository) DeleteNote(ctx context.Context, userID, workoutID int64) error {
	_, err := db.Main.Exec(ctx,
		`DELETE FROM workout_notes WHERE workout_id = $1 AND user_id = $2`, workoutID, userID)
	return apperror.FromDB(err, "Note")
}

func (r *WorkoutsRepository) UpsertPercentageDrop(ctx context.Context, userID, workoutID int64, dropPercent float64) error {
	_, err := db.Main.Exec(ctx,
		`INSERT INTO workout_percentage_drops (user_id, workout_id, drop_percent) VALUES ($1, $2, $3)
		 ON CONFLICT (workout_id, user_id) DO UPDATE SET drop_percent = EXCLUDED.drop_percent`,
		userID, workoutID, dropPercent)
	return apperror.FromDB(err, "Percentage drop")
}

// DeletePercentageDrop removes userID's percentage drop on the workout, if
// there is one, so the app default applies again.
func (r *WorkoutsRepository) DeletePercentageDrop(ctx context.Context, userID, workoutID int64) error {
	_, err := db.Main.Exec(ctx,
		`DELETE FROM workout_percentage_drops WHERE workout_id = $1 AND user_id = $2`, workoutID, userID)
	return apperror.FromDB(err, "Percentage drop")
}

// ---------------------------------------------------------------------------
// Sets, logs and fatigue
// ---------------------------------------------------------------------------

const setColumns = `id, user_id, workout_id, value, is_active`

// CreateSet saves s and fills in its ID. A set with the same weight on the
// same workout is a Conflict.
func (r *WorkoutsRepository) CreateSet(ctx context.Context, s *WorkoutSet) error {
	err := db.Main.QueryRow(ctx,
		`INSERT INTO workout_sets (user_id, workout_id, value, is_active) VALUES ($1, $2, $3, $4) RETURNING id`,
		s.UserID, s.WorkoutID, s.Value, s.IsActive,
	).Scan(&s.ID)
	return apperror.FromDB(err, "Set with this weight")
}

// ListSets returns userID's sets of workoutID (all their sets when nil),
// by workout then lightest first, with their
// logs and PR.
func (r *WorkoutsRepository) ListSets(ctx context.Context, userID int64, workoutID *int64) ([]*WorkoutSet, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+setColumns+` FROM workout_sets
		 WHERE user_id = $1 AND ($2::bigint IS NULL OR workout_id = $2)
		 ORDER BY workout_id, value`,
		userID, workoutID)
	if err != nil {
		return nil, apperror.FromDB(err, "Set")
	}
	return collectSets(ctx, rows)
}

// GetSet returns userID's set with its logs and PR. Another user's set is
// NotFound.
func (r *WorkoutsRepository) GetSet(ctx context.Context, userID, id int64) (*WorkoutSet, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+setColumns+` FROM workout_sets WHERE id = $1 AND user_id = $2`, id, userID)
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

// collectSets reads set rows and loads all their logs in one more query,
// setting each set's PR to its best log.
func collectSets(ctx context.Context, rows pgx.Rows) ([]*WorkoutSet, error) {
	sets, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*WorkoutSet, error) {
		s := &WorkoutSet{Logs: []WorkSetLog{}}
		err := row.Scan(&s.ID, &s.UserID, &s.WorkoutID, &s.Value, &s.IsActive)
		return s, err
	})
	if err != nil {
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

	logRows, err := db.Main.Query(ctx,
		`SELECT id, workout_set_id, log_date, value, created_at FROM work_set_logs
		 WHERE workout_set_id = ANY($1) ORDER BY log_date`,
		ids)
	if err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	var l WorkSetLog
	_, err = pgx.ForEachRow(logRows, []any{&l.ID, &l.WorkoutSetID, &l.LogDate, &l.Value, &l.CreatedAt}, func() error {
		s := byID[l.WorkoutSetID]
		s.Logs = append(s.Logs, l)
		if l.Value > s.PR {
			s.PR = l.Value
		}
		return nil
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	return sets, nil
}

func (r *WorkoutsRepository) UpdateSetActive(ctx context.Context, userID, id int64, isActive bool) error {
	tag, err := db.Main.Exec(ctx,
		`UPDATE workout_sets SET is_active = $3 WHERE id = $1 AND user_id = $2`, id, userID, isActive)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Set not found")
	}
	return nil
}

// DeleteSet removes userID's set and its logs.
func (r *WorkoutsRepository) DeleteSet(ctx context.Context, userID, id int64) error {
	tag, err := db.Main.Exec(ctx, `DELETE FROM workout_sets WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Set")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Set not found")
	}
	return nil
}

// UpsertLog saves l as its set's log for l.LogDate, replacing the value of an
// existing log on that date, and fills in its ID and CreatedAt. The caller
// must have checked the set belongs to the user.
func (r *WorkoutsRepository) UpsertLog(ctx context.Context, l *WorkSetLog) error {
	err := db.Main.QueryRow(ctx,
		`INSERT INTO work_set_logs (workout_set_id, log_date, value) VALUES ($1, $2, $3)
		 ON CONFLICT (workout_set_id, log_date) DO UPDATE SET value = EXCLUDED.value
		 RETURNING id, created_at`,
		l.WorkoutSetID, l.LogDate, l.Value,
	).Scan(&l.ID, &l.CreatedAt)
	return apperror.FromDB(err, "Log")
}

// DeleteLog removes the log of userID's set on date.
func (r *WorkoutsRepository) DeleteLog(ctx context.Context, userID, setID int64, date time.Time) error {
	tag, err := db.Main.Exec(ctx,
		`DELETE FROM work_set_logs l USING workout_sets s
		 WHERE l.workout_set_id = s.id AND s.id = $1 AND s.user_id = $2 AND l.log_date = $3`,
		setID, userID, date)
	if err != nil {
		return apperror.FromDB(err, "Log")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Log not found")
	}
	return nil
}

// ListDailyFatigue returns, for each date between from and to (inclusive)
// with logs, the total per muscle of the logged workouts' current volumes,
// oldest first. Dates with no logs are left out.
func (r *WorkoutsRepository) ListDailyFatigue(ctx context.Context, userID int64, from, to time.Time) ([]*DailyFatigue, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT l.log_date, v.muscle_code, SUM(v.volume)
		 FROM work_set_logs l
		 JOIN workout_sets s    ON s.id = l.workout_set_id
		 JOIN workout_volumes v ON v.workout_id = s.workout_id
		 WHERE s.user_id = $1 AND l.log_date BETWEEN $2 AND $3
		 GROUP BY l.log_date, v.muscle_code
		 ORDER BY l.log_date`,
		userID, from, to)
	if err != nil {
		return nil, apperror.FromDB(err, "Fatigue")
	}
	days := []*DailyFatigue{}
	var (
		date   time.Time
		muscle Muscle
		total  float64
	)
	_, err = pgx.ForEachRow(rows, []any{&date, &muscle, &total}, func() error {
		if len(days) == 0 || !days[len(days)-1].Date.Equal(date) {
			days = append(days, &DailyFatigue{Date: date, Muscles: map[Muscle]float64{}})
		}
		days[len(days)-1].Muscles[muscle] = total
		return nil
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Fatigue")
	}
	return days, nil
}
