package models

// Meal is one meal (breakfast, lunch, ...) of a Day.
type Meal struct {
	ID          int64        `json:"id"`
	MealCode    MealCode     `json:"mealCode"`
	Order       int64        `json:"order"`
	Calories    float64      `json:"calories"` // computed from LoggedFoods, not stored
	LoggedFoods []LoggedFood `json:"loggedFoods"`
}
