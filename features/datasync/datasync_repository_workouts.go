package datasync

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/datasync/models"
)

// ListWorkouts returns the default workouts and userID's own changed after
// since, active or not (all of them when since is nil), with their volumes.
func (r *DatasyncRepository) ListWorkouts(ctx context.Context, userID int64, since *time.Time) ([]*WorkoutRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT id, `+fmt.Sprintf(clientIDText, "client_id")+`, CASE WHEN user_id IS NULL THEN 1 ELSE 0 END,
		        name, description, image_url, active
		 FROM workouts
		 WHERE (user_id = @p1 OR user_id IS NULL) AND (@p2 IS NULL OR updated_at > @p2)
		 ORDER BY id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	defer q.Close()

	workouts := []*WorkoutRecord{}
	byID := map[int64]*WorkoutRecord{}
	ids := []int64{}
	for q.Next() {
		w := &WorkoutRecord{Volumes: []VolumeRecord{}}
		if err := q.Scan(&w.ID, &w.ClientID, &w.IsDefault, &w.Name, &w.Description, &w.ImageURL, &w.Active); err != nil {
			return nil, apperror.FromDB(err, "Workout")
		}
		workouts = append(workouts, w)
		byID[w.ID] = w
		ids = append(ids, w.ID)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Workout")
	}
	if len(workouts) == 0 {
		return workouts, nil
	}

	vq, err := db.Main.QueryContext(ctx,
		`SELECT workout_id, muscle_code, volume FROM workout_volumes
		 WHERE workout_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
		 ORDER BY workout_id, muscle_code`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Workout volume")
	}
	defer vq.Close()
	for vq.Next() {
		var workoutID int64
		var v VolumeRecord
		if err := vq.Scan(&workoutID, &v.MuscleCode, &v.Volume); err != nil {
			return nil, apperror.FromDB(err, "Workout volume")
		}
		byID[workoutID].Volumes = append(byID[workoutID].Volumes, v)
	}
	if err := vq.Err(); err != nil {
		return nil, apperror.FromDB(err, "Workout volume")
	}
	return workouts, nil
}

// ListWorkoutNotes returns userID's notes changed after since (all when nil),
// cleared ones with a nil Note.
func (r *DatasyncRepository) ListWorkoutNotes(ctx context.Context, userID int64, since *time.Time) ([]*WorkoutNoteRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT n.workout_id, `+fmt.Sprintf(clientIDText, "w.client_id")+`, n.note
		 FROM workout_notes n
		 JOIN workouts w ON w.id = n.workout_id
		 WHERE n.user_id = @p1 AND (@p2 IS NULL OR n.updated_at > @p2)`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Note")
	}
	defer q.Close()
	notes := []*WorkoutNoteRecord{}
	for q.Next() {
		n := &WorkoutNoteRecord{}
		if err := q.Scan(&n.Workout.ID, &n.Workout.ClientID, &n.Note); err != nil {
			return nil, apperror.FromDB(err, "Note")
		}
		notes = append(notes, n)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Note")
	}
	return notes, nil
}

// ListPercentageDrops returns userID's percentage drops changed after since
// (all when nil), cleared ones with a nil PercentageDrop.
func (r *DatasyncRepository) ListPercentageDrops(ctx context.Context, userID int64, since *time.Time) ([]*PercentageDropRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT p.workout_id, `+fmt.Sprintf(clientIDText, "w.client_id")+`, p.drop_percent
		 FROM workout_percentage_drops p
		 JOIN workouts w ON w.id = p.workout_id
		 WHERE p.user_id = @p1 AND (@p2 IS NULL OR p.updated_at > @p2)`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Percentage drop")
	}
	defer q.Close()
	drops := []*PercentageDropRecord{}
	for q.Next() {
		d := &PercentageDropRecord{}
		if err := q.Scan(&d.Workout.ID, &d.Workout.ClientID, &d.PercentageDrop); err != nil {
			return nil, apperror.FromDB(err, "Percentage drop")
		}
		drops = append(drops, d)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Percentage drop")
	}
	return drops, nil
}

// saveWorkouts writes userID's uploaded workouts: existing ones are updated,
// new ones inserted, and each one's volumes replaced. Records of default
// workouts are skipped.
func saveWorkouts(ctx context.Context, tx *sql.Tx, userID int64, workouts []*WorkoutRecord) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(workouts) == 0 {
		return synced, nil
	}
	match := make([]matchRow, len(workouts))
	for i, w := range workouts {
		match[i] = matchRow{Idx: i, ClientID: w.ClientID, ID: w.ID, Name: w.Name, Active: w.Active}
	}
	existing, err := matchExisting(ctx, tx, "workouts", userID, true, true, match)
	if err != nil {
		return nil, err
	}

	type workoutRow struct {
		ID          int64
		ClientID    string
		Name        string
		Description string
		ImageURL    *string
		Active      bool
	}
	var updates, inserts []workoutRow
	var saved []*WorkoutRecord // not default, in updates-then-inserts order
	for i, w := range workouts {
		row := workoutRow{ID: existing[i].ID, ClientID: *w.ClientID, Name: w.Name, Description: w.Description, ImageURL: w.ImageURL, Active: w.Active}
		switch {
		case existing[i].IsDefault:
			continue // default workouts are read-only
		case row.ID != 0:
			updates = append(updates, row)
		default:
			inserts = append(inserts, row)
		}
		saved = append(saved, w)
	}
	idByClientID := map[string]int64{}

	if len(updates) > 0 {
		updatesJSON, err := toJSON(updates)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE w SET name = j.name, description = j.description, image_url = j.image_url, active = j.active,
			              client_id = COALESCE(w.client_id, j.client_id), updated_at = SYSUTCDATETIME()
			 FROM workouts w
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
			                          description NVARCHAR(MAX) '$.Description', image_url NVARCHAR(MAX) '$.ImageURL',
			                          active BIT '$.Active') j ON w.id = j.id
			 WHERE w.user_id = @p2`,
			updatesJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Workout")
		}
		for _, row := range updates {
			idByClientID[row.ClientID] = row.ID
		}
	}
	if len(inserts) > 0 {
		insertsJSON, err := toJSON(inserts)
		if err != nil {
			return nil, err
		}
		q, err := tx.QueryContext(ctx,
			`INSERT INTO workouts (user_id, client_id, name, description, image_url, active)
			 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
			 SELECT @p2, client_id, name, description, image_url, active
			 FROM OPENJSON(@p1) WITH (client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
			                          description NVARCHAR(MAX) '$.Description', image_url NVARCHAR(MAX) '$.ImageURL',
			                          active BIT '$.Active')`,
			insertsJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Workout")
		}
		newIDs, err := insertedIDs(q)
		if err != nil {
			return nil, apperror.FromDB(err, "Workout")
		}
		for clientID, id := range newIDs {
			idByClientID[clientID] = id
		}
	}

	// Replace the volumes of every saved workout.
	type volumeRow struct {
		WorkoutID int64
		Muscle    string
		Volume    float64
	}
	ids := make([]int64, 0, len(saved))
	volumes := []volumeRow{}
	for _, w := range saved {
		id := idByClientID[*w.ClientID]
		ids = append(ids, id)
		synced = append(synced, SyncedID{ClientID: *w.ClientID, ID: id})
		for _, v := range w.Volumes {
			volumes = append(volumes, volumeRow{WorkoutID: id, Muscle: v.MuscleCode, Volume: v.Volume})
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM workout_volumes WHERE workout_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))`,
		db.IDsJSON(ids)); err != nil {
		return nil, apperror.FromDB(err, "Workout volume")
	}
	if len(volumes) > 0 {
		volumesJSON, err := toJSON(volumes)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO workout_volumes (workout_id, muscle_code, volume)
			 SELECT workout_id, muscle, volume
			 FROM OPENJSON(@p1) WITH (workout_id BIGINT '$.WorkoutID', muscle NVARCHAR(MAX) '$.Muscle', volume FLOAT '$.Volume')`,
			volumesJSON)
		if err != nil {
			return nil, apperror.FromDB(err, "Workout volume")
		}
	}
	return synced, nil
}

// saveWorkoutNotes writes userID's uploaded notes; a nil note clears it.
func saveWorkoutNotes(ctx context.Context, tx *sql.Tx, userID int64, notes []*WorkoutNoteRecord) error {
	if len(notes) == 0 {
		return nil
	}
	refs := make([]*EntityRef, len(notes))
	for i, n := range notes {
		refs[i] = &n.Workout
	}
	if err := resolveRefs(ctx, tx, "workouts", "workoutNotes.workout", userID, true, refs); err != nil {
		return err
	}
	type noteRow struct {
		WorkoutID int64
		Note      *string
	}
	rows := make([]noteRow, len(notes))
	for i, n := range notes {
		rows[i] = noteRow{WorkoutID: n.Workout.ID, Note: n.Note}
	}
	rowsJSON, err := toJSON(rows)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`MERGE workout_notes WITH (HOLDLOCK) AS t
		 USING (SELECT workout_id, note FROM OPENJSON(@p1) WITH (workout_id BIGINT '$.WorkoutID', note NVARCHAR(MAX) '$.Note')) AS s
		    ON t.workout_id = s.workout_id AND t.user_id = @p2
		 WHEN MATCHED THEN UPDATE SET note = s.note, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED AND s.note IS NOT NULL THEN INSERT (workout_id, user_id, note) VALUES (s.workout_id, @p2, s.note);`,
		rowsJSON, userID)
	return apperror.FromDB(err, "Note")
}

// savePercentageDrops writes userID's uploaded percentage drops; a nil drop
// clears it.
func savePercentageDrops(ctx context.Context, tx *sql.Tx, userID int64, drops []*PercentageDropRecord) error {
	if len(drops) == 0 {
		return nil
	}
	refs := make([]*EntityRef, len(drops))
	for i, d := range drops {
		refs[i] = &d.Workout
	}
	if err := resolveRefs(ctx, tx, "workouts", "percentageDrops.workout", userID, true, refs); err != nil {
		return err
	}
	type dropRow struct {
		WorkoutID int64
		Drop      *float64
	}
	rows := make([]dropRow, len(drops))
	for i, d := range drops {
		rows[i] = dropRow{WorkoutID: d.Workout.ID, Drop: d.PercentageDrop}
	}
	rowsJSON, err := toJSON(rows)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`MERGE workout_percentage_drops WITH (HOLDLOCK) AS t
		 USING (SELECT workout_id, drop_percent FROM OPENJSON(@p1) WITH (workout_id BIGINT '$.WorkoutID', drop_percent FLOAT '$.Drop')) AS s
		    ON t.workout_id = s.workout_id AND t.user_id = @p2
		 WHEN MATCHED THEN UPDATE SET drop_percent = s.drop_percent, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED AND s.drop_percent IS NOT NULL THEN
		     INSERT (user_id, workout_id, drop_percent) VALUES (@p2, s.workout_id, s.drop_percent);`,
		rowsJSON, userID)
	return apperror.FromDB(err, "Percentage drop")
}
