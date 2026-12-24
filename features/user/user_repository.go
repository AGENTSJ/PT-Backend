package user

import (
	"context"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/user/models"
)

// UserRepository holds all SQL for the user feature.
type UserRepository struct{}

// userRepository is the one UserRepository the app uses.
var userRepository = &UserRepository{}

// Create saves u and fills in its ID and CreatedAt. A taken email or auth ID
// is a Conflict.
func (r *UserRepository) Create(ctx context.Context, u *User) error {
	err := db.Main.QueryRowContext(ctx,
		`INSERT INTO users (name, email, auth_id, role, gender, date_of_birth)
		 OUTPUT inserted.id, inserted.created_at
		 VALUES (@p1, @p2, @p3, @p4, @p5, @p6)`,
		u.Name, u.Email, u.AuthID, u.Role, u.Gender, u.DateOfBirth,
	).Scan(&u.ID, &u.CreatedAt)
	return apperror.FromDB(err, "User")
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	var u User
	err := db.Main.QueryRowContext(ctx,
		`SELECT id, name, email, auth_id, role, gender, date_of_birth, created_at FROM users WHERE id = @p1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AuthID, &u.Role, &u.Gender, &u.DateOfBirth, &u.CreatedAt)
	if err != nil {
		return nil, apperror.FromDB(err, "User")
	}
	return &u, nil
}

// GetByAuthID finds the user registered for an Auth0 subject. None is NotFound.
func (r *UserRepository) GetByAuthID(ctx context.Context, authID string) (*User, error) {
	var u User
	err := db.Main.QueryRowContext(ctx,
		`SELECT id, name, email, auth_id, role, gender, date_of_birth, created_at FROM users WHERE auth_id = @p1`, authID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AuthID, &u.Role, &u.Gender, &u.DateOfBirth, &u.CreatedAt)
	if err != nil {
		return nil, apperror.FromDB(err, "User")
	}
	return &u, nil
}

// Update saves u's name, gender and date of birth. An unknown user is NotFound.
func (r *UserRepository) Update(ctx context.Context, u *User) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE users SET name = @p2, gender = @p3, date_of_birth = @p4, updated_at = SYSUTCDATETIME() WHERE id = @p1`,
		u.ID, u.Name, u.Gender, u.DateOfBirth,
	)
	if err != nil {
		return apperror.FromDB(err, "User")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("User not found")
	}
	return nil
}
