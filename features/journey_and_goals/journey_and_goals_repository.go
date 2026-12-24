package journeyandgoals

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/journey_and_goals/models"
	physicalprofilemodels "pt/features/user_physical_profile/models"
)

// JourneyAndGoalsRepository holds all SQL for goals and journeys. Every
// query is scoped to one user.
type JourneyAndGoalsRepository struct{}

// journeyAndGoalsRepository is the one JourneyAndGoalsRepository the app uses.
var journeyAndGoalsRepository = &JourneyAndGoalsRepository{}

// ---------------------------------------------------------------------------
// Goals
// ---------------------------------------------------------------------------

const goalColumns = `id, user_id, calorie_change_goal, step_goal, target_weight, created_at`

func scanGoal(row db.Row) (*UserGoal, error) {
	var g UserGoal
	err := row.Scan(&g.ID, &g.UserID, &g.CalorieChangeGoal, &g.StepGoal, &g.TargetWeight, &g.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &g, nil
}

// CreateGoal saves g, fills in its ID and CreatedAt, and makes it the user's
// active goal.
func (r *JourneyAndGoalsRepository) CreateGoal(ctx context.Context, g *UserGoal) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Goal")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`INSERT INTO user_goals (user_id, calorie_change_goal, step_goal, target_weight)
		 OUTPUT inserted.id, inserted.created_at
		 VALUES (@p1, @p2, @p3, @p4)`,
		g.UserID, g.CalorieChangeGoal, g.StepGoal, g.TargetWeight,
	).Scan(&g.ID, &g.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Goal")
	}

	_, err = tx.ExecContext(ctx,
		`MERGE active_user_goals WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, @p2)) AS s (user_id, active_goal_id) ON t.user_id = s.user_id
		 WHEN MATCHED THEN UPDATE SET active_goal_id = s.active_goal_id, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, active_goal_id) VALUES (s.user_id, s.active_goal_id);`,
		g.UserID, g.ID,
	)
	if err != nil {
		return apperror.FromDB(err, "Goal")
	}
	return apperror.FromDB(tx.Commit(), "Goal")
}

// GetActiveGoal returns the user's active goal, or nil if they have none.
func (r *JourneyAndGoalsRepository) GetActiveGoal(ctx context.Context, userID int64) (*UserGoal, error) {
	g, err := scanGoal(db.Main.QueryRowContext(ctx,
		`SELECT `+goalColumns+` FROM user_goals
		 WHERE id = (SELECT active_goal_id FROM active_user_goals WHERE user_id = @p1)`,
		userID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	return g, nil
}

// GetGoalBefore returns the user's latest goal created before t, or nil if
// there is none.
func (r *JourneyAndGoalsRepository) GetGoalBefore(ctx context.Context, userID int64, t time.Time) (*UserGoal, error) {
	g, err := scanGoal(db.Main.QueryRowContext(ctx,
		`SELECT TOP 1 `+goalColumns+` FROM user_goals
		 WHERE user_id = @p1 AND created_at < @p2
		 ORDER BY created_at DESC, id DESC`,
		userID, t,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	return g, nil
}

// ListGoals returns the user's goal history, newest first.
func (r *JourneyAndGoalsRepository) ListGoals(ctx context.Context, userID int64) ([]*UserGoal, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+goalColumns+` FROM user_goals
		 WHERE user_id = @p1
		 ORDER BY created_at DESC, id DESC`,
		userID,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	defer rows.Close()

	goals := []*UserGoal{}
	for rows.Next() {
		g, err := scanGoal(rows)
		if err != nil {
			return nil, apperror.FromDB(err, "Goal")
		}
		goals = append(goals, g)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	return goals, nil
}

// ---------------------------------------------------------------------------
// Journeys
// ---------------------------------------------------------------------------

// journeySelect loads journeys with their goal and start physical profile in
// one query: the user's latest physical profile created by the end of
// the start date (UTC). Add a WHERE on j.
const journeySelect = `
	SELECT j.id, j.user_id, j.start_date, j.till_date, j.stopping_reason, j.journey_state,
	       g.id, g.user_id, g.calorie_change_goal, g.step_goal, g.target_weight, g.created_at,
	       p.id, p.height, p.weight, p.activity_level, p.created_at
	FROM journeys j
	JOIN user_goals g ON g.id = j.goal_id
	OUTER APPLY (
	    SELECT TOP 1 id, height, weight, activity_level, created_at
	    FROM user_physical_profiles
	    WHERE user_id = j.user_id
	      AND created_at < TODATETIMEOFFSET(DATEADD(DAY, 1, CAST(j.start_date AS DATETIME2)), 0)
	    ORDER BY created_at DESC, id DESC
	) p`

func scanJourney(row db.Row) (*Journey, error) {
	var j Journey
	var (
		profileID        *int64
		height, weight   *float64
		activityLevel    *physicalprofilemodels.ActivityLevel
		profileCreatedAt *time.Time
	)
	err := row.Scan(
		&j.ID, &j.UserID, &j.StartDate, &j.TillDate, &j.StoppingReason, &j.JourneyState,
		&j.Goal.ID, &j.Goal.UserID, &j.Goal.CalorieChangeGoal, &j.Goal.StepGoal, &j.Goal.TargetWeight, &j.Goal.CreatedAt,
		&profileID, &height, &weight, &activityLevel, &profileCreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if profileID != nil {
		j.StartPhysicalProfile = &physicalprofilemodels.UserPhysicalProfile{
			ID:            *profileID,
			UserID:        j.UserID,
			Height:        *height,
			Weight:        *weight,
			ActivityLevel: *activityLevel,
			CreatedAt:     *profileCreatedAt,
		}
	}
	return &j, nil
}

// CreateJourney saves j as the user's ongoing journey and fills in its ID.
// j.Goal must be set. If the user already has an ongoing journey it is a
// Conflict.
func (r *JourneyAndGoalsRepository) CreateJourney(ctx context.Context, j *Journey) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`INSERT INTO journeys (user_id, goal_id, start_date, journey_state)
		 OUTPUT inserted.id
		 VALUES (@p1, @p2, CAST(@p3 AS DATE), @p4)`,
		j.UserID, j.Goal.ID, j.StartDate, j.JourneyState,
	).Scan(&j.ID)
	if err != nil {
		return apperror.FromDB(err, "Ongoing journey")
	}

	_, err = tx.ExecContext(ctx,
		`INSERT INTO active_journeys (user_id, active_journey_id) VALUES (@p1, @p2)`,
		j.UserID, j.ID,
	)
	if err != nil {
		return apperror.FromDB(err, "Ongoing journey")
	}
	return apperror.FromDB(tx.Commit(), "Journey")
}

// GetJourney returns the user's journey with this id. A journey of another
// user is NotFound.
func (r *JourneyAndGoalsRepository) GetJourney(ctx context.Context, userID, id int64) (*Journey, error) {
	j, err := scanJourney(db.Main.QueryRowContext(ctx,
		journeySelect+` WHERE j.id = @p1 AND j.user_id = @p2 AND j.active = 1`, id, userID,
	))
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return j, nil
}

// GetActiveJourney returns the user's ongoing journey, or nil if they have none.
func (r *JourneyAndGoalsRepository) GetActiveJourney(ctx context.Context, userID int64) (*Journey, error) {
	j, err := scanJourney(db.Main.QueryRowContext(ctx,
		journeySelect+` WHERE j.id = (SELECT active_journey_id FROM active_journeys WHERE user_id = @p1) AND j.active = 1`,
		userID,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return j, nil
}

// ListJourneys returns all the user's journeys, most recently started first.
func (r *JourneyAndGoalsRepository) ListJourneys(ctx context.Context, userID int64) ([]*Journey, error) {
	rows, err := db.Main.QueryContext(ctx,
		journeySelect+` WHERE j.user_id = @p1 AND j.active = 1 ORDER BY j.start_date DESC, j.id DESC`, userID,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	defer rows.Close()

	journeys := []*Journey{}
	for rows.Next() {
		j, err := scanJourney(rows)
		if err != nil {
			return nil, apperror.FromDB(err, "Journey")
		}
		journeys = append(journeys, j)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return journeys, nil
}

// EndJourney saves j's final state, till date and stopping reason and clears
// it as the user's active journey. If j is no longer ongoing (ended by a
// concurrent request) it is a Conflict.
func (r *JourneyAndGoalsRepository) EndJourney(ctx context.Context, j *Journey) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	res, err := tx.ExecContext(ctx,
		`UPDATE journeys SET journey_state = @p3, till_date = CAST(@p4 AS DATE), stopping_reason = @p5,
		                     updated_at = SYSUTCDATETIME()
		 WHERE id = @p1 AND user_id = @p2 AND active = 1 AND journey_state = N'OnGoing'`,
		j.ID, j.UserID, j.JourneyState, j.TillDate, j.StoppingReason,
	)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.Conflict("Journey has already ended")
	}

	_, err = tx.ExecContext(ctx, `DELETE FROM active_journeys WHERE active_journey_id = @p1`, j.ID)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	return apperror.FromDB(tx.Commit(), "Journey")
}

// ListJourneyDays returns, oldest first, every day of userID's from from to
// to (inclusive; nil means no end) that has at least one food logged, with
// what it contributes to journey progress (see JourneyDay). It reads the
// nutrition, activity and physical profile tables in one query.
//
// The body on a day is the user's latest physical profile created by the end
// of that day (UTC); for days before their first profile, the first one.
func (r *JourneyAndGoalsRepository) ListJourneyDays(ctx context.Context, userID int64, from time.Time, to *time.Time) ([]JourneyDay, error) {
	rows, err := db.Main.QueryContext(ctx,
		`WITH eaten AS (
		     -- Macros are per 100 g of food; grams eaten = quantity * in_grams.
		     SELECT d.date_time AS day,
		            SUM(lf.quantity * s.in_grams / 100 * COALESCE(pro.value, 0))  AS protein,
		            SUM(lf.quantity * s.in_grams / 100 * COALESCE(carb.value, 0)) AS carbohydrate,
		            SUM(lf.quantity * s.in_grams / 100 * COALESCE(fat.value, 0))  AS fat
		     FROM days d
		     JOIN meals m              ON m.day_id = d.id
		     JOIN logged_foods lf      ON lf.meal_id = m.id
		     JOIN food_servings s      ON s.id = lf.serving_id
		     LEFT JOIN macro_nutrients pro  ON pro.food_id = s.food_id  AND pro.nutrient = 'protein'
		     LEFT JOIN macro_nutrients carb ON carb.food_id = s.food_id AND carb.nutrient = 'carbohydrate'
		     LEFT JOIN macro_nutrients fat  ON fat.food_id = s.food_id  AND fat.nutrient = 'fat'
		     WHERE d.user_id = @p1 AND d.date_time >= CAST(@p2 AS DATE)
		       AND (@p3 IS NULL OR d.date_time <= CAST(@p3 AS DATE))
		     GROUP BY d.date_time
		 )
		 SELECT e.day, e.protein, e.carbohydrate, e.fat, COALESCE(a.steps, 0),
		        p.weight, p.height, u.gender, u.date_of_birth
		 FROM eaten e
		 JOIN users u ON u.id = @p1
		 LEFT JOIN daily_activities a ON a.user_id = @p1 AND a.activity_date = e.day
		 CROSS APPLY (SELECT TODATETIMEOFFSET(DATEADD(DAY, 1, CAST(e.day AS DATETIME2)), 0) AS day_end) de
		 OUTER APPLY (
		     SELECT TOP 1 weight, height
		     FROM user_physical_profiles
		     WHERE user_id = @p1
		     -- Profiles created by the end of the day first, latest of them
		     -- first; otherwise the earliest profile after it.
		     ORDER BY CASE WHEN created_at < de.day_end THEN 0 ELSE 1 END,
		              CASE WHEN created_at < de.day_end THEN created_at END DESC,
		              created_at
		 ) p
		 ORDER BY e.day`,
		userID, from, to,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	defer rows.Close()

	days := []JourneyDay{}
	for rows.Next() {
		var d JourneyDay
		err := rows.Scan(&d.Date, &d.Protein, &d.Carbohydrate, &d.Fat, &d.Steps,
			&d.Weight, &d.Height, &d.Gender, &d.DateOfBirth)
		if err != nil {
			return nil, apperror.FromDB(err, "Journey")
		}
		days = append(days, d)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return days, nil
}

// DeleteJourney soft-deletes one of the user's ended journeys (active = 0),
// so sync can tell other devices to drop it. An ongoing journey is a
// Conflict.
func (r *JourneyAndGoalsRepository) DeleteJourney(ctx context.Context, userID, id int64) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE journeys SET active = 0, updated_at = SYSUTCDATETIME()
		 WHERE id = @p1 AND user_id = @p2 AND active = 1 AND journey_state <> N'OnGoing'`,
		id, userID,
	)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.Conflict("Stop the journey before removing it")
	}
	return nil
}
