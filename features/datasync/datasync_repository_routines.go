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

// ListRoutines returns userID's routines changed after since, deleted ones
// included (all when since is nil), each with its workouts in order.
func (r *DatasyncRepository) ListRoutines(ctx context.Context, userID int64, since *time.Time) ([]*RoutineRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT id, `+fmt.Sprintf(clientIDText, "client_id")+`, name, description, position, active, created_at
		 FROM routines
		 WHERE user_id = @p1 AND (@p2 IS NULL OR updated_at > @p2)
		 ORDER BY position, id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	defer q.Close()

	routines := []*RoutineRecord{}
	byID := map[int64]*RoutineRecord{}
	ids := []int64{}
	for q.Next() {
		rt := &RoutineRecord{Workouts: []EntityRef{}}
		if err := q.Scan(&rt.ID, &rt.ClientID, &rt.Name, &rt.Description, &rt.Position, &rt.Active, &rt.CreatedAt); err != nil {
			return nil, apperror.FromDB(err, "Routine")
		}
		routines = append(routines, rt)
		byID[rt.ID] = rt
		ids = append(ids, rt.ID)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	if len(routines) == 0 {
		return routines, nil
	}

	lq, err := db.Main.QueryContext(ctx,
		`SELECT wr.routine_id, wr.workout_id, `+fmt.Sprintf(clientIDText, "w.client_id")+`
		 FROM workouts_in_routine wr
		 JOIN workouts w ON w.id = wr.workout_id
		 WHERE wr.routine_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
		 ORDER BY wr.routine_id, wr.position`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	defer lq.Close()
	for lq.Next() {
		var routineID int64
		var ref EntityRef
		if err := lq.Scan(&routineID, &ref.ID, &ref.ClientID); err != nil {
			return nil, apperror.FromDB(err, "Routine")
		}
		byID[routineID].Workouts = append(byID[routineID].Workouts, ref)
	}
	if err := lq.Err(); err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	return routines, nil
}

// saveRoutines writes userID's uploaded routines (matched like foods, by
// client_id, ID or active name) and replaces each one's workouts.
func saveRoutines(ctx context.Context, tx *sql.Tx, userID int64, routines []*RoutineRecord) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(routines) == 0 {
		return synced, nil
	}
	refs := []*EntityRef{}
	match := make([]matchRow, len(routines))
	for i, rt := range routines {
		for j := range rt.Workouts {
			refs = append(refs, &rt.Workouts[j])
		}
		match[i] = matchRow{Idx: i, ClientID: rt.ClientID, ID: rt.ID, Name: rt.Name, Active: rt.Active}
	}
	if err := resolveRefs(ctx, tx, "workouts", "routines.workouts", userID, true, refs); err != nil {
		return nil, err
	}
	existing, err := matchExisting(ctx, tx, "routines", userID, true, false, match)
	if err != nil {
		return nil, err
	}

	type routineRow struct {
		ID          int64
		ClientID    string
		Name        string
		Description string
		Position    int
		Active      bool
	}
	var updates, inserts []routineRow
	for i, rt := range routines {
		row := routineRow{ID: existing[i].ID, ClientID: *rt.ClientID, Name: rt.Name, Description: rt.Description, Position: rt.Position, Active: rt.Active}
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
			`UPDATE r SET name = j.name, description = j.description, position = j.position, active = j.active,
			              client_id = COALESCE(r.client_id, j.client_id), updated_at = SYSUTCDATETIME()
			 FROM routines r
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
			                          description NVARCHAR(MAX) '$.Description', position INT '$.Position',
			                          active BIT '$.Active') j ON r.id = j.id
			 WHERE r.user_id = @p2`,
			updatesJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Routine with this name")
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
			`INSERT INTO routines (user_id, client_id, name, description, position, active)
			 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
			 SELECT @p2, client_id, name, description, position, active
			 FROM OPENJSON(@p1) WITH (client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
			                          description NVARCHAR(MAX) '$.Description', position INT '$.Position',
			                          active BIT '$.Active')`,
			insertsJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Routine with this name")
		}
		newIDs, err := insertedIDs(q)
		if err != nil {
			return nil, apperror.FromDB(err, "Routine with this name")
		}
		for clientID, id := range newIDs {
			idByClientID[clientID] = id
		}
	}

	// Replace the workouts of every saved routine. A workout listed twice
	// keeps its first place: a routine holds each workout once.
	type linkRow struct {
		RoutineID int64
		WorkoutID int64
		Position  int
	}
	ids := make([]int64, 0, len(routines))
	links := []linkRow{}
	for _, rt := range routines {
		id := idByClientID[*rt.ClientID]
		ids = append(ids, id)
		synced = append(synced, SyncedID{ClientID: *rt.ClientID, ID: id})
		seen := map[int64]bool{}
		for _, w := range rt.Workouts {
			if seen[w.ID] {
				continue
			}
			seen[w.ID] = true
			links = append(links, linkRow{RoutineID: id, WorkoutID: w.ID, Position: len(seen) - 1})
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM workouts_in_routine WHERE routine_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))`,
		db.IDsJSON(ids)); err != nil {
		return nil, apperror.FromDB(err, "Routine")
	}
	if len(links) > 0 {
		linksJSON, err := toJSON(links)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO workouts_in_routine (routine_id, workout_id, position)
			 SELECT routine_id, workout_id, position
			 FROM OPENJSON(@p1) WITH (routine_id BIGINT '$.RoutineID', workout_id BIGINT '$.WorkoutID', position INT '$.Position')`,
			linksJSON)
		if err != nil {
			return nil, apperror.FromDB(err, "Routine")
		}
	}
	return synced, nil
}
