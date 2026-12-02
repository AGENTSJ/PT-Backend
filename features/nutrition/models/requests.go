package models

import "pt/core"

type CreateFoodRequest struct {
	Name     string                     `json:"name"     validate:"notblank,max=100"`
	ImageURL *string                    `json:"imageUrl"`
	Servings []CreateFoodServingRequest `json:"servings" validate:"unique=ServingsName,dive"` // may be empty: a grams serving is always added
	Macros   []CreateMacroRequest       `json:"macros"   validate:"unique=Nutrient,dive"`
	Micros   []CreateMicroRequest       `json:"micros"   validate:"unique=Nutrient,dive"`
}

type CreateFoodServingRequest struct {
	ServingsName string  `json:"servingsName" validate:"notblank,max=50"`
	InGrams      float64 `json:"inGrams"      validate:"gt=0"`
}

type CreateMacroRequest struct {
	Nutrient MacroNutrient `json:"nutrient" validate:"oneof=protein fat carbohydrate fiber"`
	Value    float64       `json:"value"    validate:"gte=0"`
}

// CreateMicroRequest: the service checks Nutrient is known and Unit is the
// one in MicroNutrientUnits.
type CreateMicroRequest struct {
	Nutrient MicroNutrient       `json:"nutrient" validate:"notblank"`
	Unit     MicroMeasurableUnit `json:"unit"     validate:"oneof=mcg mg"`
	Value    float64             `json:"value"    validate:"gte=0"`
}

// LoggedFoodRequest is used both to log a food and to edit a logged food.
type LoggedFoodRequest struct {
	ServingID int64   `json:"servingId" validate:"gt=0"`
	Quantity  float64 `json:"quantity"  validate:"gt=0"`
}

// ListFoodsRequest is GET /foods?search=&myFoodsOnly=&page=&limit=. Search
// narrows the catalog to names containing it; "" lists every food.
// MyFoodsOnly (optional, default false) leaves out the app's default foods,
// so only foods the user created are listed.
type ListFoodsRequest struct {
	Search      string `json:"search"`
	MyFoodsOnly bool   `json:"myFoodsOnly"`
	core.PageRequest
}
