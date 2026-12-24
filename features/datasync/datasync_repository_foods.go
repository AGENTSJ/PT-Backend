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

// ListFoods returns userID's own foods changed after since, active or not,
// and the default foods logged on userID's days changed after since (all of
// both when since is nil), each with servings and nutrients.
func (r *DatasyncRepository) ListFoods(ctx context.Context, userID int64, since *time.Time) ([]*FoodRecord, error) {
	q, err := db.Main.QueryContext(ctx,
		`SELECT f.id, `+fmt.Sprintf(clientIDText, "f.client_id")+`, CASE WHEN f.user_id IS NULL THEN 1 ELSE 0 END,
		        f.name, f.image_url, f.active
		 FROM foods f
		 WHERE (f.user_id = @p1 AND (@p2 IS NULL OR f.updated_at > @p2))
		    OR (f.user_id IS NULL AND f.id IN (
		        SELECT s.food_id
		        FROM days d
		        JOIN meals m         ON m.day_id = d.id
		        JOIN logged_foods lf ON lf.meal_id = m.id
		        JOIN food_servings s ON s.id = lf.serving_id
		        WHERE d.user_id = @p1 AND (@p2 IS NULL OR d.updated_at > @p2)))
		 ORDER BY f.id`,
		userID, since)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	defer q.Close()

	foods := []*FoodRecord{}
	byID := map[int64]*FoodRecord{}
	ids := []int64{}
	for q.Next() {
		f := &FoodRecord{Servings: []ServingRecord{}, Macros: []NutrientRecord{}, Micros: []NutrientRecord{}}
		if err := q.Scan(&f.ID, &f.ClientID, &f.IsDefault, &f.Name, &f.ImageURL, &f.Active); err != nil {
			return nil, apperror.FromDB(err, "Food")
		}
		foods = append(foods, f)
		byID[f.ID] = f
		ids = append(ids, f.ID)
	}
	if err := q.Err(); err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	if len(foods) == 0 {
		return foods, nil
	}
	idsJSON := db.IDsJSON(ids)

	// Servings, macros and micros in one query: one row per child, tagged by
	// kind, so the foods' children cost one round trip.
	children, err := db.Main.QueryContext(ctx,
		`SELECT 's', food_id, id, servings_name, N'', in_grams FROM food_servings
		  WHERE food_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
		 UNION ALL
		 SELECT 'a', food_id, id, nutrient, unit, value FROM macro_nutrients
		  WHERE food_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
		 UNION ALL
		 SELECT 'i', food_id, id, nutrient, unit, value FROM micro_nutrients
		  WHERE food_id IN (SELECT CAST(value AS BIGINT) FROM OPENJSON(@p1))
		 ORDER BY 1, 2, 3`,
		idsJSON)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	defer children.Close()
	for children.Next() {
		var kind, name, unit string
		var foodID, id int64
		var value float64
		if err := children.Scan(&kind, &foodID, &id, &name, &unit, &value); err != nil {
			return nil, apperror.FromDB(err, "Food")
		}
		f := byID[foodID]
		switch kind {
		case "s":
			f.Servings = append(f.Servings, ServingRecord{ServingsName: name, InGrams: value})
		case "a":
			f.Macros = append(f.Macros, NutrientRecord{Nutrient: name, Unit: unit, Value: value})
		case "i":
			f.Micros = append(f.Micros, NutrientRecord{Nutrient: name, Unit: unit, Value: value})
		}
	}
	if err := children.Err(); err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	return foods, nil
}

// saveFoods writes userID's uploaded foods: existing ones get their name,
// image and active flag (servings and nutrients never change), new ones are
// inserted with their servings and nutrients. Records of default foods are
// skipped.
func saveFoods(ctx context.Context, tx *sql.Tx, userID int64, foods []*FoodRecord) ([]SyncedID, error) {
	synced := []SyncedID{}
	if len(foods) == 0 {
		return synced, nil
	}
	match := make([]matchRow, len(foods))
	for i, f := range foods {
		match[i] = matchRow{Idx: i, ClientID: f.ClientID, ID: f.ID, Name: f.Name, Active: f.Active}
	}
	existing, err := matchExisting(ctx, tx, "foods", userID, true, true, match)
	if err != nil {
		return nil, err
	}

	type foodRow struct {
		ID       int64
		ClientID string
		Name     string
		ImageURL *string
		Active   bool
	}
	type childRow struct {
		ClientID string
		Name     string
		Unit     string
		Value    float64
	}
	var updates, inserts []foodRow
	var servings, macros, micros []childRow
	for i, f := range foods {
		row := foodRow{ID: existing[i].ID, ClientID: *f.ClientID, Name: f.Name, ImageURL: f.ImageURL, Active: f.Active}
		switch {
		case existing[i].IsDefault:
			continue // default foods are read-only
		case row.ID != 0:
			updates = append(updates, row)
			synced = append(synced, SyncedID{ClientID: row.ClientID, ID: row.ID})
		default:
			inserts = append(inserts, row)
			for _, s := range f.Servings {
				servings = append(servings, childRow{ClientID: row.ClientID, Name: s.ServingsName, Value: s.InGrams})
			}
			for _, n := range f.Macros {
				macros = append(macros, childRow{ClientID: row.ClientID, Name: n.Nutrient, Unit: n.Unit, Value: n.Value})
			}
			for _, n := range f.Micros {
				micros = append(micros, childRow{ClientID: row.ClientID, Name: n.Nutrient, Unit: n.Unit, Value: n.Value})
			}
		}
	}

	if len(updates) > 0 {
		updatesJSON, err := toJSON(updates)
		if err != nil {
			return nil, err
		}
		// A food matched by its ID or name keeps a client ID it already has.
		_, err = tx.ExecContext(ctx,
			`UPDATE f SET name = j.name, image_url = j.image_url, active = j.active,
			              client_id = COALESCE(f.client_id, j.client_id), updated_at = SYSUTCDATETIME()
			 FROM foods f
			 JOIN OPENJSON(@p1) WITH (id BIGINT '$.ID', client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
			                          image_url NVARCHAR(MAX) '$.ImageURL', active BIT '$.Active') j ON f.id = j.id
			 WHERE f.user_id = @p2`,
			updatesJSON, userID)
		if err != nil {
			return nil, apperror.FromDB(err, "Food")
		}
	}
	if len(inserts) == 0 {
		return synced, nil
	}

	insertsJSON, err := toJSON(inserts)
	if err != nil {
		return nil, err
	}
	q, err := tx.QueryContext(ctx,
		`INSERT INTO foods (user_id, client_id, name, image_url, active)
		 OUTPUT inserted.id, `+fmt.Sprintf(clientIDText, "inserted.client_id")+`
		 SELECT @p2, client_id, name, image_url, active
		 FROM OPENJSON(@p1) WITH (client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
		                          image_url NVARCHAR(MAX) '$.ImageURL', active BIT '$.Active')`,
		insertsJSON, userID)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	newIDs, err := insertedIDs(q)
	if err != nil {
		return nil, apperror.FromDB(err, "Food")
	}
	for _, row := range inserts {
		synced = append(synced, SyncedID{ClientID: row.ClientID, ID: newIDs[row.ClientID]})
	}

	// The children find their new food by its client ID.
	for _, child := range []struct {
		rows  []childRow
		query string
		name  string
	}{
		{servings, `INSERT INTO food_servings (food_id, servings_name, in_grams)
		            SELECT f.id, j.name, j.value FROM OPENJSON(@p1) WITH (`, "Food serving"},
		{macros, `INSERT INTO macro_nutrients (food_id, nutrient, unit, value)
		          SELECT f.id, j.name, j.unit, j.value FROM OPENJSON(@p1) WITH (`, "Macro nutrient"},
		{micros, `INSERT INTO micro_nutrients (food_id, nutrient, unit, value)
		          SELECT f.id, j.name, j.unit, j.value FROM OPENJSON(@p1) WITH (`, "Micro nutrient"},
	} {
		if len(child.rows) == 0 {
			continue
		}
		rowsJSON, err := toJSON(child.rows)
		if err != nil {
			return nil, err
		}
		_, err = tx.ExecContext(ctx,
			child.query+`client_id UNIQUEIDENTIFIER '$.ClientID', name NVARCHAR(MAX) '$.Name',
			                 unit NVARCHAR(MAX) '$.Unit', value FLOAT '$.Value') j
			 JOIN foods f ON f.client_id = j.client_id`,
			rowsJSON)
		if err != nil {
			return nil, apperror.FromDB(err, child.name)
		}
	}
	return synced, nil
}
