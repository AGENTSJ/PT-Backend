package user

import (
	"net/http"

	"pt/core/auth"
	"pt/core/httpx"
	"pt/core/validate"
	. "pt/features/user/models"
)

type UserController struct {
	userService *UserService
}

// UserControllerInstance is the one UserController the app uses.
var UserControllerInstance = &UserController{userService: UserServiceInstance}

// Register: POST /me. Creates the user for the signed-in Auth0 account; the
// auth ID is the token's subject, never the body.
func (c *UserController) Register(w http.ResponseWriter, r *http.Request) {
	subject, err := auth.SubjectFromContext(r.Context())
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req RegisterUserRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	u, err := c.userService.Register(r.Context(), subject, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusCreated, "User registered", u)
}

// GetMe: GET /me. The signed-in user.
func (c *UserController) GetMe(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}

	u, err := c.userService.GetByID(r.Context(), authUser.ID)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "User fetched", u)
}

// UpdateMe: PUT /me. Changes the signed-in user's name, gender and date of birth.
func (c *UserController) UpdateMe(w http.ResponseWriter, r *http.Request) {
	authUser, err := auth.UserFromRequest(r)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	var req UpdateUserRequest
	if err := httpx.Decode(w, r, &req); err != nil {
		httpx.Fail(w, err)
		return
	}
	if err := validate.Struct(req); err != nil {
		httpx.Fail(w, err)
		return
	}

	u, err := c.userService.Update(r.Context(), authUser.ID, req)
	if err != nil {
		httpx.Fail(w, err)
		return
	}
	httpx.OK(w, http.StatusOK, "User updated", u)
}
