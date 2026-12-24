package advices

import (
	"context"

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

func scanAdvice(row db.Row) (*Advice, error) {
	a := &Advice{}
	err := row.Scan(&a.ID, &a.UserID, &a.Title, &a.Description, &a.Conditions, &a.Category, &a.Status, &a.CreatedAt)
	return a, err
}

// CreateAdvice saves a and fills in its ID and CreatedAt.
func (r *AdvicesRepository) CreateAdvice(ctx context.Context, a *Advice) error {
	err := db.Main.QueryRowContext(ctx,
		`INSERT INTO advices (user_id, title, description, conditions, category, status)
		 OUTPUT inserted.id, inserted.created_at
		 VALUES (@p1, @p2, @p3, @p4, @p5, @p6)`,
		a.UserID, a.Title, a.Description, a.Conditions, a.Category, a.Status,
	).Scan(&a.ID, &a.CreatedAt)
	return apperror.FromDB(err, "Advice")
}

// ListAdvices returns all userID's advices, newest first.
func (r *AdvicesRepository) ListAdvices(ctx context.Context, userID int64) ([]*Advice, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT `+adviceColumns+` FROM advices WHERE user_id = @p1 AND active = 1 ORDER BY created_at DESC, id DESC`, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	defer rows.Close()

	advices := []*Advice{}
	for rows.Next() {
		a, err := scanAdvice(rows)
		if err != nil {
			return nil, apperror.FromDB(err, "Advice")
		}
		advices = append(advices, a)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	return advices, nil
}

// UpdateAdviceStatus sets the status of userID's advice and returns it.
func (r *AdvicesRepository) UpdateAdviceStatus(ctx context.Context, userID, id int64, status AdviceStatus) (*Advice, error) {
	a, err := scanAdvice(db.Main.QueryRowContext(ctx,
		`UPDATE advices SET status = @p3, updated_at = SYSUTCDATETIME()
		 OUTPUT inserted.id, inserted.user_id, inserted.title, inserted.description, inserted.conditions,
		        inserted.category, inserted.status, inserted.created_at
		 WHERE id = @p1 AND user_id = @p2 AND active = 1`,
		id, userID, status))
	if err != nil {
		return nil, apperror.FromDB(err, "Advice")
	}
	return a, nil
}

// DeleteAdvice soft-deletes userID's advice (active = 0), so sync can tell
// other devices to drop it.
func (r *AdvicesRepository) DeleteAdvice(ctx context.Context, userID, id int64) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE advices SET active = 0, updated_at = SYSUTCDATETIME()
		 WHERE id = @p1 AND user_id = @p2 AND active = 1`,
		id, userID)
	if err != nil {
		return apperror.FromDB(err, "Advice")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Advice not found")
	}
	return nil
}
