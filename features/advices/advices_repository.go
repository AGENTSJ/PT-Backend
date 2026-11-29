package advices

import (
	"context"

	"github.com/jackc/pgx/v5"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/advices/models"
)

// AdvicesRepository holds all SQL for advices. Every query is scoped to one
// user.
type AdvicesRepository struct{}

// advicesRepository is the one AdvicesRepository the app uses.
var advicesRepository = &AdvicesRepository{}

const adviceColumns = `id, user_id, title, description, conditions, category, status, created_at`

func scanAdvice(row pgx.Row) (*Advice, error) {
	a := &Advice{}
	err := row.Scan(&a.ID, &a.UserID, &a.Title, &a.Description, &a.Conditions, &a.Category, &a.Status, &a.CreatedAt)
	return a, err
}

// CreateAdvice saves a and fills in its ID and CreatedAt.
func (r *AdvicesRepository) CreateAdvice(ctx context.Context, a *Advice) error {
	err := db.Main.QueryRow(ctx,
		`INSERT INTO advices (user_id, title, description, conditions, category, status)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`,
		a.UserID, a.Title, a.Description, a.Conditions, a.Category, a.Status,
	).Scan(&a.ID, &a.CreatedAt)
	return apperror.FromDB(err, "Advice")
}

// ListAdvices returns all userID's advices, newest first.
func (r *AdvicesRepository) ListAdvices(ctx context.Context, userID int64) ([]*Advice, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT `+adviceColumns+` FROM advices WHERE user_id = $1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	advices, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Advice, error) {
		return scanAdvice(row)
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	return advices, nil
}

// UpdateAdviceStatus sets the status of userID's advice and returns it.
func (r *AdvicesRepository) UpdateAdviceStatus(ctx context.Context, userID, id int64, status AdviceStatus) (*Advice, error) {
	a, err := scanAdvice(db.Main.QueryRow(ctx,
		`UPDATE advices SET status = $3 WHERE id = $1 AND user_id = $2 RETURNING `+adviceColumns,
		id, userID, status))
	if err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	return a, nil
}

func (r *AdvicesRepository) DeleteAdvice(ctx context.Context, userID, id int64) error {
	tag, err := db.Main.Exec(ctx, `DELETE FROM advices WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Advice")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Advice not found")
	}
	return nil
}
