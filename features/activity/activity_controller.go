package activity

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/activity/models"
)

type ActivityController struct {
	activityService *ActivityService
}

// ActivityControllerInstance is the one ActivityController the app uses.
var ActivityControllerInstance = &ActivityController{activityService: ActivityServiceInstance}

// SyncSteps: POST /steps/sync. The app calls it on startup after reading
// steps from the device, with every day it has.
func (c *ActivityController) SyncSteps(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req SyncStepsRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	activities, err := c.activityService.SyncSteps(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Steps synced", activities)
}

// ListActivities: GET /steps?from=2026-11-01&to=2026-11-28
func (c *ActivityController) ListActivities(w http.ResponseWriter, r *http.Request) {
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

	activities, err := c.activityService.ListActivities(r.Context(), authUser.ID, from, to)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Activities fetched", activities)
}
