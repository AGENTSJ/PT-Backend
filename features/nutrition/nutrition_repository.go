package nutrition

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/nutrition/models"
)

// NutritionRepository holds all SQL for the nutrition feature. Each public
// method is one complete storage operation: if it touches several tables it
// handles the transaction itself, so callers never see one.
type NutritionRepository struct{}

func NewNutritionRepository() *NutritionRepository {
	return &NutritionRepository{}
}

// likeEscaper escapes LIKE wildcards so a search term matches literally.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// CreateFood saves f with its servings and nutrients atomically and fills in
// their IDs.
func (r *NutritionRepository) CreateFood(ctx context.Context, f *Food) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	err = tx.QueryRow(ctx,
		`INSERT INTO foods (user_id, name, image_url) VALUES ($1, $2, $3) RETURNING id, active`,
		f.UserID, f.Name, f.ImageURL,
	).Scan(&f.ID, &f.Active)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}

	// A food has up to ~35 child rows, so send them in one round trip.
	batch := &pgx.Batch{}
	for i := range f.Servings {
		s := &f.Servings[i]
		batch.Queue(
			`INSERT INTO food_servings (food_id, servings_name, in_grams) VALUES ($1, $2, $3) RETURNING id`,
			f.ID, s.ServingsName, s.InGrams,
		).QueryRow(func(row pgx.Row) error { return row.Scan(&s.ID) })
	}
	for i := range f.Macros {
		m := &f.Macros[i]
		batch.Queue(
			`INSERT INTO macro_nutrients (food_id, nutrient, unit, value) VALUES ($1, $2, $3, $4) RETURNING id`,
			f.ID, m.Nutrient, m.Unit, m.Value,
		).QueryRow(func(row pgx.Row) error { return row.Scan(&m.ID) })
	}
	for i := range f.Micros {
		m := &f.Micros[i]
		batch.Queue(
			`INSERT INTO micro_nutrients (food_id, nutrient, unit, value) VALUES ($1, $2, $3, $4) RETURNING id`,
			f.ID, m.Nutrient, m.Unit, m.Value,
		).QueryRow(func(row pgx.Row) error { return row.Scan(&m.ID) })
	}
	if err := tx.SendBatch(ctx, batch).Close(); err != nil {
		return apperror.FromDB(err, "Food")
	}

	return apperror.FromDB(tx.Commit(ctx), "Food")
}

// GetFoodByID returns userID's food with its servings and nutrients, active
// or not. Another user's food is NotFound.
func (r *NutritionRepository) GetFoodByID(ctx context.Context, userID, id int64) (*Food, error) {
	foods, err := r.foodsByIDs(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	f, ok := foods[id]
	if !ok || f.UserID != userID {
		return nil, apperror.NotFound("Food not found")
	}
	return f, nil
}

// GetFoodByServingID returns userID's food that servingID belongs to.
func (r *NutritionRepository) GetFoodByServingID(ctx context.Context, userID, servingID int64) (*Food, error) {
	var foodID int64
	err := db.Main.QueryRow(ctx,
		`SELECT s.food_id FROM food_servings s
		 JOIN foods f ON f.id = s.food_id
		 WHERE s.id = $1 AND f.user_id = $2`,
		servingID, userID,
	).Scan(&foodID)
	if err != nil {
		return nil, apperror.FromDB(err, "Food serving")
	}
	return r.GetFoodByID(ctx, userID, foodID)
}

// ListFoods returns userID's active foods, sorted by name. With a search term
// it returns at most 50 matching foods, best first: names starting with the
// term, then names with a word starting with it, then names containing it.
func (r *NutritionRepository) ListFoods(ctx context.Context, userID int64, search string) ([]*Food, error) {
	var rows pgx.Rows
	var err error
	if search == "" {
		rows, err = db.Main.Query(ctx,
			`SELECT id, user_id, name, image_url, active FROM foods
			 WHERE user_id = $1 AND active
			 ORDER BY name`,
			userID)
	} else {
		rows, err = db.Main.Query(ctx,
			`SELECT id, user_id, name, image_url, active FROM foods
			 WHERE user_id = $1 AND active AND lower(name) LIKE '%' || $2 || '%'
			 ORDER BY CASE
			              WHEN lower(name) LIKE $2 || '%' THEN 0
			              WHEN ' ' || lower(name) LIKE '% ' || $2 || '%' THEN 1
			              ELSE 2
			          END,
			          name
			 LIMIT 50`,
			userID, likeEscaper.Replace(strings.ToLower(search)))
	}
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	foods, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Food, error) {
		f := &Food{}
		err := row.Scan(&f.ID, &f.UserID, &f.Name, &f.ImageURL, &f.Active)
		return f, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}

	if err := r.fillFoodDetails(ctx, foods); err != nil {
		return nil, err
	}
	return foods, nil
}

// SuggestFoods returns the active foods userID logged in mealCode meals
// between from and to (inclusive), most recently eaten first.
func (r *NutritionRepository) SuggestFoods(ctx context.Context, userID int64, mealCode MealCode, from, to time.Time) ([]*Food, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT s.food_id
		 FROM logged_foods lf
		 JOIN meals m         ON m.id = lf.meal_id
		 JOIN days d          ON d.id = m.day_id
		 JOIN food_servings s ON s.id = lf.serving_id
		 JOIN foods f         ON f.id = s.food_id
		 WHERE d.user_id = $1 AND m.meal_code = $2 AND d.date_time BETWEEN $3 AND $4 AND f.active
		 GROUP BY s.food_id
		 ORDER BY max(d.date_time) DESC, max(lf.id) DESC`,
		userID, mealCode, from, to)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}

	byID, err := r.foodsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	foods := make([]*Food, 0, len(ids))
	for _, id := range ids {
		foods = append(foods, byID[id])
	}
	return foods, nil
}

// DeactivateFood soft-deletes a food: it leaves the catalog but stays on the
// days it was logged.
func (r *NutritionRepository) DeactivateFood(ctx context.Context, userID, id int64) error {
	tag, err := db.Main.Exec(ctx,
		`UPDATE foods SET active = FALSE WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Food not found")
	}
	return nil
}

// ListDays returns userID's stored days between from and to (inclusive),
// oldest first, each with its meals and logged foods. Dates with no stored day
// are left out.
func (r *NutritionRepository) ListDays(ctx context.Context, userID int64, from, to time.Time) ([]*Day, error) {
	rows, err := db.Main.Query(ctx,
		`SELECT id, user_id, date_time FROM days
		 WHERE user_id = $1 AND date_time BETWEEN $2 AND $3
		 ORDER BY date_time`,
		userID, from, to)
	if err != nil {
		return nil, apperror.FromDB(err, "Day")
	}
	days, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Day, error) {
		d := &Day{Meals: []*Meal{}}
		err := row.Scan(&d.ID, &d.UserID, &d.DateTime)
		return d, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Day")
	}
	if len(days) == 0 {
		return days, nil
	}

	dayByID := make(map[int64]*Day, len(days))
	dayIDs := make([]int64, 0, len(days))
	for _, d := range days {
		dayByID[d.ID] = d
		dayIDs = append(dayIDs, d.ID)
	}

	rows, err = db.Main.Query(ctx,
		`SELECT day_id, id, meal_code, sort_order FROM meals WHERE day_id = ANY($1) ORDER BY sort_order`,
		dayIDs)
	if err != nil {
		return nil, apperror.FromDB(err, "Meal")
	}
	mealByID := make(map[int64]*Meal, len(days)*len(DayMealCodes))
	var dayID int64
	var m Meal
	_, err = pgx.ForEachRow(rows, []any{&dayID, &m.ID, &m.MealCode, &m.Order}, func() error {
		meal := &Meal{ID: m.ID, MealCode: m.MealCode, Order: m.Order, LoggedFoods: []LoggedFood{}}
		dayByID[dayID].Meals = append(dayByID[dayID].Meals, meal)
		mealByID[meal.ID] = meal
		return nil
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Meal")
	}

	// lf.Food.ID is set here; the rest of each food is loaded below.
	rows, err = db.Main.Query(ctx,
		`SELECT lf.meal_id, lf.id, lf.quantity, s.id, s.servings_name, s.in_grams, s.food_id
		 FROM logged_foods lf
		 JOIN meals m         ON m.id = lf.meal_id
		 JOIN food_servings s ON s.id = lf.serving_id
		 WHERE m.day_id = ANY($1)
		 ORDER BY lf.id`,
		dayIDs)
	if err != nil {
		return nil, apperror.FromDB(err, "Logged food")
	}
	var mealIDs []int64 // mealIDs[i] is the meal of logged[i]
	var logged []LoggedFood
	var foodIDs []int64
	seenFood := make(map[int64]bool)
	var mealID int64
	var lf LoggedFood
	_, err = pgx.ForEachRow(rows,
		[]any{&mealID, &lf.ID, &lf.Quantity, &lf.Serving.ID, &lf.Serving.ServingsName, &lf.Serving.InGrams, &lf.Food.ID},
		func() error {
			mealIDs = append(mealIDs, mealID)
			logged = append(logged, lf)
			if !seenFood[lf.Food.ID] {
				seenFood[lf.Food.ID] = true
				foodIDs = append(foodIDs, lf.Food.ID)
			}
			return nil
		})
	if err != nil {
		return nil, apperror.FromDB(err, "Logged food")
	}

	foods, err := r.foodsByIDs(ctx, foodIDs)
	if err != nil {
		return nil, err
	}
	for i := range logged {
		logged[i].Food = *foods[logged[i].Food.ID]
		meal := mealByID[mealIDs[i]]
		meal.LoggedFoods = append(meal.LoggedFoods, logged[i])
	}
	return days, nil
}

// AddLoggedFood saves lf in the mealCode meal of day.UserID's day.DateTime and
// fills in lf.ID. If that day isn't stored yet, day and day.Meals are created
// first in the same transaction, and their IDs are filled in.
func (r *NutritionRepository) AddLoggedFood(ctx context.Context, day *Day, mealCode MealCode, lf *LoggedFood) error {
	tx, err := db.Main.Begin(ctx)
	if err != nil {
		return apperror.FromDB(err, "Day")
	}
	defer tx.Rollback(ctx) // undoes everything below unless Commit runs

	// DO NOTHING returns no row when the day already exists.
	err = tx.QueryRow(ctx,
		`INSERT INTO days (user_id, date_time) VALUES ($1, $2)
		 ON CONFLICT (user_id, date_time) DO NOTHING
		 RETURNING id`,
		day.UserID, day.DateTime,
	).Scan(&day.ID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		err = tx.QueryRow(ctx,
			`SELECT id FROM days WHERE user_id = $1 AND date_time = $2`,
			day.UserID, day.DateTime,
		).Scan(&day.ID)
		if err != nil {
			return apperror.FromDB(err, "Day")
		}
	case err != nil:
		return apperror.FromDB(err, "Day")
	default:
		batch := &pgx.Batch{}
		for _, m := range day.Meals {
			batch.Queue(
				`INSERT INTO meals (day_id, meal_code, sort_order) VALUES ($1, $2, $3) RETURNING id`,
				day.ID, m.MealCode, m.Order,
			).QueryRow(func(row pgx.Row) error { return row.Scan(&m.ID) })
		}
		if err := tx.SendBatch(ctx, batch).Close(); err != nil {
			return apperror.FromDB(err, "Meal")
		}
	}

	// No row means the day has no such meal.
	err = tx.QueryRow(ctx,
		`INSERT INTO logged_foods (meal_id, serving_id, quantity)
		 SELECT id, $3, $4 FROM meals WHERE day_id = $1 AND meal_code = $2
		 RETURNING id`,
		day.ID, mealCode, lf.Serving.ID, lf.Quantity,
	).Scan(&lf.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return apperror.NotFound("Meal not found")
	}
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}

	return apperror.FromDB(tx.Commit(ctx), "Logged food")
}

// UpdateLoggedFood changes the serving and quantity of userID's logged food
// lf.ID.
func (r *NutritionRepository) UpdateLoggedFood(ctx context.Context, userID int64, lf *LoggedFood) error {
	tag, err := db.Main.Exec(ctx,
		`UPDATE logged_foods lf SET serving_id = $2, quantity = $3
		 FROM meals m JOIN days d ON d.id = m.day_id
		 WHERE lf.id = $1 AND m.id = lf.meal_id AND d.user_id = $4`,
		lf.ID, lf.Serving.ID, lf.Quantity, userID)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Logged food not found")
	}
	return nil
}

// DeleteLoggedFood removes userID's logged food id. Its day stays stored.
func (r *NutritionRepository) DeleteLoggedFood(ctx context.Context, userID, id int64) error {
	tag, err := db.Main.Exec(ctx,
		`DELETE FROM logged_foods lf
		 USING meals m, days d
		 WHERE lf.id = $1 AND m.id = lf.meal_id AND d.id = m.day_id AND d.user_id = $2`,
		id, userID)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	if tag.RowsAffected() == 0 {
		return apperror.NotFound("Logged food not found")
	}
	return nil
}

// foodsByIDs loads the given foods with their servings and nutrients, keyed
// by ID. IDs that don't exist are missing from the map. It doesn't check the
// owner: callers pass IDs they already scoped to a user, or check UserID.
func (r *NutritionRepository) foodsByIDs(ctx context.Context, ids []int64) (map[int64]*Food, error) {
	byID := make(map[int64]*Food, len(ids))
	if len(ids) == 0 {
		return byID, nil
	}

	rows, err := db.Main.Query(ctx,
		`SELECT id, user_id, name, image_url, active FROM foods WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	foods, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (*Food, error) {
		f := &Food{}
		err := row.Scan(&f.ID, &f.UserID, &f.Name, &f.ImageURL, &f.Active)
		return f, err
	})
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}

	if err := r.fillFoodDetails(ctx, foods); err != nil {
		return nil, err
	}
	for _, f := range foods {
		byID[f.ID] = f
	}
	return byID, nil
}

// fillFoodDetails loads the servings, macros and micros of foods, with one
// query each however many foods there are.
func (r *NutritionRepository) fillFoodDetails(ctx context.Context, foods []*Food) error {
	if len(foods) == 0 {
		return nil
	}
	byID := make(map[int64]*Food, len(foods))
	ids := make([]int64, 0, len(foods))
	for _, f := range foods {
		f.Servings = []FoodServing{}
		f.Macros = []MacroNutrients{}
		f.Micros = []MicroNutrients{}
		byID[f.ID] = f
		ids = append(ids, f.ID)
	}

	var foodID int64

	rows, err := db.Main.Query(ctx,
		`SELECT food_id, id, servings_name, in_grams FROM food_servings WHERE food_id = ANY($1) ORDER BY id`,
		ids)
	if err != nil {
		return apperror.FromDB(err, "Food serving")
	}
	var s FoodServing
	_, err = pgx.ForEachRow(rows, []any{&foodID, &s.ID, &s.ServingsName, &s.InGrams}, func() error {
		byID[foodID].Servings = append(byID[foodID].Servings, s)
		return nil
	})
	if err != nil {
		return apperror.FromDB(err, "Food serving")
	}

	rows, err = db.Main.Query(ctx,
		`SELECT food_id, id, nutrient, unit, value FROM macro_nutrients WHERE food_id = ANY($1) ORDER BY id`,
		ids)
	if err != nil {
		return apperror.FromDB(err, "Macro nutrient")
	}
	var macro MacroNutrients
	_, err = pgx.ForEachRow(rows, []any{&foodID, &macro.ID, &macro.Nutrient, &macro.Unit, &macro.Value}, func() error {
		byID[foodID].Macros = append(byID[foodID].Macros, macro)
		return nil
	})
	if err != nil {
		return apperror.FromDB(err, "Macro nutrient")
	}

	rows, err = db.Main.Query(ctx,
		`SELECT food_id, id, nutrient, unit, value FROM micro_nutrients WHERE food_id = ANY($1) ORDER BY id`,
		ids)
	if err != nil {
		return apperror.FromDB(err, "Micro nutrient")
	}
	var micro MicroNutrients
	_, err = pgx.ForEachRow(rows, []any{&foodID, &micro.ID, &micro.Nutrient, &micro.Unit, &micro.Value}, func() error {
		byID[foodID].Micros = append(byID[foodID].Micros, micro)
		return nil
	})
	if err != nil {
		return apperror.FromDB(err, "Micro nutrient")
	}
	return nil
}
