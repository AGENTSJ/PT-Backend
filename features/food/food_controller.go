package food

import (
	"net/http"

	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/food/models"
)

type FoodController struct {
	foodService *FoodService
}

func NewFoodController(foodService *FoodService) *FoodController {
	return &FoodController{foodService: foodService}
}

func (c *FoodController) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateFoodRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	f, err := c.foodService.Create(r.Context(), req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Food created", f)
}

func (c *FoodController) Get(w http.ResponseWriter, r *http.Request) {
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	f, err := c.foodService.GetByID(r.Context(), id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Food fetched", f)
}

func (c *FoodController) List(w http.ResponseWriter, r *http.Request) {
	foods, err := c.foodService.List(r.Context())
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Foods fetched", foods)
}
