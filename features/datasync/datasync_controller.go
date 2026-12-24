package datasync

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/datasync/models"
)

// datasyncMaxUpload is the largest sync-up body. An upload carries every
// change since the last sync, which can be weeks of logs, so it is well over
// the usual 1 MB.
const datasyncMaxUpload = 10 << 20

type DatasyncController struct {
	datasyncService *DatasyncService
}

// DatasyncControllerInstance is the one DatasyncController the app uses.
var DatasyncControllerInstance = &DatasyncController{datasyncService: DatasyncServiceInstance}

// SyncDown: GET /down?since=2026-12-24T10:00:00Z. Without since it returns
// everything the user has.
func (c *DatasyncController) SyncDown(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req SyncDownRequest
	if err := httpx.DecodeQuery(r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	res, err := c.datasyncService.SyncDown(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Synced down", res)
}

// SyncUp: POST /up with the records changed on the device since its last
// sync. Run it after SyncDown.
func (c *DatasyncController) SyncUp(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req SyncUpRequest
	if err := httpx.DecodeMax(w, r, &req, datasyncMaxUpload); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	res, err := c.datasyncService.SyncUp(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "Synced up", res)
}
