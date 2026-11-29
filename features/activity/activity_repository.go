package activity

import (
	"context"
	"encoding/json"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/activity/models"
)

// ActivityRepository holds all SQL for daily activities. Every query is
// scoped to one user.
type ActivityRepository struct{}

// activityRepository is the one ActivityRepository the app uses.
var activityRepository = &ActivityRepository{}

// UpsertSteps saves the steps of each of userID's activities, overwriting
// days that are already stored, and fills in their ID and UpdatedAt. Dates
// must be distinct. All days are written in one statement.
func (r *ActivityRepository) UpsertSteps(ctx context.Context, userID int64, activities []*DailyActivity) error {
	// The days go to SQL Server as one JSON array, read back with OPENJSON.
	type stepsRow struct {
		Date  string
		Steps int64
	}
	days := make([]stepsRow, len(activities))
	byDate := make(map[string]*DailyActivity, len(activities)) // yyyy-MM-dd → activity
	for i, a := range activities {
		date := a.ActivityDate.Format(time.DateOnly)
		days[i] = stepsRow{Date: date, Steps: a.Steps}
		byDate[date] = a
	}
	daysJSON, err := json.Marshal(days)
	if err != nil {
		return apperror.Internal(err)
	}

	rows, err := db.Main.QueryContext(ctx,
		`MERGE daily_activities WITH (HOLDLOCK) AS t
		 USING OPENJSON(@p2) WITH (activity_date DATE '$.Date', steps INT '$.Steps') AS s
		    ON t.user_id = @p1 AND t.activity_date = s.activity_date
		 WHEN MATCHED THEN
		     UPDATE SET steps = s.steps, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN
		     INSERT (user_id, activity_date, steps) VALUES (@p1, s.activity_date, s.steps)
		 OUTPUT inserted.id, inserted.activity_date, inserted.updated_at;`,
		userID, string(daysJSON),
	)
	if err != nil {
		return apperror.FromDB(err, "Activity")
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var date, updatedAt time.Time
		if err := rows.Scan(&id, &date, &updatedAt); err != nil {
			return apperror.FromDB(err, "Activity")
		}
		a := byDate[date.Format(time.DateOnly)]
		a.ID = id
		a.UpdatedAt = updatedAt
	}
	return apperror.FromDB(rows.Err(), "Activity")
}

// ListActivities returns userID's activities from from to to (inclusive),
// oldest first. Dates with nothing synced are left out.
func (r *ActivityRepository) ListActivities(ctx context.Context, userID int64, from, to time.Time) ([]*DailyActivity, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT id, user_id, activity_date, steps, updated_at FROM daily_activities
		 WHERE user_id = @p1 AND activity_date BETWEEN CAST(@p2 AS DATE) AND CAST(@p3 AS DATE)
		 ORDER BY activity_date`,
		userID, from, to,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Activity")
	}
	defer rows.Close()

	activities := []*DailyActivity{}
	for rows.Next() {
		var a DailyActivity
		if err := rows.Scan(&a.ID, &a.UserID, &a.ActivityDate, &a.Steps, &a.UpdatedAt); err != nil {
			return nil, apperror.FromDB(err, "Activity")
		}
		activities = append(activities, &a)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Activity")
	}
	return activities, nil
}
