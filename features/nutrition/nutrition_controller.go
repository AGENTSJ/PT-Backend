package nutrition

import (
	"net/http"

	"pt/core"
	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/nutrition/models"
)

type NutritionController struct {
	nutritionService *NutritionService
}

// NutritionControllerInstance is the one NutritionController the app uses.
var NutritionControllerInstance = &NutritionController{nutritionService: NutritionServiceInstance}

func (c *NutritionController) CreateFood(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req CreateFoodRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	food, err := c.nutritionService.CreateFood(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Food created", food)
}

// ListFoods: GET /foods?search=chick&myFoodsOnly=true&page=1&limit=30
func (c *NutritionController) ListFoods(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	req := ListFoodsRequest{PageRequest: core.NewPageRequest()}
	if err := httpx.DecodeQuery(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	page, err := c.nutritionService.ListFoods(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Foods fetched", page)
}

func (c *NutritionController) GetFood(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	food, err := c.nutritionService.GetFood(r.Context(), authUser.ID, id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Food fetched", food)
}

func (c *NutritionController) DeleteFood(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	if err := c.nutritionService.DeleteFood(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Food deleted", nil)
}

// ListDays: GET /days?from=2026-11-01&to=2026-11-30
func (c *NutritionController) ListDays(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	from, err := httpx.QueryDate(r, "from")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	to, err := httpx.QueryDate(r, "to")
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	days, err := c.nutritionService.ListDays(r.Context(), authUser.ID, from, to)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Days fetched", days)
}

func (c *NutritionController) GetDay(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	date, err := httpx.PathDate(r, "date")
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	day, err := c.nutritionService.GetDay(r.Context(), authUser.ID, date)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Day fetched", day)
}

func (c *NutritionController) SuggestFoods(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	date, err := httpx.PathDate(r, "date")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	pageReq := core.NewPageRequest()
	if err := httpx.DecodeQuery(r, &pageReq); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(pageReq); err != nil {
		httpx.Fail(w, err)
		return
	}

	page, err := c.nutritionService.SuggestFoods(r.Context(), authUser.ID, date, MealCode(r.PathValue("mealCode")), pageReq)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Suggestions fetched", page)
}

func (c *NutritionController) AddLoggedFood(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	date, err := httpx.PathDate(r, "date")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req LoggedFoodRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	lf, err := c.nutritionService.AddLoggedFood(r.Context(), authUser.ID, date, MealCode(r.PathValue("mealCode")), req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Food logged", lf)
}

func (c *NutritionController) UpdateLoggedFood(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req LoggedFoodRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	lf, err := c.nutritionService.UpdateLoggedFood(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Logged food updated", lf)
}

func (c *NutritionController) DeleteLoggedFood(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	id, err := httpx.PathInt64(r, "id")
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	if err := c.nutritionService.DeleteLoggedFood(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Logged food deleted", nil)
}
