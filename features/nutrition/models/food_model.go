package models

// Food is an entry in a user's food catalog. Macros and Micros are per 100 g.
type Food struct {
	ID       int64            `json:"id"`
	UserID   *int64           `json:"userId"` // nil for an app default food
	Name     string           `json:"name"`
	ImageURL *string          `json:"imageUrl"`
	Active   bool             `json:"active"`
	Servings []FoodServing    `json:"servings"`
	Macros   []MacroNutrients `json:"macros"`
	Micros   []MicroNutrients `json:"micros"`
}

// GramsServingName is the 1 g serving every food has as its first serving.
const GramsServingName = "grams"

// FoodServing is a named portion of a Food, e.g. "1 cup" = 240 g.
type FoodServing struct {
	ID           int64   `json:"id"`
	ServingsName string  `json:"servingsName"`
	InGrams      float64 `json:"inGrams"`
}

// LoggedFood is a food eaten in a Meal: Quantity servings of Serving, so
// Quantity * Serving.InGrams grams of Food.
type LoggedFood struct {
	ID       int64       `json:"id"`
	Quantity float64     `json:"quantity"`
	Serving  FoodServing `json:"serving"`
	Food     Food        `json:"food"`
}

// FoodSuggestion is a food suggested for a meal. LastServing and LastQuantity
// are what the user logged the last time they ate it in that meal; both are
// nil when the suggestion comes from the catalog instead of their history.
type FoodSuggestion struct {
	Food         Food         `json:"food"`
	LastServing  *FoodServing `json:"lastServing"`
	LastQuantity *float64     `json:"lastQuantity"`
}
