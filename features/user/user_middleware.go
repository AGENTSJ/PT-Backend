package user

import (
	"errors"
	"net/http"
	"strconv"

	"pt/core/apperror"
	"pt/core/auth"
	"pt/core/httpx"
)

// Authenticate puts the caller's auth.AuthUser in the request context and
// rejects the request with 401 if there is none.
//
// Temporary: it loads the user named by the X-User-ID header. It will be
// replaced by JWT verification, which builds the same AuthUser from the
// token's claims without a database lookup.
func Authenticate(next http.Handler) http.Handler {
	userService := NewUserService(NewUserRepository())

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.Header.Get("X-User-ID"), 10, 64)
		if err != nil || id <= 0 {
			httpx.Fail(w, apperror.Unauthorized("Missing or invalid X-User-ID header"))
			return
		}

		u, err := userService.GetByID(r.Context(), id)
		var appErr *apperror.AppError
		if errors.As(err, &appErr) && appErr.Code == apperror.CodeNotFound {
			httpx.Fail(w, apperror.Unauthorized("Unknown user"))
			return
		}
		if err != nil {
			httpx.Fail(w, err)
			return
		}

		authUser := &auth.AuthUser{ID: u.ID, AuthID: u.AuthID, Name: u.Name, Email: u.Email, Role: u.Role}
		next.ServeHTTP(w, r.WithContext(auth.WithUser(r.Context(), authUser)))
	})
}
