package food

import "time"

type Food struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	ImageURL  *string       `json:"imageUrl"`
	Active    bool          `json:"active"`
	CreatedAt time.Time     `json:"createdAt"`
	Servings  []FoodServing `json:"servings"`
}

type FoodServing struct {
	ID           int64   `json:"id"`
	ServingsName string  `json:"servingsName"`
	Quantity     float64 `json:"quantity"`
}

type CreateFoodRequest struct {
	Name     string                 `json:"name"     validate:"notblank,max=100"`
	ImageURL *string                `json:"imageUrl"`
	Servings []CreateServingRequest `json:"servings" validate:"dive"`
}

type CreateServingRequest struct {
	ServingsName string  `json:"servingsName" validate:"notblank"`
	Quantity     float64 `json:"quantity"     validate:"gt=0"`
}
