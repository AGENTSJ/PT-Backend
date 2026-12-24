package userphysicalprofile

import (
	"context"
	"database/sql"
	"errors"
	"time"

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

func scanPhysicalProfile(row db.Row) (*UserPhysicalProfile, error) {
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
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Physical profile")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`INSERT INTO user_physical_profiles (user_id, height, weight, activity_level)
		 OUTPUT inserted.id, inserted.created_at
		 VALUES (@p1, @p2, @p3, @p4)`,
		p.UserID, p.Height, p.Weight, p.ActivityLevel,
	).Scan(&p.ID, &p.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Physical profile")
	}

	_, err = tx.ExecContext(ctx,
		`MERGE active_user_physical_profiles WITH (HOLDLOCK) AS t
		 USING (VALUES (@p1, @p2)) AS s (user_id, active_profile_id) ON t.user_id = s.user_id
		 WHEN MATCHED THEN UPDATE SET active_profile_id = s.active_profile_id, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, active_profile_id) VALUES (s.user_id, s.active_profile_id);`,
		p.UserID, p.ID,
	)
	if err != nil {
		return apperror.FromDB(err, "Physical profile")
	}
	return apperror.FromDB(tx.Commit(), "Physical profile")
}

// GetActivePhysicalProfile returns the user's active profile, or nil if they have none.
func (r *UserPhysicalProfileRepository) GetActivePhysicalProfile(ctx context.Context, userID int64) (*UserPhysicalProfile, error) {
	p, err := scanPhysicalProfile(db.Main.QueryRowContext(ctx,
		`SELECT `+physicalProfileColumns+` FROM user_physical_profiles
		 WHERE id = (SELECT active_profile_id FROM active_user_physical_profiles WHERE user_id = @p1)`,
		userID,
	))
	if errors.Is(err, sql.ErrNoRows) {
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
	p, err := scanPhysicalProfile(db.Main.QueryRowContext(ctx,
		`SELECT TOP 1 `+physicalProfileColumns+` FROM user_physical_profiles
		 WHERE user_id = @p1 AND created_at < @p2
		 ORDER BY created_at DESC, id DESC`,
		userID, t,
	))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	return p, nil
}

// ListPhysicalProfiles returns the user's profile history, newest first.
func (r *UserPhysicalProfileRepository) ListPhysicalProfiles(ctx context.Context, userID int64) ([]*UserPhysicalProfile, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+physicalProfileColumns+` FROM user_physical_profiles
		 WHERE user_id = @p1
		 ORDER BY created_at DESC, id DESC`,
		userID,
	)
	if err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	defer rows.Close()

	profiles := []*UserPhysicalProfile{}
	for rows.Next() {
		p, err := scanPhysicalProfile(rows)
		if err != nil {
			return nil, apperror.FromDB(err, "Physical profile")
		}
		profiles = append(profiles, p)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Physical profile")
	}
	return profiles, nil
}
