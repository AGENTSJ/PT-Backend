package routinesandsessions

import (
	"net/http"

	"pt/core"
	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/routines_and_sessions/models"
)

type RoutinesAndSessionsController struct {
	routinesAndSessionsService *RoutinesAndSessionsService
}

// RoutinesAndSessionsControllerInstance is the one RoutinesAndSessionsController the app uses.
var RoutinesAndSessionsControllerInstance = &RoutinesAndSessionsController{routinesAndSessionsService: RoutinesAndSessionsServiceInstance}

// ---------------------------------------------------------------------------
// Routines
// ---------------------------------------------------------------------------

func (c *RoutinesAndSessionsController) CreateRoutine(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req CreateRoutineRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	routine, err := c.routinesAndSessionsService.CreateRoutine(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Routine created", routine)
}

func (c *RoutinesAndSessionsController) ListRoutines(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	routines, err := c.routinesAndSessionsService.ListRoutines(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Routines fetched", routines)
}

func (c *RoutinesAndSessionsController) GetRoutine(w http.ResponseWriter, r *http.Request) {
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
	routine, err := c.routinesAndSessionsService.GetRoutine(r.Context(), authUser.ID, id)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Routine fetched", routine)
}

func (c *RoutinesAndSessionsController) UpdateRoutine(w http.ResponseWriter, r *http.Request) {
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
	var req UpdateRoutineRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	routine, err := c.routinesAndSessionsService.UpdateRoutine(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Routine updated", routine)
}

func (c *RoutinesAndSessionsController) ReorderRoutines(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req ReorderRoutinesRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	routines, err := c.routinesAndSessionsService.ReorderRoutines(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Routines reordered", routines)
}

func (c *RoutinesAndSessionsController) DeleteRoutine(w http.ResponseWriter, r *http.Request) {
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
	if err := c.routinesAndSessionsService.DeleteRoutine(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Routine removed", nil)
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

// ListSessions: GET /sessions?year=2026&month=11&day=5&desc=true&page=1&limit=30
// Every parameter is optional; with no year it lists all sessions.
func (c *RoutinesAndSessionsController) ListSessions(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	req := ListSessionsRequest{Desc: true, PageRequest: core.NewPageRequest()}
	if err := httpx.DecodeQuery(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	page, err := c.routinesAndSessionsService.ListSessions(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Sessions fetched", page)
}

func (c *RoutinesAndSessionsController) GetSession(w http.ResponseWriter, r *http.Request) {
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
	session, err := c.routinesAndSessionsService.GetSession(r.Context(), authUser.ID, date)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Session fetched", session)
}

func (c *RoutinesAndSessionsController) AddSessionWorkouts(w http.ResponseWriter, r *http.Request) {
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
	var req AddSessionWorkoutsRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	session, err := c.routinesAndSessionsService.AddSessionWorkouts(r.Context(), authUser.ID, date, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Workouts added to session", session)
}

func (c *RoutinesAndSessionsController) RemoveSessionWorkout(w http.ResponseWriter, r *http.Request) {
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
	workoutID, err := httpx.PathInt64(r, "workoutId")
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	session, err := c.routinesAndSessionsService.RemoveSessionWorkout(r.Context(), authUser.ID, date, workoutID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Workout removed from session", session)
}
