package workouts

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/workouts/models"
)

type WorkoutsController struct {
	workoutsService *WorkoutsService
}

// WorkoutsControllerInstance is the one WorkoutsController the app uses.
var WorkoutsControllerInstance = &WorkoutsController{workoutsService: WorkoutsServiceInstance}

func (c *WorkoutsController) CreateWorkout(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req WorkoutRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	workout, err := c.workoutsService.CreateWorkout(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Workout created", workout)
}

// ListWorkouts: GET /workouts?search=bench
func (c *WorkoutsController) ListWorkouts(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	workouts, err := c.workoutsService.ListWorkouts(r.Context(), authUser.ID, r.URL.Query().Get("search"))
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Workouts fetched", workouts)
}

func (c *WorkoutsController) GetWorkout(w http.ResponseWriter, r *http.Request) {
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
	workout, err := c.workoutsService.GetWorkout(r.Context(), authUser.ID, id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Workout fetched", workout)
}

func (c *WorkoutsController) UpdateWorkout(w http.ResponseWriter, r *http.Request) {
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
	var req WorkoutRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	workout, err := c.workoutsService.UpdateWorkout(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Workout updated", workout)
}

func (c *WorkoutsController) DeleteWorkout(w http.ResponseWriter, r *http.Request) {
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
	if err := c.workoutsService.DeleteWorkout(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Workout removed", nil)
}

func (c *WorkoutsController) SaveNote(w http.ResponseWriter, r *http.Request) {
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
	var req WorkoutNoteRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	workout, err := c.workoutsService.SaveNote(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Note saved", workout)
}

func (c *WorkoutsController) SetPercentageDrop(w http.ResponseWriter, r *http.Request) {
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
	var req PercentageDropRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	workout, err := c.workoutsService.SetPercentageDrop(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Percentage drop saved", workout)
}

func (c *WorkoutsController) ResetPercentageDrop(w http.ResponseWriter, r *http.Request) {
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
	workout, err := c.workoutsService.ResetPercentageDrop(r.Context(), authUser.ID, id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Percentage drop reset", workout)
}

// ---------------------------------------------------------------------------
// Sets, logs and fatigue
// ---------------------------------------------------------------------------

func (c *WorkoutsController) CreateSet(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req CreateWorkoutSetRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	set, err := c.workoutsService.CreateSet(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Set added", set)
}

// ListSets: GET /sets?workoutId=3
func (c *WorkoutsController) ListSets(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	// workoutId is optional: without it every set of the user is returned, so
	// the app can compute fatigue and progression in one request.
	var workoutID *int64
	if r.URL.Query().Has("workoutId") {
		id, err := httpx.QueryInt64(r, "workoutId")
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		workoutID = &id
	}
	sets, err := c.workoutsService.ListSets(r.Context(), authUser.ID, workoutID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Sets fetched", sets)
}

func (c *WorkoutsController) UpdateSet(w http.ResponseWriter, r *http.Request) {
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
	var req UpdateWorkoutSetRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	set, err := c.workoutsService.UpdateSet(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Set updated", set)
}

func (c *WorkoutsController) DeleteSet(w http.ResponseWriter, r *http.Request) {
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
	if err := c.workoutsService.DeleteSet(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Set removed", nil)
}

// LogSet: PUT /sets/{id}/logs/2026-11-28 {"value": 8}
func (c *WorkoutsController) LogSet(w http.ResponseWriter, r *http.Request) {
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
	date, err := httpx.PathDate(r, "date")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req WorkSetLogRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	set, err := c.workoutsService.LogSet(r.Context(), authUser.ID, id, date, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Set logged", set)
}

func (c *WorkoutsController) DeleteSetLog(w http.ResponseWriter, r *http.Request) {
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
	date, err := httpx.PathDate(r, "date")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	set, err := c.workoutsService.DeleteSetLog(r.Context(), authUser.ID, id, date)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Log removed", set)
}

// ListDailyFatigue: GET /fatigue?from=2026-11-23&to=2026-11-28
func (c *WorkoutsController) ListDailyFatigue(w http.ResponseWriter, r *http.Request) {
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

	days, err := c.workoutsService.ListDailyFatigue(r.Context(), authUser.ID, from, to)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Fatigue fetched", days)
}
