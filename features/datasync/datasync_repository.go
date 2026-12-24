package datasync

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/datasync/models"
)

// DatasyncRepository holds all SQL for the bulk sync. It reads and writes
// every synced feature's tables with its own queries, so one upload is one
// transaction without sharing transactions across features. Every query is
// scoped to one user. The SQL of each aggregate is in its own
// datasync_repository_<aggregate>.go file.
//
// Uploads are written set-based: each table gets a fixed number of queries
// that read their rows from a JSON array with OPENJSON, however many records
// there are.
type DatasyncRepository struct{}

// datasyncRepository is the one DatasyncRepository the app uses.
var datasyncRepository = &DatasyncRepository{}

// clientIDText is how every query returns a client_id: lower case, matching
// the UUIDs clients make (SQL Server prints GUIDs in upper case).
const clientIDText = `LOWER(CONVERT(NVARCHAR(36), %s))`

// ServerTime returns the database's current time. updated_at is set by the
// database clock, so sync compares against this, never the app server's.
func (r *DatasyncRepository) ServerTime(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := db.Main.QueryRowContext(ctx, `SELECT TODATETIMEOFFSET(SYSUTCDATETIME(), 0)`).Scan(&now)
	if err != nil {
		return time.Time{}, apperror.FromDB(err, "Sync")
	}
	return now, nil
}

// SaveRecords writes everything in recs for userID in one transaction, in
// dependency order (a record is saved before the records that refer to it),
// and returns the server IDs of the records sent. Client IDs must already be
// lower case.
func (r *DatasyncRepository) SaveRecords(ctx context.Context, userID int64, recs *SyncRecords) (*SyncUpIDs, error) {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return nil, apperror.FromDB(err, "Sync")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	ids := &SyncUpIDs{}
	if ids.Foods, err = saveFoods(ctx, tx, userID, recs.Foods); err != nil {
		return nil, err
	}
	if ids.Workouts, err = saveWorkouts(ctx, tx, userID, recs.Workouts); err != nil {
		return nil, err
	}
	if err := saveWorkoutNotes(ctx, tx, userID, recs.WorkoutNotes); err != nil {
		return nil, err
	}
	if err := savePercentageDrops(ctx, tx, userID, recs.PercentageDrops); err != nil {
		return nil, err
	}
	if ids.Sets, err = saveSets(ctx, tx, userID, recs.Sets); err != nil {
		return nil, err
	}
	if ids.Routines, err = saveRoutines(ctx, tx, userID, recs.Routines); err != nil {
		return nil, err
	}
	if err := saveDays(ctx, tx, userID, recs.Days); err != nil {
		return nil, err
	}
	if err := saveSessions(ctx, tx, userID, recs.Sessions); err != nil {
		return nil, err
	}
	if err := saveUser(ctx, tx, userID, recs.User); err != nil {
		return nil, err
	}
	if ids.Goals, err = saveGoals(ctx, tx, userID, recs.Goals); err != nil {
		return nil, err
	}
	if ids.Profiles, err = saveProfiles(ctx, tx, userID, recs.Profiles); err != nil {
		return nil, err
	}
	if err := saveActivePointer(ctx, tx, "user_goals", "active_user_goals", "active_goal_id", "activeGoal", userID, recs.ActiveGoal); err != nil {
		return nil, err
	}
	if err := saveActivePointer(ctx, tx, "user_physical_profiles", "active_user_physical_profiles", "active_profile_id", "activeProfile", userID, recs.ActiveProfile); err != nil {
		return nil, err
	}
	if ids.Journeys, err = saveJourneys(ctx, tx, userID, recs.Journeys); err != nil {
		return nil, err
	}
	if ids.Advices, err = saveAdvices(ctx, tx, userID, recs.Advices); err != nil {
		return nil, err
	}
	if err := saveActivities(ctx, tx, userID, recs.Activities); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, apperror.FromDB(err, "Sync")
	}
	return ids, nil
}

// toJSON encodes rows for OPENJSON.
func toJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", apperror.Internal(err)
	}
	return string(b), nil
}

// matchRow is one uploaded root record to find among the stored rows.
type matchRow struct {
	Idx      int
	ClientID *string
	ID       int64
	Name     string // only for tables matched by name too
	Active   bool
}

// existingRow is what matchExisting found for a record: the stored row's ID
// (0 if none) and whether ID is an app default row (user_id NULL), which
// clients can't change.
type existingRow struct {
	ID        int64
	IsDefault bool
}

// matchExisting finds, for each record, the stored row of userID it updates:
// the row with its client_id, else the row with its ID. With byName, an
// active record with neither also takes the user's active row of the same
// name, so the same item made offline on two devices doesn't clash on the
// unique-name index. With hasDefaults, a record whose ID is an app default
// row (user_id NULL) is reported as IsDefault. table is a constant, never
// user input.
func matchExisting(ctx context.Context, tx *sql.Tx, table string, userID int64, byName, hasDefaults bool, rows []matchRow) ([]existingRow, error) {
	found := make([]existingRow, len(rows))
	if len(rows) == 0 {
		return found, nil
	}
	rowsJSON, err := toJSON(rows)
	if err != nil {
		return nil, err
	}

	nameMatch, nameApply := "NULL", ""
	if byName {
		nameMatch = "n.id"
		nameApply = `OUTER APPLY (SELECT TOP 1 t.id FROM ` + table + ` t
		              WHERE j.active = 1 AND t.user_id = @p2 AND t.active = 1 AND t.name = j.name) n`
	}
	defaultMatch, defaultApply := "0", ""
	if hasDefaults {
		defaultMatch = "CASE WHEN d.id IS NULL THEN 0 ELSE 1 END"
		defaultApply = `OUTER APPLY (SELECT TOP 1 t.id FROM ` + table + ` t WHERE t.user_id IS NULL AND t.id = j.id) d`
	}

	q, err := tx.QueryContext(ctx,
		`SELECT j.idx, COALESCE(c.id, i.id, `+nameMatch+`, 0), `+defaultMatch+`
		 FROM OPENJSON(@p1) WITH (idx INT '$.Idx', client_id UNIQUEIDENTIFIER '$.ClientID', id BIGINT '$.ID',
		                          name NVARCHAR(MAX) '$.Name', active BIT '$.Active') j
		 OUTER APPLY (SELECT TOP 1 t.id FROM `+table+` t WHERE t.user_id = @p2 AND t.client_id = j.client_id) c
		 OUTER APPLY (SELECT TOP 1 t.id FROM `+table+` t WHERE t.user_id = @p2 AND t.id = j.id) i
		 `+nameApply+`
		 `+defaultApply,
		rowsJSON, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Sync")
	}
	defer q.Close()
	for q.Next() {
		var idx int
		var row existingRow
		if err := q.Scan(&idx, &row.ID, &row.IsDefault); err != nil {
			return nil, apperror.FromDB(err, "Sync")
		}
		found[idx] = row
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Sync")
	}
	return found, nil
}

// resolveRefs sets the ID of each ref to the stored row of table it points
// at: the user's row with its ClientID, else the row with its ID that the
// user owns (or, with hasDefaults, an app default row). Rows saved earlier in
// the same upload are found too, since they are in the transaction. A ref
// that points at nothing is a validation error on field. table is a
// constant, never user input.
func resolveRefs(ctx context.Context, tx *sql.Tx, table, field string, userID int64, hasDefaults bool, refs []*EntityRef) error {
	if len(refs) == 0 {
		return nil
	}
	type refRow struct {
		Idx      int
		ClientID *string
		ID       int64
	}
	rows := make([]refRow, len(refs))
	for i, ref := range refs {
		rows[i] = refRow{Idx: i, ClientID: ref.ClientID, ID: ref.ID}
	}
	rowsJSON, err := toJSON(rows)
	if err != nil {
		return err
	}

	owner := "t.user_id = @p2"
	if hasDefaults {
		owner = "(t.user_id = @p2 OR t.user_id IS NULL)"
	}
	q, err := tx.QueryContext(ctx,
		`SELECT j.idx, COALESCE(c.id, i.id, 0)
		 FROM OPENJSON(@p1) WITH (idx INT '$.Idx', client_id UNIQUEIDENTIFIER '$.ClientID', id BIGINT '$.ID') j
		 OUTER APPLY (SELECT TOP 1 t.id FROM `+table+` t WHERE t.user_id = @p2 AND t.client_id = j.client_id) c
		 OUTER APPLY (SELECT TOP 1 t.id FROM `+table+` t WHERE `+owner+` AND t.id = j.id) i`,
		rowsJSON, userID)
	if err != nil {
		return apperror.FromDB(err, "Sync")
	}
	defer q.Close()
	for q.Next() {
		var idx int
		var id int64
		if err := q.Scan(&idx, &id); err != nil {
			return apperror.FromDB(err, "Sync")
		}
		if id == 0 {
			return apperror.Validation(map[string]string{field: fmt.Sprintf("refers to a missing record (%s)", refText(refs[idx]))})
		}
		refs[idx].ID = id
	}
	if err := q.Err(); err != nil {
		return apperror.FromDB(err, "Sync")
	}
	return nil
}

func refText(ref *EntityRef) string {
	if ref.ClientID != nil {
		return "clientId " + *ref.ClientID
	}
	return fmt.Sprintf("id %d", ref.ID)
}

// insertedIDs reads the rows of an INSERT with
// OUTPUT inserted.id, <client id text>, keyed by client ID.
func insertedIDs(q *sql.Rows) (map[string]int64, error) {
	defer q.Close()
	ids := map[string]int64{}
	for q.Next() {
		var id int64
		var clientID string
		if err := q.Scan(&id, &clientID); err != nil {
			return nil, err
		}
		ids[clientID] = id
	}
	return ids, q.Err()
}
