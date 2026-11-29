package advices

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/advices/models"
)

type AdvicesController struct {
	advicesService *AdvicesService
}

// AdvicesControllerInstance is the one AdvicesController the app uses.
var AdvicesControllerInstance = &AdvicesController{advicesService: AdvicesServiceInstance}

func (c *AdvicesController) CreateAdvice(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req CreateAdviceRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	advice, err := c.advicesService.CreateAdvice(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "Advice added", advice)
}

func (c *AdvicesController) ListAdvices(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	advices, err := c.advicesService.ListAdvices(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Advices fetched", advices)
}

func (c *AdvicesController) UpdateAdviceStatus(w http.ResponseWriter, r *http.Request) {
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
	var req UpdateAdviceStatusRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	advice, err := c.advicesService.UpdateAdviceStatus(r.Context(), authUser.ID, id, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Advice status updated", advice)
}

func (c *AdvicesController) DeleteAdvice(w http.ResponseWriter, r *http.Request) {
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
	if err := c.advicesService.DeleteAdvice(r.Context(), authUser.ID, id); err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Advice removed", nil)
}
