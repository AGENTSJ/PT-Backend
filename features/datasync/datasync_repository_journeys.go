package datasync

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/datasync/models"
)

// GetUser returns userID's details if they changed after since (always when
// since is nil), else nil.
func (r *DatasyncRepository) GetUser(ctx context.Context, userID int64, since *time.Time) (*UserRecord, error) {
	u := &UserRecord{}
	err := db.Main.QueryRowContext(ctx,
		`SELECT name, email, gender, CONVERT(CHAR(10), date_of_birth, 23) FROM users
		 WHERE id = @p1 AND (@p2 IS NULL OR updated_at > @p2)`,
		userID, since,
	).Scan(&u.Name, &u.Email, &u.Gender, &u.DateOfBirth)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "User")
	}
	return u, nil
}

// ListGoals returns userID's goals changed after since (all when nil).
func (r *DatasyncRepository) ListGoals(ctx context.Context, userID int64, since *time.Time) ([]*GoalRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT id, `+fmt.Sprintf(clientIDText, "client_id")+`, calorie_change_goal, step_goal, target_weight, created_at
		 FROM user_goals
		 WHERE user_id = @p1 AND (@p2 IS NULL OR updated_at > @p2)
		 ORDER BY created_at, id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	defer q.Close()
	goals := []*GoalRecord{}
	for q.Next() {
		g := &GoalRecord{}
		if err := q.Scan(&g.ID, &g.ClientID, &g.CalorieChangeGoal, &g.StepGoal, &g.TargetWeight, &g.CreatedAt); err != nil {
			return nil, apperror.FromDB(err, "Goal")
		}
		goals = append(goals, g)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	return goals, nil
}

// ListProfiles returns userID's physical profiles changed after since (all
// when nil).
func (r *DatasyncRepository) ListProfiles(ctx context.Context, userID int64, since *time.Time) ([]*ProfileRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT id, `+fmt.Sprintf(clientIDText, "client_id")+`, height, weight, activity_level, created_at
		 FROM user_physical_profiles
		 WHERE user_id = @p1 AND (@p2 IS NULL OR updated_at > @p2)
		 ORDER BY created_at, id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	defer q.Close()
	profiles := []*ProfileRecord{}
	for q.Next() {
		p := &ProfileRecord{}
		if err := q.Scan(&p.ID, &p.ClientID, &p.Height, &p.Weight, &p.ActivityLevel, &p.CreatedAt); err != nil {
			return nil, apperror.FromDB(err, "Physical profile")
		}
		profiles = append(profiles, p)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	return profiles, nil
}

// GetActivePointers returns the user's active goal and active physical
// profile, each only if it was switched after since (always when nil).
func (r *DatasyncRepository) GetActivePointers(ctx context.Context, userID int64, since *time.Time) (goal, profile *EntityRef, err error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT 'g', g.id, `+fmt.Sprintf(clientIDText, "g.client_id")+`
		 FROM active_user_goals a JOIN user_goals g ON g.id = a.active_goal_id
		 WHERE a.user_id = @p1 AND (@p2 IS NULL OR a.updated_at > @p2)
		 UNION ALL
		 SELECT 'p', p.id, `+fmt.Sprintf(clientIDText, "p.client_id")+`
		 FROM active_user_physical_profiles a JOIN user_physical_profiles p ON p.id = a.active_profile_id
		 WHERE a.user_id = @p1 AND (@p2 IS NULL OR a.updated_at > @p2)`,
		userID, since)
	if err != nil {
		return nil, nil, apperror.FromDB(err, "Goal")
	}
	defer q.Close()
	for q.Next() {
		var kind string
		ref := &EntityRef{}
		if err := q.Scan(&kind, &ref.ID, &ref.ClientID); err != nil {
			return nil, nil, apperror.FromDB(err, "Goal")
		}
		if kind == "g" {
			goal = ref
		} else {
			profile = ref
		}
	}
	if err := q.Err(); err != nil {
		return nil, nil, apperror.FromDB(err, "Goal")
	}
	return goal, profile, nil
}

// ListJourneys returns userID's journeys changed after since, deleted ones
// included (all when nil).
func (r *DatasyncRepository) ListJourneys(ctx context.Context, userID int64, since *time.Time) ([]*JourneyRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT j.id, `+fmt.Sprintf(clientIDText, "j.client_id")+`, j.goal_id, `+fmt.Sprintf(clientIDText, "g.client_id")+`,
		        CONVERT(CHAR(10), j.start_date, 23), CONVERT(CHAR(10), j.till_date, 23),
		        j.stopping_reason, j.journey_state, j.active
		 FROM journeys j
		 JOIN user_goals g ON g.id = j.goal_id
		 WHERE j.user_id = @p1 AND (@p2 IS NULL OR j.updated_at > @p2)
		 ORDER BY j.start_date, j.id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	defer q.Close()
	journeys := []*JourneyRecord{}
	for q.Next() {
		j := &JourneyRecord{}
		err := q.Scan(&j.ID, &j.ClientID, &j.Goal.ID, &j.Goal.ClientID, &j.StartDate, &j.TillDate,
			&j.StoppingReason, &j.JourneyState, &j.Active)
		if err != nil {
			return nil, apperror.FromDB(err, "Journey")
		}
		journeys = append(journeys, j)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return journeys, nil
}

// saveUser writes the user's own details when sent.
func saveUser(ctx context.Context, tx *sql.Tx, userID int64, u *UserRecord) error {
	if u == nil {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE users SET name = @p2, gender = @p3, date_of_birth = CAST(@p4 AS DATE), updated_at = SYSUTCDATETIME()
		 WHERE id = @p1`,
		userID, u.Name, u.Gender, u.DateOfBirth)
	return apperror.FromDB(err, "User")
}

// sqlTimeLayout formats a time for a DATETIMEOFFSET read by OPENJSON, which
// takes at most 7 fractional digits (Go's JSON gives up to 9).
const sqlTimeLayout = "2006-01-02T15:04:05.0000000-07:00"

// historyRow is a goal or profile to insert, with the time the device made it
// (in sqlTimeLayout).
type historyRow struct {
	ClientID      string
	CreatedAt     string
	Calorie       float64
	Steps         int64
	TargetWeight  float64
	Height        float64
	Weight        float64
	ActivityLevel string
}

// saveHistory inserts the new rows of an append-only history table (goals
// or profiles) and returns the IDs of all rows sent. Rows already stored only
// get a client ID they lacked. insert is the INSERT ... SELECT reading
// historyRow fields from OPENJSON(@p1) for user @p2.
func saveHistory(ctx context.Context, tx *sql.Tx, table, entity, insert string, userID int64, match []matchRow, rows []historyRow) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(rows) == 0 {
		return synced, nil
	}
	existing, err := matchExisting(ctx, tx, table, userID, false, false, match)
	if err != nil {
		return nil, err
	}
	type backfillRow struct {
		ID       int64
		ClientID string
	}
	var backfill []backfillRow
	var inserts []historyRow
	for i, row := range rows {
		if existing[i].ID != 0 {
			backfill = append(backfill, backfillRow{ID: existing[i].ID, ClientID: row.ClientID})
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: existing[i].ID})
		} else {
			inserts = append(inserts, row)
		}
	}
	if len(backfill) > 0 {
		backfillJSON, err := toJSON(backfill)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE t SET client_id = j.client_id, updated_at = SYSUTCDATETIME()
			 FROM `+table+` t
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', client_id UNIQUEIDENTIFIER '$.ClientID') j ON t.id = j.id
			 WHERE t.user_id = @p2 AND t.client_id IS NULL`,
			backfillJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, entity)
		}
	}
	if len(inserts) > 0 {
		insertsJSON, err := toJSON(inserts)
		if err != nil {
			return nil, err
		}
		q, err := tx.QueryContext(ctx, insert, insertsJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, entity)
		}
		newIDs, err := insertedIDs(q)
		if err != nil {
			return nil, apperror.FromDB(err, entity)
		}
		for _, row := range inserts {
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: newIDs[row.ClientID]})
		}
	}
	return synced, nil
}

// saveGoals inserts userID's new goals.
func saveGoals(ctx context.Context, tx *sql.Tx, userID int64, goals []*GoalRecord) ([]SyncedID, error) {
	match := make([]matchRow, len(goals))
	rows := make([]historyRow, len(goals))
	for i, g := range goals {
		match[i] = matchRow{Idx: i, ClientID: g.ClientID, ID: g.ID}
		rows[i] = historyRow{ClientID: *g.ClientID, CreatedAt: g.CreatedAt.UTC().Format(sqlTimeLayout), Calorie: g.CalorieChangeGoal, Steps: g.StepGoal, TargetWeight: g.TargetWeight}
	}
	return saveHistory(ctx, tx, "user_goals", "Goal",
		`INSERT INTO user_goals (user_id, client_id, calorie_change_goal, step_goal, target_weight, created_at)
		 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
		 SELECT @p2, client_id, calorie, steps, target_weight, created_at
		 FROM OPENJSON(@p1) WITH (client_id UNIQUEIDENTIFIER '$.ClientID', created_at DATETIMEOFFSET '$.CreatedAt',
		                          calorie FLOAT '$.Calorie', steps INT '$.Steps', target_weight FLOAT '$.TargetWeight')`,
		userID, match, rows)
}

// saveProfiles inserts userID's new physical profiles.
func saveProfiles(ctx context.Context, tx *sql.Tx, userID int64, profiles []*ProfileRecord) ([]SyncedID, error) {
	match := make([]matchRow, len(profiles))
	rows := make([]historyRow, len(profiles))
	for i, p := range profiles {
		match[i] = matchRow{Idx: i, ClientID: p.ClientID, ID: p.ID}
		rows[i] = historyRow{ClientID: *p.ClientID, CreatedAt: p.CreatedAt.UTC().Format(sqlTimeLayout), Height: p.Height, Weight: p.Weight, ActivityLevel: p.ActivityLevel}
	}
	return saveHistory(ctx, tx, "user_physical_profiles", "Physical profile",
		`INSERT INTO user_physical_profiles (user_id, client_id, height, weight, activity_level, created_at)
		 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
		 SELECT @p2, client_id, height, weight, activity_level, created_at
		 FROM OPENJSON(@p1) WITH (client_id UNIQUEIDENTIFIER '$.ClientID', created_at DATETIMEOFFSET '$.CreatedAt',
		                          height FLOAT '$.Height', weight FLOAT '$.Weight', activity_level NVARCHAR(20) '$.ActivityLevel')`,
		userID, match, rows)
}

// saveActivePointer points userID's active goal or profile (pointerTable
// with column pointerColumn) at the row ref of table.
func saveActivePointer(ctx context.Context, tx *sql.Tx, table, pointerTable, pointerColumn, field string, userID int64, ref *EntityRef) error {
	if ref == nil {
		return nil
	}
	if err := resolveRefs(ctx, tx, table, field, userID, false, []*EntityRef{ref}); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx,
		`MERGE `+pointerTable+` WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, @p2)) AS s (user_id, target_id) ON t.user_id = s.user_id
		 WHEN MATCHED THEN UPDATE SET `+pointerColumn+` = s.target_id, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, `+pointerColumn+`) VALUES (s.user_id, s.target_id);`,
		userID, ref.ID)
	return apperror.FromDB(err, field)
}

// saveJourneys writes userID's uploaded journeys, updates before inserts so a
// journey ended and a new one started in the same upload don't count as two
// ongoing ones, then points active_journeys at the ongoing active journey,
// if any.
func saveJourneys(ctx context.Context, tx *sql.Tx, userID int64, journeys []*JourneyRecord) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(journeys) == 0 {
		return synced, nil
	}
	refs := make([]*EntityRef, len(journeys))
	match := make([]matchRow, len(journeys))
	for i, j := range journeys {
		refs[i] = &j.Goal
		match[i] = matchRow{Idx: i, ClientID: j.ClientID, ID: j.ID}
	}
	if err := resolveRefs(ctx, tx, "user_goals", "journeys.goal", userID, false, refs); err != nil {
		return nil, err
	}
	existing, err := matchExisting(ctx, tx, "journeys", userID, false, false, match)
	if err != nil {
		return nil, err
	}

	type journeyRow struct {
		ID             int64
		ClientID       string
		GoalID         int64
		StartDate      string
		TillDate       *string
		StoppingReason *string
		JourneyState   string
		Active         bool
	}
	var updates, inserts []journeyRow
	for i, j := range journeys {
		row := journeyRow{ID: existing[i].ID, ClientID: *j.ClientID, GoalID: j.Goal.ID, StartDate: j.StartDate, TillDate: j.TillDate,
			StoppingReason: j.StoppingReason, JourneyState: j.JourneyState, Active: j.Active}
		if row.ID != 0 {
			updates = append(updates, row)
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: row.ID})
		} else {
			inserts = append(inserts, row)
		}
	}

	const journeyColumns = `client_id UNIQUEIDENTIFIER '$.ClientID', goal_id BIGINT '$.GoalID', start_date DATE '$.StartDate',
	                        till_date DATE '$.TillDate', stopping_reason NVARCHAR(MAX) '$.StoppingReason',
	                        journey_state NVARCHAR(10) '$.JourneyState', active BIT '$.Active'`
	if len(updates) > 0 {
		updatesJSON, err := toJSON(updates)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE t SET goal_id = j.goal_id, start_date = j.start_date, till_date = j.till_date,
			              stopping_reason = j.stopping_reason, journey_state = j.journey_state, active = j.active,
			              client_id = COALESCE(t.client_id, j.client_id), updated_at = SYSUTCDATETIME()
			 FROM journeys t
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', `+journeyColumns+`) j ON t.id = j.id
			 WHERE t.user_id = @p2`,
			updatesJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Ongoing journey")
		}
	}
	if len(inserts) > 0 {
		insertsJSON, err := toJSON(inserts)
		if err != nil {
			return nil, err
		}
		q, err := tx.QueryContext(ctx,
			`INSERT INTO journeys (user_id, client_id, goal_id, start_date, till_date, stopping_reason, journey_state, active)
			 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
			 SELECT @p2, client_id, goal_id, start_date, till_date, stopping_reason, journey_state, active
			 FROM OPENJSON(@p1) WITH (`+journeyColumns+`)`,
			insertsJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Ongoing journey")
		}
		newIDs, err := insertedIDs(q)
		if err != nil {
			return nil, apperror.FromDB(err, "Ongoing journey")
		}
		for _, row := range inserts {
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: newIDs[row.ClientID]})
		}
	}

	// active_journeys says which journey is ongoing; rebuild it from the
	// journeys themselves.
	_, err = tx.ExecContext(ctx,
		`DELETE FROM active_journeys WHERE user_id = @p1;
		 INSERT INTO active_journeys (user_id, active_journey_id)
		 SELECT user_id, id FROM journeys WHERE user_id = @p1 AND journey_state = N'OnGoing' AND active = 1;`,
		userID)
	return synced, apperror.FromDB(err, "Journey")
}
