package userphysicalprofile

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/user_physical_profile/models"
)

// UserPhysicalProfileRepository holds all SQL for physical profiles. Every query is
// scoped to one user.
type UserPhysicalProfileRepository struct{}

// userPhysicalProfileRepository is the one UserPhysicalProfileRepository the app uses.
var userPhysicalProfileRepository = &UserPhysicalProfileRepository{}

const physicalProfileColumns = `id, user_id, height, weight, activity_level, created_at`

func scanPhysicalProfile(row pgx.Row) (*UserPhysicalProfile, error) {
	var p UserPhysicalProfile
	err := row.Scan(&p.ID, &p.UserID, &p.Height, &p.Weight, &p.ActivityLevel, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// CreatePhysicalProfile saves p, fills in its ID and CreatedAt, and makes it the
// user's active profile.
func (r *UserPhysicalProfileRepository) CreatePhysicalProfile(ctx context.Context, p *UserPhysicalProfile) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Physical profile")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO user_physical_profiles (user_id, height, weight, activity_level)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		p.UserID, p.Height, p.Weight, p.ActivityLevel,
	).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Physical profile")
	}

	_, err = tx.Exec(ctx,
		`INSERT INTO active_user_physical_profiles (user_id, active_profile_id) VALUES ($1, $2)
		 ON CONFLICT (user_id) DO UPDATE SET active_profile_id = EXCLUDED.active_profile_id`,
		p.UserID, p.ID,
	)
	if err != nil {
		return apperror.FromDB(err, "Physical profile")
	}
	return apperror.FromDB(tx.Commit(ctx), "Physical profile")
}

// GetActivePhysicalProfile returns the user's active profile, or nil if they have none.
func (r *UserPhysicalProfileRepository) GetActivePhysicalProfile(ctx context.Context, userID int64) (*UserPhysicalProfile, error) {
	p, err := scanPhysicalProfile(db.Main.QueryRow(ctx,
		`SELECT `+physicalProfileColumns+` FROM user_physical_profiles
		 WHERE id = (SELECT active_profile_id FROM active_user_physical_profiles WHERE user_id = $1)`,
		userID,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	return p, nil
}

// GetPhysicalProfileBefore returns the user's latest profile created before t, or nil
// if there is none.
func (r *UserPhysicalProfileRepository) GetPhysicalProfileBefore(ctx context.Context, userID int64, t time.Time) (*UserPhysicalProfile, error) {
	p, err := scanPhysicalProfile(db.Main.QueryRow(ctx,
		`SELECT `+physicalProfileColumns+` FROM user_physical_profiles
		 WHERE user_id = $1 AND created_at < $2
		 ORDER BY created_at DESC, id DESC
		 LIMIT 1`,
		userID, t,
	))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	return p, nil
}

// ListPhysicalProfiles returns the user's profile history, newest first.
func (r *UserPhysicalProfileRepository) ListPhysicalProfiles(ctx context.Context, userID int64) ([]*UserPhysicalProfile, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+physicalProfileColumns+` FROM user_physical_profiles
		 WHERE user_id = $1
		 ORDER BY created_at DESC, id DESC`,
		userID,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	profiles, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*UserPhysicalProfile, error) {
		return scanPhysicalProfile(row)
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	return profiles, nil
}
