package journeyandgoals

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/journey_and_goals/models"
	physicalprofilemodels "pt/features/user_physical_profile/models"
)

// JourneyAndGoalsRepository holds all SQL for goals and journeys. Every
// query is scoped to one user.
type JourneyAndGoalsRepository struct{}

func NewJourneyAndGoalsRepository() *JourneyAndGoalsRepository {
	return &JourneyAndGoalsRepository{}
}

// ---------------------------------------------------------------------------
// Goals
// ---------------------------------------------------------------------------

const goalColumns = `id, user_id, calorie_change_goal, step_goal, target_weight, created_at`

func scanGoal(row pgx.Row) (*UserGoal, error) {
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
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Goal")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO user_goals (user_id, calorie_change_goal, step_goal, target_weight)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		g.UserID, g.CalorieChangeGoal, g.StepGoal, g.TargetWeight,
	).Scan(&g.ID, &g.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Goal")
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO active_user_goals (user_id, active_goal_id) VALUES ($1, $2)
		 ON CONFLICT (user_id) DO UPDATE SET active_goal_id = EXCLUDED.active_goal_id`,
		g.UserID, g.ID,
	)
	if err != nil {
		return apperror.FromDB(err, "Goal")
	}
	return apperror.FromDB(tx.Commit(ctx), "Goal")
}

// GetActiveGoal returns the user's active goal, or nil if they have none.
func (r *JourneyAndGoalsRepository) GetActiveGoal(ctx context.Context, userID int64) (*UserGoal, error) {
	g, err := scanGoal(db.Main.QueryRow(ctx,
		`SELECT `+goalColumns+` FROM user_goals
		 WHERE id = (SELECT active_goal_id FROM active_user_goals WHERE user_id = $1)`,
		userID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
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
	g, err := scanGoal(db.Main.QueryRow(ctx,
		`SELECT `+goalColumns+` FROM user_goals
		 WHERE user_id = $1 AND created_at < $2
		 ORDER BY created_at DESC, id DESC
		 LIMIT 1`,
		userID, t,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	return g, nil
}

// ListGoals returns the user's goal history, newest first.
func (r *JourneyAndGoalsRepository) ListGoals(ctx context.Context, userID int64) ([]*UserGoal, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+goalColumns+` FROM user_goals
		 WHERE user_id = $1
		 ORDER BY created_at DESC, id DESC`,
		userID,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Goal")
	}
	goals, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*UserGoal, error) {
		return scanGoal(row)
	})
	if err != nil {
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
	LEFT JOIN LATERAL (
	    SELECT id, height, weight, activity_level, created_at
	    FROM user_physical_profiles
	    WHERE user_id = j.user_id
	      AND created_at < (j.start_date + 1)::timestamp AT TIME ZONE 'UTC'
	    ORDER BY created_at DESC, id DESC
	    LIMIT 1
	) p ON TRUE`

func scanJourney(row pgx.Row) (*Journey, error) {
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
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO journeys (user_id, goal_id, start_date, journey_state)
		 VALUES ($1, $2, $3, $4) RETURNING id`,
		j.UserID, j.Goal.ID, j.StartDate, j.JourneyState,
	).Scan(&j.ID)
	if err != nil {
		return apperror.FromDB(err, "Ongoing journey")
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO active_journeys (user_id, active_journey_id) VALUES ($1, $2)`,
		j.UserID, j.ID,
	)
	if err != nil {
		return apperror.FromDB(err, "Ongoing journey")
	}
	return apperror.FromDB(tx.Commit(ctx), "Journey")
}

// GetJourney returns the user's journey with this id. A journey of another
// user is NotFound.
func (r *JourneyAndGoalsRepository) GetJourney(ctx context.Context, userID, id int64) (*Journey, error) {
	j, err := scanJourney(db.Main.QueryRow(ctx,
		journeySelect+` WHERE j.id = $1 AND j.user_id = $2`, id, userID,
	))
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return j, nil
}

// GetActiveJourney returns the user's ongoing journey, or nil if they have none.
func (r *JourneyAndGoalsRepository) GetActiveJourney(ctx context.Context, userID int64) (*Journey, error) {
	j, err := scanJourney(db.Main.QueryRow(ctx,
		journeySelect+` WHERE j.id = (SELECT active_journey_id FROM active_journeys WHERE user_id = $1)`,
		userID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return j, nil
}

// ListJourneys returns all the user's journeys, most recently started first.
func (r *JourneyAndGoalsRepository) ListJourneys(ctx context.Context, userID int64) ([]*Journey, error) {
	rows, err := db.Main.Query(ctx,
		journeySelect+` WHERE j.user_id = $1 ORDER BY j.start_date DESC, j.id DESC`, userID,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	journeys, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Journey, error) {
		return scanJourney(row)
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Journey")
	}
	return journeys, nil
}

// EndJourney saves j's final state, till date and stopping reason and clears
// it as the user's active journey. If j is no longer ongoing (ended by a
// concurrent request) it is a Conflict.
func (r *JourneyAndGoalsRepository) EndJourney(ctx context.Context, j *Journey) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	tag, err := tx.Exec(ctx,
		`UPDATE journeys SET journey_state = $3, till_date = $4, stopping_reason = $5
		 WHERE id = $1 AND user_id = $2 AND journey_state = 'OnGoing'`,
		j.ID, j.UserID, j.JourneyState, j.TillDate, j.StoppingReason,
	)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	if tag.RowsAffected() == 0 {
		return apperror.Conflict("Journey has already ended")
	}

	_, err = tx.Exec(ctx, `DELETE FROM active_journeys WHERE active_journey_id = $1`, j.ID)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	return apperror.FromDB(tx.Commit(ctx), "Journey")
}

// DeleteJourney removes one of the user's ended journeys. An ongoing journey
// is a Conflict.
func (r *JourneyAndGoalsRepository) DeleteJourney(ctx context.Context, userID, id int64) error {
	tag, err := db.Main.Exec(ctx,
		`DELETE FROM journeys WHERE id = $1 AND user_id = $2 AND journey_state <> 'OnGoing'`,
		id, userID,
	)
	if err != nil {
		return apperror.FromDB(err, "Journey")
	}
	if tag.RowsAffected() == 0 {
		return apperror.Conflict("Stop the journey before removing it")
	}
	return nil
}
