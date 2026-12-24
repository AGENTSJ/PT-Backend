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

// ListSets returns userID's sets changed after since, deleted ones included
// (all when since is nil), each with all its logs.
func (r *DatasyncRepository) ListSets(ctx context.Context, userID int64, since *time.Time) ([]*SetRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT s.id, `+fmt.Sprintf(clientIDText, "s.client_id")+`, s.workout_id, `+fmt.Sprintf(clientIDText, "w.client_id")+`,
		        s.value, s.is_active, s.deleted
		 FROM workout_sets s
		 JOIN workouts w ON w.id = s.workout_id
		 WHERE s.user_id = @p1 AND (@p2 IS NULL OR s.updated_at > @p2)
		 ORDER BY s.id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Set")
	}
	defer q.Close()

	sets := []*SetRecord{}
	byID := map[int64]*SetRecord{}
	ids := []int64{}
	for q.Next() {
		s := &SetRecord{Logs: []SetLogRecord{}}
		if err := q.Scan(&s.ID, &s.ClientID, &s.Workout.ID, &s.Workout.ClientID, &s.Value, &s.IsActive, &s.Deleted); err != nil {
			return nil, apperror.FromDB(err, "Set")
		}
		sets = append(sets, s)
		byID[s.ID] = s
		ids = append(ids, s.ID)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Set")
	}
	if len(sets) == 0 {
		return sets, nil
	}

	lq, err := db.Main.QueryContext(ctx,
		`SELECT workout_set_id, CONVERT(CHAR(10), log_date, 23), value FROM work_set_logs
		 WHERE workout_set_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
		 ORDER BY workout_set_id, log_date`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	defer lq.Close()
	for lq.Next() {
		var setID int64
		var l SetLogRecord
		if err := lq.Scan(&setID, &l.LogDate, &l.Value); err != nil {
			return nil, apperror.FromDB(err, "Log")
		}
		byID[setID].Logs = append(byID[setID].Logs, l)
	}
	if err := lq.Err(); err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	return sets, nil
}

// saveSets writes userID's uploaded sets (updated or inserted) and replaces
// each one's logs.
func saveSets(ctx context.Context, tx *sql.Tx, userID int64, sets []*SetRecord) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(sets) == 0 {
		return synced, nil
	}
	refs := make([]*EntityRef, len(sets))
	match := make([]matchRow, len(sets))
	for i, s := range sets {
		refs[i] = &s.Workout
		match[i] = matchRow{Idx: i, ClientID: s.ClientID, ID: s.ID}
	}
	if err := resolveRefs(ctx, tx, "workouts", "sets.workout", userID, true, refs); err != nil {
		return nil, err
	}
	existing, err := matchExisting(ctx, tx, "workout_sets", userID, false, false, match)
	if err != nil {
		return nil, err
	}

	type setRow struct {
		ID        int64
		ClientID  string
		WorkoutID int64
		Value     float64
		IsActive  bool
		Deleted   bool
	}
	var updates, inserts []setRow
	for i, s := range sets {
		row := setRow{ID: existing[i].ID, ClientID: *s.ClientID, WorkoutID: s.Workout.ID, Value: s.Value, IsActive: s.IsActive, Deleted: s.Deleted}
		if row.ID != 0 {
			updates = append(updates, row)
		} else {
			inserts = append(inserts, row)
		}
	}
	idByClientID := map[string]int64{}

	if len(updates) > 0 {
		updatesJSON, err := toJSON(updates)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE s SET workout_id = j.workout_id, value = j.value, is_active = j.is_active, deleted = j.deleted,
			              client_id = COALESCE(s.client_id, j.client_id), updated_at = SYSUTCDATETIME()
			 FROM workout_sets s
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', client_id UNIQUEIDENTIFIER '$.ClientID', workout_id BIGINT '$.WorkoutID',
			                          value FLOAT '$.Value', is_active BIT '$.IsActive', deleted BIT '$.Deleted') j ON s.id = j.id
			 WHERE s.user_id = @p2`,
			updatesJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Set")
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
			`INSERT INTO workout_sets (user_id, client_id, workout_id, value, is_active, deleted)
			 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
			 SELECT @p2, client_id, workout_id, value, is_active, deleted
			 FROM OPENJSON(@p1) WITH (client_id UNIQUEIDENTIFIER '$.ClientID', workout_id BIGINT '$.WorkoutID',
			                          value FLOAT '$.Value', is_active BIT '$.IsActive', deleted BIT '$.Deleted')`,
			insertsJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Set")
		}
		newIDs, err := insertedIDs(q)
		if err != nil {
			return nil, apperror.FromDB(err, "Set")
		}
		for clientID, id := range newIDs {
			idByClientID[clientID] = id
		}
	}

	// Replace the logs of every saved set.
	type logRow struct {
		SetID   int64
		LogDate string
		Value   int
	}
	ids := make([]int64, 0, len(sets))
	logs := []logRow{}
	for _, s := range sets {
		id := idByClientID[*s.ClientID]
		ids = append(ids, id)
		synced = append(synced, SyncedID{ClientID: *s.ClientID, ID: id})
		for _, l := range s.Logs {
			logs = append(logs, logRow{SetID: id, LogDate: l.LogDate, Value: l.Value})
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM work_set_logs WHERE workout_set_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))`,
		db.IDsJSON(ids)); err != nil {
		return nil, apperror.FromDB(err, "Log")
	}
	if len(logs) > 0 {
		logsJSON, err := toJSON(logs)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO work_set_logs (workout_set_id, log_date, value)
			 SELECT set_id, log_date, value
			 FROM OPENJSON(@p1) WITH (set_id BIGINT '$.SetID', log_date DATE '$.LogDate', value INT '$.Value')`,
			logsJSON)
		if err != nil {
			return nil, apperror.FromDB(err, "Log")
		}
	}
	return synced, nil
}
