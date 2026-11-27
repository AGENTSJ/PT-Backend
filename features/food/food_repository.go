package food

import (
	"context"

	"github.com/jackc/pgx/v5"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/food/models"
)

// FoodRepository holds all SQL for the food feature. Each public method is one
// complete storage operation: if it touches several tables it handles the
// transaction itself, so callers never see one.
type FoodRepository struct{}

func NewFoodRepository() *FoodRepository {
	return &FoodRepository{}
}

// Create saves f and its servings atomically and fills in their IDs.
func (r *FoodRepository) Create(ctx context.Context, f *Food) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO foods (name, image_url) VALUES ($1, $2)
		 RETURNING id, active, created_at`,
		f.Name, f.ImageURL,
	).Scan(&f.ID, &f.Active, &f.CreatedAt)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}

	for i := range f.Servings {
		s := &f.Servings[i]
		err := tx.QueryRow(ctx,
			`INSERT INTO food_servings (food_id, servings_name, quantity) VALUES ($1, $2, $3)
			 RETURNING id`,
			f.ID, s.ServingsName, s.Quantity,
		).Scan(&s.ID)
		if err != nil {
			return apperror.FromDB(err, "Food serving")
		}
	}

	return apperror.FromDB(tx.Commit(ctx), "Food")
}

// GetByID returns the food with its servings, or a NotFound AppError.
func (r *FoodRepository) GetByID(ctx context.Context, id int64) (*Food, error) {
	var f Food
	err := db.Main.QueryRow(ctx,
		`SELECT id, name, image_url, active, created_at FROM foods WHERE id = $1`, id,
	).Scan(&f.ID, &f.Name, &f.ImageURL, &f.Active, &f.CreatedAt)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}

	rows, err := db.Main.Query(ctx,
		`SELECT id, servings_name, quantity FROM food_servings WHERE food_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, apperror.FromDB(err, "Food serving")
	}
	f.Servings, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (FoodServing, error) {
		var s FoodServing
		err := row.Scan(&s.ID, &s.ServingsName, &s.Quantity)
		return s, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Food serving")
	}
	return &f, nil
}

// List returns all foods without their servings.
func (r *FoodRepository) List(ctx context.Context) ([]Food, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT id, name, image_url, active, created_at FROM foods ORDER BY name`)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	foods, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Food, error) {
		f := Food{Servings: []FoodServing{}}
		err := row.Scan(&f.ID, &f.Name, &f.ImageURL, &f.Active, &f.CreatedAt)
		return f, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	return foods, nil
}
