package datasync

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"pt/core/apperror"
	"pt/db"
	. "pt/features/datasync/models"
)

// ListDays returns userID's days changed after since (all when since is
// nil), each with its meals and logged foods.
func (r *DatasyncRepository) ListDays(ctx context.Context, userID int64, since *time.Time) ([]*DayRecord, error) {
	// One row per logged food; a meal with nothing logged comes back once with
	// NULL logged-food columns.
	q, err := db.Main.QueryContext(ctx,
		`SELECT d.id, CONVERT(CHAR(10), d.date_time, 23), m.meal_code, m.sort_order,
		        `+fmt.Sprintf(clientIDText, "lf.client_id")+`, lf.id, lf.quantity, s.servings_name,
		        f.id, `+fmt.Sprintf(clientIDText, "f.client_id")+`
		 FROM days d
		 JOIN meals m              ON m.day_id = d.id
		 LEFT JOIN logged_foods lf ON lf.meal_id = m.id
		 LEFT JOIN food_servings s ON s.id = lf.serving_id
		 LEFT JOIN foods f         ON f.id = s.food_id
		 WHERE d.user_id = @p1 AND (@p2 IS NULL OR d.updated_at > @p2)
		 ORDER BY d.date_time, m.sort_order, m.id, lf.id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Day")
	}
	defer q.Close()

	days := []*DayRecord{}
	for q.Next() {
		var dayID int64
		var date, mealCode string
		var order int
		var lfClientID, servingName, foodClientID *string
		var lfID, foodID *int64
		var quantity *float64
		err := q.Scan(&dayID, &date, &mealCode, &order, &lfClientID, &lfID, &quantity, &servingName, &foodID, &foodClientID)
		if err != nil {
			return nil, apperror.FromDB(err, "Day")
		}
		// Rows are sorted by day then meal, so a new value means a new one.
		if len(days) == 0 || days[len(days)-1].ID != dayID {
			days = append(days, &DayRecord{ID: dayID, Date: date, Meals: []MealRecord{}})
		}
		day := days[len(days)-1]
		if len(day.Meals) == 0 || day.Meals[len(day.Meals)-1].MealCode != mealCode {
			day.Meals = append(day.Meals, MealRecord{MealCode: mealCode, Order: order, LoggedFoods: []LoggedFoodRecord{}})
		}
		if lfID == nil {
			continue // meal with nothing logged
		}
		meal := &day.Meals[len(day.Meals)-1]
		meal.LoggedFoods = append(meal.LoggedFoods, LoggedFoodRecord{
			ClientID:    lfClientID,
			ID:          *lfID,
			Food:        EntityRef{ClientID: foodClientID, ID: *foodID},
			ServingName: *servingName,
			Quantity:    *quantity,
		})
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Day")
	}
	return days, nil
}

// saveDays writes userID's uploaded days: each day is created or bumped by
// its date, its meals created or reordered by meal code, and the logged foods
// of each meal sent replaced by the ones sent. Logged foods get new IDs; the
// client keeps finding them by client ID.
func saveDays(ctx context.Context, tx *sql.Tx, userID int64, days []*DayRecord) error {
	if len(days) == 0 {
		return nil
	}
	refs := []*EntityRef{}
	for _, d := range days {
		for i := range d.Meals {
			for j := range d.Meals[i].LoggedFoods {
				refs = append(refs, &d.Meals[i].LoggedFoods[j].Food)
			}
		}
	}
	if err := resolveRefs(ctx, tx, "foods", "days.meals.loggedFoods.food", userID, true, refs); err != nil {
		return err
	}

	// Days: bump the ones that exist, create the rest.
	dates := make([]string, len(days))
	for i, d := range days {
		dates[i] = d.Date
	}
	datesJSON, err := toJSON(dates)
	if err != nil {
		return err
	}
	q, err := tx.QueryContext(ctx,
		`MERGE days WITH (HOLDLOCK) AS t
		 USING (SELECT CAST(value AS DATE) AS date_time FROM OPENJSON(@p1)) AS s
		    ON t.user_id = @p2 AND t.date_time = s.date_time
		 WHEN MATCHED THEN UPDATE SET updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (user_id, date_time) VALUES (@p2, s.date_time)
		 OUTPUT inserted.id, CONVERT(CHAR(10), inserted.date_time, 23);`,
		datesJSON, userID)
	if err != nil {
		return apperror.FromDB(err, "Day")
	}
	dayIDs, err := insertedIDs(q) // keyed by date here
	if err != nil {
		return apperror.FromDB(err, "Day")
	}

	// Meals: create missing ones and take the order sent.
	type mealRow struct {
		DayID    int64
		MealCode string
		Order    int
	}
	meals := []mealRow{}
	for _, d := range days {
		for _, m := range d.Meals {
			meals = append(meals, mealRow{DayID: dayIDs[d.Date], MealCode: m.MealCode, Order: m.Order})
		}
	}
	if len(meals) == 0 {
		return nil
	}
	mealsJSON, err := toJSON(meals)
	if err != nil {
		return err
	}
	mq, err := tx.QueryContext(ctx,
		`MERGE meals WITH (HOLDLOCK) AS t
		 USING (SELECT day_id, meal_code, sort_order
		        FROM OPENJSON(@p1) WITH (day_id BIGINT '$.DayID', meal_code NVARCHAR(20) '$.MealCode', sort_order INT '$.Order')) AS s
		    ON t.day_id = s.day_id AND t.meal_code = s.meal_code
		 WHEN MATCHED THEN UPDATE SET sort_order = s.sort_order, updated_at = SYSUTCDATETIME()
		 WHEN NOT MATCHED THEN INSERT (day_id, meal_code, sort_order) VALUES (s.day_id, s.meal_code, s.sort_order)
		 OUTPUT inserted.id, CONCAT(inserted.day_id, N'/', inserted.meal_code);`,
		mealsJSON)
	if err != nil {
		return apperror.FromDB(err, "Meal")
	}
	mealIDs, err := insertedIDs(mq) // keyed by "dayID/mealCode"
	if err != nil {
		return apperror.FromDB(err, "Meal")
	}

	// Logged foods: replace those of every meal sent.
	type loggedRow struct {
		MealID      int64
		ClientID    string
		FoodID      int64
		ServingName string
		Quantity    float64
	}
	ids := make([]int64, 0, len(mealIDs))
	for _, id := range mealIDs {
		ids = append(ids, id)
	}
	logged := []loggedRow{}
	for _, d := range days {
		for _, m := range d.Meals {
			mealID := mealIDs[fmt.Sprintf("%d/%s", dayIDs[d.Date], m.MealCode)]
			for _, lf := range m.LoggedFoods {
				logged = append(logged, loggedRow{MealID: mealID, ClientID: *lf.ClientID, FoodID: lf.Food.ID, ServingName: lf.ServingName, Quantity: lf.Quantity})
			}
		}
	}
	if _, err := tx.ExecContext(ctx,
		`DELETE FROM logged_foods WHERE meal_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))`,
		db.IDsJSON(ids)); err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	if len(logged) == 0 {
		return nil
	}
	loggedJSON, err := toJSON(logged)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO logged_foods (meal_id, client_id, serving_id, quantity)
		 SELECT j.meal_id, j.client_id, s.id, j.quantity
		 FROM OPENJSON(@p1) WITH (meal_id BIGINT '$.MealID', client_id UNIQUEIDENTIFIER '$.ClientID', food_id BIGINT '$.FoodID',
		                          serving_name NVARCHAR(100) '$.ServingName', quantity FLOAT '$.Quantity') j
		 JOIN food_servings s ON s.food_id = j.food_id AND s.servings_name = j.serving_name`,
		loggedJSON)
	if err != nil {
		return apperror.FromDB(err, "Logged food")
	}
	// The JOIN drops a logged food whose serving its food doesn't have.
	if n, _ := res.RowsAffected(); n != int64(len(logged)) {
		return apperror.Validation(map[string]string{"days.meals.loggedFoods.servingName": "must be a serving of the logged food"})
	}
	return nil
}
