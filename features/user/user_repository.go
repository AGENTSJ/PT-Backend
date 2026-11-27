package user

import (
	"context"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/user/models"
)

// UserRepository holds all SQL for the user feature.
type UserRepository struct{}

func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// Create saves u and fills in its ID. A taken email or auth ID is a Conflict.
func (r *UserRepository) Create(ctx context.Context, u *User) error {
	err := db.Main.QueryRow(ctx,
		`INSERT INTO users (name, email, auth_id, role) VALUES ($1, $2, $3, $4) RETURNING id`,
		u.Name, u.Email, u.AuthID, u.Role,
	).Scan(&u.ID)
	return apperror.FromDB(err, "User")
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
	var u User
	err := db.Main.QueryRow(ctx,
		`SELECT id, name, email, auth_id, role FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Name, &u.Email, &u.AuthID, &u.Role)
	if err != nil {
		return nil, apperror.FromDB(err, "User")
	}
	return &u, nil
}
