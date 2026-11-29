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
	err := db.Main.QueryRow(ctx,
		`INSERT INTO users (name, email, auth_id, role, gender, date_of_birth) VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, created_at`,
		u.Name, u.Email, u.AuthID, u.Role, u.Gender, u.DateOfBirth,
	).Scan(&u.ID, &u.CreatedAt)
	return apperror.FromDB(err, "User")
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	var u User
	err := db.Main.QueryRow(ctx,
		`SELECT id, name, email, auth_id, role, gender, date_of_birth, created_at FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AuthID, &u.Role, &u.Gender, &u.DateOfBirth, &u.CreatedAt)
	if err != nil {
		return nil, apperror.FromDB(err, "User")
	}
	return &u, nil
}

// GetByAuthID finds the user registered for an Auth0 subject. None is NotFound.
func (r *UserRepository) GetByAuthID(ctx context.Context, authID string) (*User, error) {
	var u User
	err := db.Main.QueryRow(ctx,
		`SELECT id, name, email, auth_id, role, gender, date_of_birth, created_at FROM users WHERE auth_id = $1`, authID,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AuthID, &u.Role, &u.Gender, &u.DateOfBirth, &u.CreatedAt)
	if err != nil {
		return nil, apperror.FromDB(err, "User")
	}
	return &u, nil
}

// Update saves u's name, gender and date of birth. An unknown user is NotFound.
func (r *UserRepository) Update(ctx context.Context, u *User) error {
	tag, err := db.Main.Exec(ctx,
		`UPDATE users SET name = $2, gender = $3, date_of_birth = $4 WHERE id = $1`,
		u.ID, u.Name, u.Gender, u.DateOfBirth,
	)
	if err != nil {
		return apperror.FromDB(err, "User")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("User not found")
	}
	return nil
}
