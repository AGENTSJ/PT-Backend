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

// ListAdvices returns userID's advices changed after since, deleted ones
// included (all when since is nil).
func (r *DatasyncRepository) ListAdvices(ctx context.Context, userID int64, since *time.Time) ([]*AdviceRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT id, `+fmt.Sprintf(clientIDText, "client_id")+`, title, description, conditions, category, status, active, created_at
		 FROM advices
		 WHERE user_id = @p1 AND (@p2 IS NULL OR updated_at > @p2)
		 ORDER BY created_at, id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	defer q.Close()
	advices := []*AdviceRecord{}
	for q.Next() {
		a := &AdviceRecord{}
		if err := q.Scan(&a.ID, &a.ClientID, &a.Title, &a.Description, &a.Conditions, &a.Category, &a.Status, &a.Active, &a.CreatedAt); err != nil {
			return nil, apperror.FromDB(err, "Advice")
		}
		advices = append(advices, a)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	return advices, nil
}

// ListActivities returns userID's daily step totals changed after since (all
// when nil).
func (r *DatasyncRepository) ListActivities(ctx context.Context, userID int64, since *time.Time) ([]*ActivityRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT CONVERT(CHAR(10), activity_date, 23), steps FROM daily_activities
		 WHERE user_id = @p1 AND (@p2 IS NULL OR updated_at > @p2)
		 ORDER BY activity_date`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Activity")
	}
	defer q.Close()
	activities := []*ActivityRecord{}
	for q.Next() {
		a := &ActivityRecord{}
		if err := q.Scan(&a.Date, &a.Steps); err != nil {
			return nil, apperror.FromDB(err, "Activity")
		}
		activities = append(activities, a)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Activity")
	}
	return activities, nil
}

// saveAdvices writes userID's uploaded advices, updated or inserted.
func saveAdvices(ctx context.Context, tx *sql.Tx, userID int64, advices []*AdviceRecord) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(advices) == 0 {
		return synced, nil
	}
	match := make([]matchRow, len(advices))
	for i, a := range advices {
		match[i] = matchRow{Idx: i, ClientID: a.ClientID, ID: a.ID}
	}
	existing, err := matchExisting(ctx, tx, "advices", userID, false, false, match)
	if err != nil {
		return nil, err
	}

	type adviceRow struct {
		ID          int64
		ClientID    string
		Title       string
		Description string
		Conditions  string
		Category    string
		Status      string
		Active      bool
		CreatedAt   string // sqlTimeLayout
	}
	var updates, inserts []adviceRow
	for i, a := range advices {
		row := adviceRow{ID: existing[i].ID, ClientID: *a.ClientID, Title: a.Title, Description: a.Description, Conditions: a.Conditions,
			Category: a.Category, Status: a.Status, Active: a.Active, CreatedAt: a.CreatedAt.UTC().Format(sqlTimeLayout)}
		if row.ID != 0 {
			updates = append(updates, row)
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: row.ID})
		} else {
			inserts = append(inserts, row)
		}
	}

	const adviceColumns = `client_id UNIQUEIDENTIFIER '$.ClientID', title NVARCHAR(MAX) '$.Title',
	                       description NVARCHAR(MAX) '$.Description', conditions NVARCHAR(MAX) '$.Conditions',
	                       category NVARCHAR(30) '$.Category', status NVARCHAR(10) '$.Status', active BIT '$.Active',
	                       created_at DATETIMEOFFSET '$.CreatedAt'`
	if len(updates) > 0 {
		updatesJSON, err := toJSON(updates)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			`UPDATE a SET title = j.title, description = j.description, conditions = j.conditions, category = j.category,
			              status = j.status, active = j.active,
			              client_id = COALESCE(a.client_id, j.client_id), updated_at = SYSUTCDATETIME()
			 FROM advices a
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', `+adviceColumns+`) j ON a.id = j.id
			 WHERE a.user_id = @p2`,
			updatesJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Advice")
		}
	}
	if len(inserts) > 0 {
		insertsJSON, err := toJSON(inserts)
		if err != nil {
			return nil, err
		}
		q, err := tx.QueryContext(ctx,
			`INSERT INTO advices (user_id, client_id, title, description, conditions, category, status, active, created_at)
			 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
			 SELECT @p2, client_id, title, description, conditions, category, status, active, created_at
			 FROM OPENJSON(@p1) WITH (`+adviceColumns+`)`,
			insertsJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Advice")
		}
		newIDs, err := insertedIDs(q)
		if err != nil {
			return nil, apperror.FromDB(err, "Advice")
		}
		for _, row := range inserts {
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: newIDs[row.ClientID]})
		}
	}
	return synced, nil
}

// saveActivities overwrites userID's step totals on the dates sent.
func saveActivities(ctx context.Context, tx *sql.Tx, userID int64, activities []*ActivityRecord) error {
	if len(activities) == 0 {
		return nil
	}
	rowsJSON, err := toJSON(activities)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`MERGE daily_activities WITH (HOLDLOCK) AS t
		 USING (SELECT activity_date, steps FROM OPENJSON(@p1) WITH (activity_date DATE '$.date', steps INT '$.steps')) AS s
		    ON t.user_id = @p2 AND t.activity_date = s.activity_date
		 WHEN MATCHED THEN UPDATE SET steps = s.steps, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, activity_date, steps) VALUES (@p2, s.activity_date, s.steps);`,
		rowsJSON, userID)
	return apperror.FromDB(err, "Activity")
}
