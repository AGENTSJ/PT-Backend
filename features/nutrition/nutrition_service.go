package nutrition

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"pt/core"
	"pt/core/apperror"
	. "pt/features/nutrition/models"
)

const (
	// suggestionDays is how many previous days SuggestFoods looks at.
	suggestionDays = 5
	// maxDayRange is the most days ListDays returns in one call.
	maxDayRange = 366
)

// NutritionService holds the nutrition business logic. It works only with
// domain values; how they are stored (tables, transactions) is the
// repository's job.
type NutritionService struct {
	nutritionRepo *NutritionRepository
}

// NutritionServiceInstance is the one NutritionService the app uses; other features
// import it instead of building their own.
var NutritionServiceInstance = &NutritionService{nutritionRepo: nutritionRepository}

// CreateFood adds a custom food of userID to the catalog. Micros must use the
// unit listed in MicroNutrientUnits, so day totals can add them up.
// Every food gets a 1 g GramsServingName serving first, so any amount can be
// logged in grams; a serving of that name in req (any case) is replaced by it.
func (s *NutritionService) CreateFood(ctx context.Context, userID int64, req CreateFoodRequest) (*Food, error) {
	f := &Food{
		UserID:   &userID,
		Name:     strings.TrimSpace(req.Name),
		ImageURL: req.ImageURL,
		Servings: make([]FoodServing, 0, len(req.Servings)+1),
		Macros:   make([]MacroNutrients, 0, len(req.Macros)),
		Micros:   make([]MicroNutrients, 0, len(req.Micros)),
	}
	f.Servings = append(f.Servings, FoodServing{ServingsName: GramsServingName, InGrams: 1})
	for _, sr := range req.Servings {
		name := strings.TrimSpace(sr.ServingsName)
		if strings.EqualFold(name, GramsServingName) {
			continue
		}
		f.Servings = append(f.Servings, FoodServing{ServingsName: name, InGrams: sr.InGrams})
	}
	for _, mr := range req.Macros {
		f.Macros = append(f.Macros, MacroNutrients{Nutrient: mr.Nutrient, Unit: MacroUnit, Value: mr.Value})
	}

	fields := map[string]string{}
	for i, mr := range req.Micros {
		unit, ok := MicroNutrientUnits[mr.Nutrient]
		if !ok {
			fields[fmt.Sprintf("micros[%d].nutrient", i)] = "is not a known micro nutrient"
			continue
		}
		if mr.Unit != unit {
			fields[fmt.Sprintf("micros[%d].unit", i)] = "must be " + string(unit)
			continue
		}
		f.Micros = append(f.Micros, MicroNutrients{Nutrient: mr.Nutrient, Unit: mr.Unit, Value: mr.Value})
	}
	if len(fields) > 0 {
		return nil, apperror.Validation(fields)
	}

	if err := s.nutritionRepo.CreateFood(ctx, f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *NutritionService) GetFood(ctx context.Context, userID, id int64) (*Food, error) {
	return s.nutritionRepo.GetFoodByID(ctx, userID, id)
}

// ListFoods returns one page of the active catalog, or of the foods whose
// name contains req.Search, best matches first. With req.MyFoodsOnly only
// the user's own foods are included.
func (s *NutritionService) ListFoods(ctx context.Context, userID int64, req ListFoodsRequest) (*core.PaginatedResponse[*Food], error) {
	search := strings.TrimSpace(req.Search)
	total, err := s.nutritionRepo.CountFoods(ctx, userID, search, req.MyFoodsOnly)
	if err != nil {
		return nil, err
	}

	foods := []*Food{}
	if req.Offset() < total {
		foods, err = s.nutritionRepo.ListFoods(ctx, userID, search, req.MyFoodsOnly, req.Offset(), req.Limit)
		if err != nil {
			return nil, err
		}
	}
	return core.NewPaginatedResponse(foods, req.PageRequest, total), nil
}

// DeleteFood removes a custom food from the catalog. Days it was logged on
// keep it. Default foods can't be deleted by users.
func (s *NutritionService) DeleteFood(ctx context.Context, userID, id int64) error {
	return s.nutritionRepo.DeactivateFood(ctx, userID, id)
}

// GetDay returns the day for date. A date with nothing logged yet gets an
// unsaved day (ID 0) with empty meals; it is stored when a food is first
// logged on it.
func (s *NutritionService) GetDay(ctx context.Context, userID int64, date time.Time) (*Day, error) {
	days, err := s.nutritionRepo.ListDays(ctx, userID, date, date)
	if err != nil {
		return nil, err
	}
	if len(days) == 0 {
		return newDay(userID, date), nil
	}
	setMealCalories(days[0])
	return days[0], nil
}

// ListDays returns the stored days from from to to (inclusive). Dates with
// nothing logged are left out.
func (s *NutritionService) ListDays(ctx context.Context, userID int64, from, to time.Time) ([]*Day, error) {
	if to.Before(from) {
		return nil, apperror.BadRequest("to must not be before from")
	}
	if to.Sub(from) >= maxDayRange*24*time.Hour {
		return nil, apperror.BadRequest(fmt.Sprintf("Date range must be at most %d days", maxDayRange))
	}

	days, err := s.nutritionRepo.ListDays(ctx, userID, from, to)
	if err != nil {
		return nil, err
	}
	for _, d := range days {
		setMealCalories(d)
	}
	return days, nil
}

// SuggestFoods returns one page of the foods eaten in the same meal over the
// previous suggestionDays days, most recent first, each with the serving and
// quantity last logged. With no such history it pages through the active
// catalog instead, with no last serving or quantity.
func (s *NutritionService) SuggestFoods(ctx context.Context, userID int64, date time.Time, mealCode MealCode, page core.PageRequest) (*core.PaginatedResponse[*FoodSuggestion], error) {
	if !slices.Contains(DayMealCodes, mealCode) {
		return nil, apperror.BadRequest("Invalid mealCode")
	}
	from := date.AddDate(0, 0, -suggestionDays)
	to := date.AddDate(0, 0, -1)

	total, err := s.nutritionRepo.CountSuggestedFoods(ctx, userID, mealCode, from, to)
	if err != nil {
		return nil, err
	}
	suggestions := []*FoodSuggestion{}
	if total > 0 {
		if page.Offset() < total {
			suggestions, err = s.nutritionRepo.SuggestFoods(ctx, userID, mealCode, from, to, page.Offset(), page.Limit)
			if err != nil {
				return nil, err
			}
		}
		return core.NewPaginatedResponse(suggestions, page, total), nil
	}

	total, err = s.nutritionRepo.CountFoods(ctx, userID, "", false)
	if err != nil {
		return nil, err
	}
	if page.Offset() < total {
		foods, err := s.nutritionRepo.ListFoods(ctx, userID, "", false, page.Offset(), page.Limit)
		if err != nil {
			return nil, err
		}
		for _, f := range foods {
			suggestions = append(suggestions, &FoodSuggestion{Food: *f})
		}
	}
	return core.NewPaginatedResponse(suggestions, page, total), nil
}

// AddLoggedFood logs req.Quantity servings of req.ServingID in the mealCode
// meal of date, creating the day if needed. Foods removed from the catalog
// can't be logged.
func (s *NutritionService) AddLoggedFood(ctx context.Context, userID int64, date time.Time, mealCode MealCode, req LoggedFoodRequest) (*LoggedFood, error) {
	if !slices.Contains(DayMealCodes, mealCode) {
		return nil, apperror.BadRequest("Invalid mealCode")
	}

	food, err := s.nutritionRepo.GetFoodByServingID(ctx, userID, req.ServingID)
	if err != nil {
		return nil, err
	}
	if !food.Active {
		return nil, apperror.Conflict("Food is inactive")
	}

	lf := newLoggedFood(food, req)
	if err := s.nutritionRepo.AddLoggedFood(ctx, newDay(userID, date), mealCode, lf); err != nil {
		return nil, err
	}
	return lf, nil
}

// UpdateLoggedFood changes the serving and quantity of a logged food. Unlike
// AddLoggedFood it allows inactive foods, so entries of a food removed from
// the catalog can still be corrected.
func (s *NutritionService) UpdateLoggedFood(ctx context.Context, userID, id int64, req LoggedFoodRequest) (*LoggedFood, error) {
	food, err := s.nutritionRepo.GetFoodByServingID(ctx, userID, req.ServingID)
	if err != nil {
		return nil, err
	}

	lf := newLoggedFood(food, req)
	lf.ID = id
	if err := s.nutritionRepo.UpdateLoggedFood(ctx, userID, lf); err != nil {
		return nil, err
	}
	return lf, nil
}

func (s *NutritionService) DeleteLoggedFood(ctx context.Context, userID, id int64) error {
	return s.nutritionRepo.DeleteLoggedFood(ctx, userID, id)
}

// newDay builds an unsaved day of userID for date with all of DayMealCodes, empty.
func newDay(userID int64, date time.Time) *Day {
	day := &Day{UserID: userID, DateTime: date, Meals: make([]*Meal, 0, len(DayMealCodes))}
	for i, code := range DayMealCodes {
		day.Meals = append(day.Meals, &Meal{MealCode: code, Order: int64(i), LoggedFoods: []LoggedFood{}})
	}
	return day
}

// newLoggedFood builds an unsaved logged food. req.ServingID must be one of
// food's servings.
func newLoggedFood(food *Food, req LoggedFoodRequest) *LoggedFood {
	lf := &LoggedFood{Quantity: req.Quantity, Food: *food}
	for _, sv := range food.Servings {
		if sv.ID == req.ServingID {
			lf.Serving = sv
			break
		}
	}
	return lf
}

// setMealCalories fills in Meal.Calories from the logged foods. Macros are per
// 100 g; protein and carbohydrate give 4 kcal/g and fat 9 kcal/g, as in the
// app. Fiber is not counted.
func setMealCalories(day *Day) {
	for _, meal := range day.Meals {
		meal.Calories = 0
		for _, lf := range meal.LoggedFoods {
			var kcalPer100g float64
			for _, m := range lf.Food.Macros {
				switch m.Nutrient {
				case MacroNutrientProtein, MacroNutrientCarbohydrate:
					kcalPer100g += 4 * m.Value
				case MacroNutrientFat:
					kcalPer100g += 9 * m.Value
				}
			}
			grams := lf.Quantity * lf.Serving.InGrams
			meal.Calories += kcalPer100g * grams / 100
		}
	}
}
