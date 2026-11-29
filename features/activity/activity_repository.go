package activity

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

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
	dates := make([]time.Time, len(activities))
	steps := make([]int64, len(activities))
	byDate := make(map[string]*DailyActivity, len(activities)) // yyyy-MM-dd → activity
	for i, a := range activities {
		dates[i] = a.ActivityDate
		steps[i] = a.Steps
		byDate[a.ActivityDate.Format(time.DateOnly)] = a
	}

	rows, err := db.Main.Query(ctx,
		`INSERT INTO daily_activities (user_id, activity_date, steps)
		 SELECT $1, t.activity_date, t.steps
		 FROM unnest($2::date[], $3::int[]) AS t (activity_date, steps)
		 ON CONFLICT (user_id, activity_date)
		 DO UPDATE SET steps = EXCLUDED.steps, updated_at = now()
		 RETURNING id, activity_date, updated_at`,
		userID, dates, steps,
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
	rows, err := db.Main.Query(ctx,
		`SELECT id, user_id, activity_date, steps, updated_at FROM daily_activities
		 WHERE user_id = $1 AND activity_date BETWEEN $2 AND $3
		 ORDER BY activity_date`,
		userID, from, to,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Activity")
	}
	activities, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*DailyActivity, error) {
		var a DailyActivity
		err := row.Scan(&a.ID, &a.UserID, &a.ActivityDate, &a.Steps, &a.UpdatedAt)
		return &a, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Activity")
	}
	return activities, nil
}
