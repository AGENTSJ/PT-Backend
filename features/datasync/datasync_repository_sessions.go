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

// ListSessions returns userID's sessions changed after since (all when since
// is nil), each with its workouts in the order added.
func (r *DatasyncRepository) ListSessions(ctx context.Context, userID int64, since *time.Time) ([]*SessionRecord, error) {
	// One row per workout; an empty session comes back once with NULLs.
	q, err := db.Main.QueryContext(ctx,
		`SELECT sh.id, CONVERT(CHAR(10), sh.date_key, 23), ws.workout_id, `+fmt.Sprintf(clientIDText, "w.client_id")+`
		 FROM session_history sh
		 LEFT JOIN workouts_in_session ws ON ws.session_history_id = sh.id
		 LEFT JOIN workouts w             ON w.id = ws.workout_id
		 WHERE sh.user_id = @p1 AND (@p2 IS NULL OR sh.updated_at > @p2)
		 ORDER BY sh.date_key, ws.id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	defer q.Close()

	sessions := []*SessionRecord{}
	for q.Next() {
		var id int64
		var date string
		var workoutID *int64
		var workoutClientID *string
		if err := q.Scan(&id, &date, &workoutID, &workoutClientID); err != nil {
			return nil, apperror.FromDB(err, "Session")
		}
		if len(sessions) == 0 || sessions[len(sessions)-1].ID != id {
			sessions = append(sessions, &SessionRecord{ID: id, Date: date, Workouts: []EntityRef{}})
		}
		if workoutID != nil {
			s := sessions[len(sessions)-1]
			s.Workouts = append(s.Workouts, EntityRef{ClientID: workoutClientID, ID: *workoutID})
		}
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Session")
	}
	return sessions, nil
}

// saveSessions writes userID's uploaded sessions: each is created or bumped
// by its date and its workouts replaced, in the order sent (a workout listed
// twice keeps its first place).
func saveSessions(ctx context.Context, tx *sql.Tx, userID int64, sessions []*SessionRecord) error {
	if len(sessions) == 0 {
		return nil
	}
	refs := []*EntityRef{}
	dates := make([]string, len(sessions))
	for i, s := range sessions {
		for j := range s.Workouts {
			refs = append(refs, &s.Workouts[j])
		}
		dates[i] = s.Date
	}
	if err := resolveRefs(ctx, tx, "workouts", "sessions.workouts", userID, true, refs); err != nil {
		return err
	}

	datesJSON, err := toJSON(dates)
	if err != nil {
		return err
	}
	q, err := tx.QueryContext(ctx,
		`MERGE session_history WITH (HOLDLOCK) AS t
		 USING (SELECT CAST(value AS DATE) AS date_key FROM OPENJSON(@p1)) AS s
		    ON t.user_id = @p2 AND t.date_key = s.date_key
		 WHEN MATCHED THEN UPDATE SET updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, date_key) VALUES (@p2, s.date_key)
		 OUTPUT inserted.id, CONVERT(CHAR(10), inserted.date_key, 23);`,
		datesJSON, userID)
	if err != nil {
		return apperror.FromDB(err, "Session")
	}
	sessionIDs, err := insertedIDs(q) // keyed by date here
	if err != nil {
		return apperror.FromDB(err, "Session")
	}

	type linkRow struct {
		SessionID int64
		WorkoutID int64
		Ord       int
	}
	ids := make([]int64, 0, len(sessions))
	links := []linkRow{}
	for _, s := range sessions {
		id := sessionIDs[s.Date]
		ids = append(ids, id)
		seen := map[int64]bool{}
		for _, w := range s.Workouts {
			if seen[w.ID] {
				continue
			}
			seen[w.ID] = true
			links = append(links, linkRow{SessionID: id, WorkoutID: w.ID, Ord: len(links)})
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM workouts_in_session WHERE session_history_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))`,
		db.IDsJSON(ids)); err != nil {
		return apperror.FromDB(err, "Session")
	}
	if len(links) == 0 {
		return nil
	}
	linksJSON, err := toJSON(links)
	if err != nil {
		return err
	}
	// Identity values follow the ORDER BY of an INSERT ... SELECT, and a
	// session's workouts are listed by id, so this keeps their order.
	_, err = tx.ExecContext(ctx,
		`INSERT INTO workouts_in_session (session_history_id, workout_id)
		 SELECT session_id, workout_id
		 FROM OPENJSON(@p1) WITH (session_id BIGINT '$.SessionID', workout_id BIGINT '$.WorkoutID', ord INT '$.Ord')
		 ORDER BY ord`,
		linksJSON)
	return apperror.FromDB(err, "Session")
}
