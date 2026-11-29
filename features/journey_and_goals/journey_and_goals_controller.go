package journeyandgoals

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	activitymodels "pt/features/activity/models"
	. "pt/features/journey_and_goals/models"
)

// JourneyAndGoalsController's "active" and "on/{date}" endpoints return null
// data (200) when the user has nothing yet: that is a normal state, not an
// error.
type JourneyAndGoalsController struct {
	journeyAndGoalsService *JourneyAndGoalsService
}

// JourneyAndGoalsControllerInstance is the one JourneyAndGoalsController the app uses.
var JourneyAndGoalsControllerInstance = &JourneyAndGoalsController{journeyAndGoalsService: JourneyAndGoalsServiceInstance}

// ---------------------------------------------------------------------------
// Goals
// ---------------------------------------------------------------------------

func (c *JourneyAndGoalsController) CreateGoal(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req CreateGoalRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	g, err := c.journeyAndGoalsService.CreateGoal(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Goal saved", g)
}

func (c *JourneyAndGoalsController) ListGoals(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	goals, err := c.journeyAndGoalsService.ListGoals(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Goals fetched", goals)
}

func (c *JourneyAndGoalsController) GetActiveGoal(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	g, err := c.journeyAndGoalsService.GetActiveGoal(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Goal fetched", g)
}

// GetGoalOn: GET /goals/on/2026-11-27
func (c *JourneyAndGoalsController) GetGoalOn(w http.ResponseWriter, r *http.Request) {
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
	g, err := c.journeyAndGoalsService.GetGoalOn(r.Context(), authUser.ID, date)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Goal fetched", g)
}

// ---------------------------------------------------------------------------
// Journeys
// ---------------------------------------------------------------------------

func (c *JourneyAndGoalsController) StartJourney(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req StartJourneyRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	j, err := c.journeyAndGoalsService.StartJourney(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Journey started", j)
}

func (c *JourneyAndGoalsController) ListJourneys(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	journeys, err := c.journeyAndGoalsService.ListJourneys(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Journeys fetched", journeys)
}

func (c *JourneyAndGoalsController) GetActiveJourney(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	j, err := c.journeyAndGoalsService.GetActiveJourney(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Journey fetched", j)
}

// LogJourney: POST /journeys/active/log. Syncs the steps sent (same body as
// the activity steps sync) and returns the ongoing journey with fresh progress.
func (c *JourneyAndGoalsController) LogJourney(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req activitymodels.SyncStepsRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	j, err := c.journeyAndGoalsService.LogJourney(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Journey logged", j)
}

func (c *JourneyAndGoalsController) StopJourney(w http.ResponseWriter, r *http.Request) {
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
	var req StopJourneyRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	j, err := c.journeyAndGoalsService.StopJourney(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Journey stopped", j)
}

func (c *JourneyAndGoalsController) CompleteJourney(w http.ResponseWriter, r *http.Request) {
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
	var req CompleteJourneyRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	j, err := c.journeyAndGoalsService.CompleteJourney(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Journey completed", j)
}

func (c *JourneyAndGoalsController) DeleteJourney(w http.ResponseWriter, r *http.Request) {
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
	if err := c.journeyAndGoalsService.DeleteJourney(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Journey removed", nil)
}
