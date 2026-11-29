package userphysicalprofile

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/user_physical_profile/models"
)

// UserPhysicalProfileController's "active" and "on/{date}" endpoints return null data
// (200) when the user has no profile yet: that is a normal state, not an error.
type UserPhysicalProfileController struct {
	userPhysicalProfileService *UserPhysicalProfileService
}

// UserPhysicalProfileControllerInstance is the one UserPhysicalProfileController the app uses.
var UserPhysicalProfileControllerInstance = &UserPhysicalProfileController{userPhysicalProfileService: UserPhysicalProfileServiceInstance}

func (c *UserPhysicalProfileController) CreatePhysicalProfile(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req CreatePhysicalProfileRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	p, err := c.userPhysicalProfileService.CreatePhysicalProfile(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Physical profile saved", p)
}

func (c *UserPhysicalProfileController) ListPhysicalProfiles(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	profiles, err := c.userPhysicalProfileService.ListPhysicalProfiles(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Physical profiles fetched", profiles)
}

func (c *UserPhysicalProfileController) GetActivePhysicalProfile(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	p, err := c.userPhysicalProfileService.GetActivePhysicalProfile(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Physical profile fetched", p)
}

// GetPhysicalProfileOn: GET /physical-profiles/on/2026-11-27
func (c *UserPhysicalProfileController) GetPhysicalProfileOn(w http.ResponseWriter, r *http.Request) {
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
	p, err := c.userPhysicalProfileService.GetPhysicalProfileOn(r.Context(), authUser.ID, date)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Physical profile fetched", p)
}
