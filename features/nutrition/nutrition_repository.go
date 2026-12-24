package nutrition

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/nutrition/models"
)

// NutritionRepository holds all SQL for the nutrition feature. Each public
// method is one complete storage operation: if it touches several tables it
// handles the transaction itself, so callers never see one.
type NutritionRepository struct{}

// nutritionRepository is the one NutritionRepository the app uses.
var nutritionRepository = &NutritionRepository{}

// likeEscaper escapes LIKE wildcards so a search term matches literally. The
// queries use ESCAPE '\'. "[" is a wildcard in SQL Server too.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`, `[`, `\[`)

// CreateFood saves f with its servings and nutrients atomically and fills in
// their IDs.
func (r *NutritionRepository) CreateFood(ctx context.Context, f *Food) error {
	// A food has up to ~35 child rows, so each child table gets one INSERT
	// that reads its rows from a JSON array.
	type servingRow struct {
		Name    string
		InGrams float64
	}
	type nutrientRow struct {
		Nutrient string
		Unit     string
		Value    float64
	}
	servings := make([]servingRow, len(f.Servings))
	for i, s := range f.Servings {
		servings[i] = servingRow{Name: s.ServingsName, InGrams: s.InGrams}
	}
	macros := make([]nutrientRow, len(f.Macros))
	for i, m := range f.Macros {
		macros[i] = nutrientRow{Nutrient: string(m.Nutrient), Unit: m.Unit, Value: m.Value}
	}
	micros := make([]nutrientRow, len(f.Micros))
	for i, m := range f.Micros {
		micros[i] = nutrientRow{Nutrient: string(m.Nutrient), Unit: string(m.Unit), Value: m.Value}
	}
	servingsJSON, err := json.Marshal(servings)
	if err != nil {
		return apperror.Internal(err)
	}
	macrosJSON, err := json.Marshal(macros)
	if err != nil {
		return apperror.Internal(err)
	}
	microsJSON, err := json.Marshal(micros)
	if err != nil {
		return apperror.Internal(err)
	}

	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	err = tx.QueryRowContext(ctx,
		`INSERT INTO foods (user_id, name, image_url) OUTPUT inserted.id, inserted.active VALUES (@p1, @p2, @p3)`,
		f.UserID, f.Name, f.ImageURL,
	).Scan(&f.ID, &f.Active)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}

	// NVARCHAR(MAX) in the WITH clauses so a too-long value fails the INSERT
	// instead of being cut short by OPENJSON.
	servingIDs, err := insertReturningIDs(ctx, tx,
		`INSERT INTO food_servings (food_id, servings_name, in_grams)
		 OUTPUT inserted.id, inserted.servings_name
		 SELECT @p1, name, in_grams FROM OPENJSON(@p2) WITH (name NVARCHAR(MAX) '$.Name', in_grams FLOAT '$.InGrams')`,
		f.ID, string(servingsJSON))
	if err != nil {
		return apperror.FromDB(err, "Food serving")
	}
	for i := range f.Servings {
		f.Servings[i].ID = servingIDs[f.Servings[i].ServingsName]
	}

	macroIDs, err := insertReturningIDs(ctx, tx,
		`INSERT INTO macro_nutrients (food_id, nutrient, unit, value)
		 OUTPUT inserted.id, inserted.nutrient
		 SELECT @p1, nutrient, unit, value
		 FROM OPENJSON(@p2) WITH (nutrient NVARCHAR(MAX) '$.Nutrient', unit NVARCHAR(MAX) '$.Unit', value FLOAT '$.Value')`,
		f.ID, string(macrosJSON))
	if err != nil {
		return apperror.FromDB(err, "Macro nutrient")
	}
	for i := range f.Macros {
		f.Macros[i].ID = macroIDs[string(f.Macros[i].Nutrient)]
	}

	microIDs, err := insertReturningIDs(ctx, tx,
		`INSERT INTO micro_nutrients (food_id, nutrient, unit, value)
		 OUTPUT inserted.id, inserted.nutrient
		 SELECT @p1, nutrient, unit, value
		 FROM OPENJSON(@p2) WITH (nutrient NVARCHAR(MAX) '$.Nutrient', unit NVARCHAR(MAX) '$.Unit', value FLOAT '$.Value')`,
		f.ID, string(microsJSON))
	if err != nil {
		return apperror.FromDB(err, "Micro nutrient")
	}
	for i := range f.Micros {
		f.Micros[i].ID = microIDs[string(f.Micros[i].Nutrient)]
	}

	return apperror.FromDB(tx.Commit(), "Food")
}

// insertReturningIDs runs a multi-row INSERT that has
// OUTPUT inserted.id, inserted.<key>, and returns the new IDs by key. OUTPUT
// rows come in no set order, so a column that is unique within the insert is
// what ties each new ID back to its row.
func insertReturningIDs(ctx context.Context, tx *sql.Tx, query string, args ...any) (map[string]int64, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := make(map[string]int64)
	for rows.Next() {
		var id int64
		var key string
		if err := rows.Scan(&id, &key); err != nil {
			return nil, err
		}
		ids[key] = id
	}
	return ids, rows.Err()
}

// GetFoodByID returns a default food or userID's custom food, with its
// servings and nutrients, active or not. Another user's food is NotFound.
func (r *NutritionRepository) GetFoodByID(ctx context.Context, userID, id int64) (*Food, error) {
	foods, err := r.foodsByIDs(ctx, []int64{id})
	if err != nil {
		return nil, err
	}
	f, ok := foods[id]
	if !ok || (f.UserID != nil && *f.UserID != userID) {
		return nil, apperror.NotFound("Food not found")
	}
	return f, nil
}

// GetFoodByServingID returns the default or userID's custom food that
// servingID belongs to.
func (r *NutritionRepository) GetFoodByServingID(ctx context.Context, userID, servingID int64) (*Food, error) {
	var foodID int64
	err := db.Main.QueryRowContext(ctx,
		`SELECT s.food_id FROM food_servings s
		 JOIN foods f ON f.id = s.food_id
		 WHERE s.id = @p1 AND (f.user_id = @p2 OR f.user_id IS NULL)`,
		servingID, userID,
	).Scan(&foodID)
	if err != nil {
		return nil, apperror.FromDB(err, "Food serving")
	}
	return r.GetFoodByID(ctx, userID, foodID)
}

// CountFoods returns how many foods ListFoods matches for userID, search and
// myFoodsOnly.
func (r *NutritionRepository) CountFoods(ctx context.Context, userID int64, search string, myFoodsOnly bool) (int, error) {
	var total int
	err := db.Main.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM foods
		 WHERE (user_id = @p1 OR (user_id IS NULL AND @p3 = 0)) AND active = 1
		   AND name LIKE N'%' + @p2 + N'%' ESCAPE N'\'`,
		userID, likeEscaper.Replace(search), myFoodsOnly).Scan(&total)
	if err != nil {
		return 0, apperror.FromDB(err, "Food")
	}
	return total, nil
}

// ListFoods returns userID's active custom foods, plus the active default
// foods unless myFoodsOnly, whose name contains search ("" matches all),
// skipping offset and returning at most limit. Best matches come first:
// names starting with search, then names with a word starting with it, then
// the rest; ties (and every food when search is "") are sorted by name.
// Matching ignores case (the database collation is case-insensitive).
func (r *NutritionRepository) ListFoods(ctx context.Context, userID int64, search string, myFoodsOnly bool, offset, limit int) ([]*Food, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT id, user_id, name, image_url, active FROM foods
		 WHERE (user_id = @p1 OR (user_id IS NULL AND @p3 = 0)) AND active = 1
		   AND name LIKE N'%' + @p2 + N'%' ESCAPE N'\'
		 ORDER BY CASE
		              WHEN name LIKE @p2 + N'%' ESCAPE N'\' THEN 0
		              WHEN N' ' + name LIKE N'% ' + @p2 + N'%' ESCAPE N'\' THEN 1
		              ELSE 2
		          END,
		          name, id
		 OFFSET @p4 ROWS FETCH NEXT @p5 ROWS ONLY`,
		userID, likeEscaper.Replace(search), myFoodsOnly, offset, limit)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	defer rows.Close()

	foods := []*Food{}
	for rows.Next() {
		f := &Food{}
		if err := rows.Scan(&f.ID, &f.UserID, &f.Name, &f.ImageURL, &f.Active); err != nil {
			return nil, apperror.FromDB(err, "Food")
		}
		foods = append(foods, f)
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Food")
	}

	if err := r.fillFoodDetails(ctx, foods); err != nil {
		return nil, err
	}
	return foods, nil
}

// CountSuggestedFoods returns how many foods SuggestFoods matches.
func (r *NutritionRepository) CountSuggestedFoods(ctx context.Context, userID int64, mealCode MealCode, from, to time.Time) (int, error) {
	var total int
	err := db.Main.QueryRowContext(ctx,
		`SELECT COUNT(DISTINCT s.food_id)
		 FROM logged_foods lf
		 JOIN meals m         ON m.id = lf.meal_id
		 JOIN days d          ON d.id = m.day_id
		 JOIN food_servings s ON s.id = lf.serving_id
		 JOIN foods f         ON f.id = s.food_id
		 WHERE d.user_id = @p1 AND m.meal_code = @p2
		   AND d.date_time BETWEEN CAST(@p3 AS DATE) AND CAST(@p4 AS DATE) AND f.active = 1`,
		userID, mealCode, from, to).Scan(&total)
	if err != nil {
		return 0, apperror.FromDB(err, "Food")
	}
	return total, nil
}

// SuggestFoods returns the active foods userID logged in mealCode meals
// between from and to (inclusive), most recently eaten first, each with the
// serving and quantity of its latest log in that range. It skips offset
// foods and returns at most limit.
func (r *NutritionRepository) SuggestFoods(ctx context.Context, userID int64, mealCode MealCode, from, to time.Time, offset, limit int) ([]*FoodSuggestion, error) {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT food_id, serving_id, servings_name, in_grams, quantity
		 FROM (
		     SELECT s.food_id, s.id AS serving_id, s.servings_name, s.in_grams, lf.quantity,
		            d.date_time, lf.id AS logged_food_id,
		            ROW_NUMBER() OVER (PARTITION BY s.food_id ORDER BY d.date_time DESC, lf.id DESC) AS rn
		     FROM logged_foods lf
		     JOIN meals m         ON m.id = lf.meal_id
		     JOIN days d          ON d.id = m.day_id
		     JOIN food_servings s ON s.id = lf.serving_id
		     JOIN foods f         ON f.id = s.food_id
		     WHERE d.user_id = @p1 AND m.meal_code = @p2
		       AND d.date_time BETWEEN CAST(@p3 AS DATE) AND CAST(@p4 AS DATE) AND f.active = 1
		 ) latest
		 WHERE rn = 1
		 ORDER BY date_time DESC, logged_food_id DESC
		 OFFSET @p5 ROWS FETCH NEXT @p6 ROWS ONLY`,
		userID, mealCode, from, to, offset, limit)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	defer rows.Close()

	ids := []int64{}
	suggestions := []*FoodSuggestion{}
	for rows.Next() {
		var foodID int64
		var quantity float64
		serving := &FoodServing{}
		if err := rows.Scan(&foodID, &serving.ID, &serving.ServingsName, &serving.InGrams, &quantity); err != nil {
			return nil, apperror.FromDB(err, "Food")
		}
		ids = append(ids, foodID)
		suggestions = append(suggestions, &FoodSuggestion{LastServing: serving, LastQuantity: &quantity})
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Food")
	}

	byID, err := r.foodsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	for i, id := range ids {
		suggestions[i].Food = *byID[id]
	}
	return suggestions, nil
}

// DeactivateFood soft-deletes userID's custom food: it leaves the catalog but
// stays on the days it was logged. Default foods are NotFound here.
func (r *NutritionRepository) DeactivateFood(ctx context.Context, userID, id int64) error {
	res, err := db.Main.ExecContext(ctx,
		`UPDATE foods SET active = 0, updated_at = SYSUTCDATETIME() WHERE id = @p1 AND user_id = @p2`, id, userID)
	if err != nil {
		return apperror.FromDB(err, "Food")
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return apperror.NotFound("Food not found")
	}
	return nil
}

// ListDays returns userID's stored days between from and to (inclusive),
// oldest first, each with its meals and logged foods. Dates with no stored day
// are left out.
func (r *NutritionRepository) ListDays(ctx context.Context, userID int64, from, to time.Time) ([]*Day, error) {
	// One row per logged food. A meal with nothing logged comes back once with
	// NULL logged-food columns. Meals is an inner join because a day is always
	// stored together with its meals (see AddLoggedFood).
	rows, err := db.Main.QueryContext(ctx,
		`SELECT d.id, d.date_time, m.id, m.meal_code, m.sort_order,
		        lf.id, lf.quantity, s.id, s.servings_name, s.in_grams,
		        f.id, f.user_id, f.name, f.image_url, f.active
		 FROM days d
		 JOIN meals m              ON m.day_id = d.id
		 LEFT JOIN logged_foods lf ON lf.meal_id = m.id
		 LEFT JOIN food_servings s ON s.id = lf.serving_id
		 LEFT JOIN foods f         ON f.id = s.food_id
		 WHERE d.user_id = @p1 AND d.date_time BETWEEN CAST(@p2 AS DATE) AND CAST(@p3 AS DATE)
		 ORDER BY d.date_time, m.sort_order, m.id, lf.id`,
		userID, from, to)
	if err != nil {
		return nil, apperror.FromDB(err, "Day")
	}
	defer rows.Close()

	days := []*Day{}
	var foods []*Food // distinct foods, in first-logged order
	foodByID := make(map[int64]*Food)
	for rows.Next() {
		var dayID, mealID, mealOrder int64
		var dateTime time.Time
		var mealCode MealCode
		var lfID, servingID, foodID, foodUserID *int64
		var quantity, inGrams *float64
		var servingName, foodName, imageURL *string
		var foodActive *bool
		err := rows.Scan(&dayID, &dateTime, &mealID, &mealCode, &mealOrder,
			&lfID, &quantity, &servingID, &servingName, &inGrams,
			&foodID, &foodUserID, &foodName, &imageURL, &foodActive)
		if err != nil {
			return nil, apperror.FromDB(err, "Day")
		}

		// Rows are sorted by day then meal, so a new ID means a new day or meal.
		if len(days) == 0 || days[len(days)-1].ID != dayID {
			days = append(days, &Day{ID: dayID, UserID: userID, DateTime: dateTime, Meals: []*Meal{}})
		}
		day := days[len(days)-1]
		if len(day.Meals) == 0 || day.Meals[len(day.Meals)-1].ID != mealID {
			day.Meals = append(day.Meals, &Meal{ID: mealID, MealCode: mealCode, Order: mealOrder, LoggedFoods: []LoggedFood{}})
		}
		if lfID == nil {
			continue // meal with nothing logged
		}
		meal := day.Meals[len(day.Meals)-1]

		if foodByID[*foodID] == nil {
			f := &Food{ID: *foodID, UserID: foodUserID, Name: *foodName, ImageURL: imageURL, Active: *foodActive}
			foodByID[f.ID] = f
			foods = append(foods, f)
		}
		// Only Food.ID for now; the full food is copied in below.
		meal.LoggedFoods = append(meal.LoggedFoods, LoggedFood{
			ID:       *lfID,
			Quantity: *quantity,
			Serving:  FoodServing{ID: *servingID, ServingsName: *servingName, InGrams: *inGrams},
			Food:     Food{ID: *foodID},
		})
	}
	if err := rows.Err(); err != nil {
		return nil, apperror.FromDB(err, "Day")
	}

	// Servings, macros and micros are lists per food; joining them above would
	// multiply the rows, so they are loaded once per distinct food instead.
	if err := r.fillFoodDetails(ctx, foods); err != nil {
		return nil, err
	}
	for _, d := range days {
		for _, m := range d.Meals {
			for i := range m.LoggedFoods {
				m.LoggedFoods[i].Food = *foodByID[m.LoggedFoods[i].Food.ID]
			}
		}
	}
	return days, nil
}

// AddLoggedFood saves lf in the mealCode meal of day.UserID's day.DateTime and
// fills in lf.ID. If that day isn't stored yet, day and day.Meals are created
// first in the same transaction, and their IDs are filled in. An existing
// day's updated_at is bumped, so sync sends the day again.
func (r *NutritionRepository) AddLoggedFood(ctx context.Context, day *Day, mealCode MealCode, lf *LoggedFood) error {
	type mealRow struct {
		MealCode string
		Order    int64
	}
	meals := make([]mealRow, len(day.Meals))
	for i, m := range day.Meals {
		meals[i] = mealRow{MealCode: string(m.MealCode), Order: m.Order}
	}
	mealsJSON, err := json.Marshal(meals)
	if err != nil {
		return apperror.Internal(err)
	}

	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Day")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	// Inserts nothing, so returns no row, when the day already exists.
	// UPDLOCK, HOLDLOCK keeps a concurrent request from inserting the same day
	// between the check and the insert.
	err = tx.QueryRowContext(ctx,
		`INSERT INTO days (user_id, date_time)
		 OUTPUT inserted.id
		 SELECT @p1, CAST(@p2 AS DATE)
		 WHERE NOT EXISTS (SELECT 1 FROM days WITH (UPDLOCK, HOLDLOCK)
		                   WHERE user_id = @p1 AND date_time = CAST(@p2 AS DATE))`,
		day.UserID, day.DateTime,
	).Scan(&day.ID)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		err = tx.QueryRowContext(ctx,
			`UPDATE days SET updated_at = SYSUTCDATETIME()
			 OUTPUT inserted.id
			 WHERE user_id = @p1 AND date_time = CAST(@p2 AS DATE)`,
			day.UserID, day.DateTime,
		).Scan(&day.ID)
		if err != nil {
			return apperror.FromDB(err, "Day")
		}
	case err != nil:
		return apperror.FromDB(err, "Day")
	default:
		mealIDs, err := insertReturningIDs(ctx, tx,
			`INSERT INTO meals (day_id, meal_code, sort_order)
			 OUTPUT inserted.id, inserted.meal_code
			 SELECT @p1, meal_code, sort_order
			 FROM OPENJSON(@p2) WITH (meal_code NVARCHAR(MAX) '$.MealCode', sort_order INT '$.Order')`,
			day.ID, string(mealsJSON))
		if err != nil {
			return apperror.FromDB(err, "Meal")
		}
		for _, m := range day.Meals {
			m.ID = mealIDs[string(m.MealCode)]
		}
	}

	// No row means the day has no such meal.
	err = tx.QueryRowContext(ctx,
		`INSERT INTO logged_foods (meal_id, serving_id, quantity)
		 OUTPUT inserted.id
		 SELECT id, @p3, @p4 FROM meals WHERE day_id = @p1 AND meal_code = @p2`,
		day.ID, mealCode, lf.Serving.ID, lf.Quantity,
	).Scan(&lf.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return apperror.NotFound("Meal not found")
	}
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}

	return apperror.FromDB(tx.Commit(), "Logged food")
}

// UpdateLoggedFood changes the serving and quantity of userID's logged food
// lf.ID and bumps its day's updated_at.
func (r *NutritionRepository) UpdateLoggedFood(ctx context.Context, userID int64, lf *LoggedFood) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	if err := bumpDayOfLoggedFood(ctx, tx, userID, lf.ID); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE logged_foods SET serving_id = @p2, quantity = @p3, updated_at = SYSUTCDATETIME()
		 WHERE id = @p1`,
		lf.ID, lf.Serving.ID, lf.Quantity)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	return apperror.FromDB(tx.Commit(), "Logged food")
}

// DeleteLoggedFood removes userID's logged food id and bumps its day's
// updated_at, so sync sends the day without it. The day stays stored.
func (r *NutritionRepository) DeleteLoggedFood(ctx context.Context, userID, id int64) error {
	tx, err := db.Main.BeginTx(ctx, nil)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	defer tx.Rollback() // undoes everything below unless Commit runs

	if err := bumpDayOfLoggedFood(ctx, tx, userID, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM logged_foods WHERE id = @p1`, id); err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	return apperror.FromDB(tx.Commit(), "Logged food")
}

// bumpDayOfLoggedFood sets updated_at on the day holding userID's logged
// food id, locking that day until the transaction ends. A logged food of
// another user, or none, is NotFound. Run it before changing the logged food:
// after a delete there is no row left to find the day by.
func bumpDayOfLoggedFood(ctx context.Context, tx *sql.Tx, userID, id int64) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE d SET updated_at = SYSUTCDATETIME()
		 FROM days d
		 JOIN meals m        ON m.day_id = d.id
		 JOIN logged_foods lf ON lf.meal_id = m.id
		 WHERE lf.id = @p1 AND d.user_id = @p2`,
		id, userID)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	if n, _ := res.RowsAffected(); n == 0 {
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

	rows, err := db.Main.QueryContext(ctx,
		`SELECT id, user_id, name, image_url, active FROM foods
		 WHERE id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))`,
		db.IDsJSON(ids))
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	defer rows.Close()

	foods := []*Food{}
	for rows.Next() {
		f := &Food{}
		if err := rows.Scan(&f.ID, &f.UserID, &f.Name, &f.ImageURL, &f.Active); err != nil {
			return nil, apperror.FromDB(err, "Food")
		}
		foods = append(foods, f)
	}
	if err := rows.Err(); err != nil {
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
	idsJSON := db.IDsJSON(ids)

	if err := fillServings(ctx, byID, idsJSON); err != nil {
		return apperror.FromDB(err, "Food serving")
	}
	if err := fillMacros(ctx, byID, idsJSON); err != nil {
		return apperror.FromDB(err, "Macro nutrient")
	}
	if err := fillMicros(ctx, byID, idsJSON); err != nil {
		return apperror.FromDB(err, "Micro nutrient")
	}
	return nil
}

// fillServings appends the servings of the foods in idsJSON to byID.
func fillServings(ctx context.Context, byID map[int64]*Food, idsJSON string) error {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT food_id, id, servings_name, in_grams FROM food_servings
		 WHERE food_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY id`,
		idsJSON)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var foodID int64
		var s FoodServing
		if err := rows.Scan(&foodID, &s.ID, &s.ServingsName, &s.InGrams); err != nil {
			return err
		}
		byID[foodID].Servings = append(byID[foodID].Servings, s)
	}
	return rows.Err()
}

// fillMacros appends the macros of the foods in idsJSON to byID.
func fillMacros(ctx context.Context, byID map[int64]*Food, idsJSON string) error {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT food_id, id, nutrient, unit, value FROM macro_nutrients
		 WHERE food_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY id`,
		idsJSON)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var foodID int64
		var m MacroNutrients
		if err := rows.Scan(&foodID, &m.ID, &m.Nutrient, &m.Unit, &m.Value); err != nil {
			return err
		}
		byID[foodID].Macros = append(byID[foodID].Macros, m)
	}
	return rows.Err()
}

// fillMicros appends the micros of the foods in idsJSON to byID.
func fillMicros(ctx context.Context, byID map[int64]*Food, idsJSON string) error {
	rows, err := db.Main.QueryContext(ctx,
		`SELECT food_id, id, nutrient, unit, value FROM micro_nutrients
		 WHERE food_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1)) ORDER BY id`,
		idsJSON)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var foodID int64
		var m MicroNutrients
		if err := rows.Scan(&foodID, &m.ID, &m.Nutrient, &m.Unit, &m.Value); err != nil {
			return err
		}
		byID[foodID].Micros = append(byID[foodID].Micros, m)
	}
	return rows.Err()
}
