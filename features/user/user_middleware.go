package user

import (
	"errors"
	"net/http"

	"pt/core/apperror"
	"pt/core/auth"
	"pt/core/httpx"
)

// Authenticate verifies the request's Auth0 bearer token, loads the user
// whose auth_id is the token's subject, and puts the caller's auth.AuthUser
// in the request context. An invalid token is 401 UNAUTHORIZED; a valid token
// with no user yet is 403 USER_NOT_REGISTERED (the client then calls
// POST /user/me).
func Authenticate(next http.Handler) http.Handler {
	userService := NewUserService(NewUserRepository())

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject, err := auth.SubjectFromRequest(r)
		if err != nil {
			httpx.Fail(w, err)
			return
		}

		u, err := userService.GetByAuthID(r.Context(), subject)
		var appErr *apperror.AppError
		if errors.As(err, &appErr) && appErr.Code == apperror.CodeNotFound {
			httpx.Fail(w, apperror.NotRegistered("Complete registration first"))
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

// RequireToken lets through requests with a valid Auth0 token, whether or not
// its user is registered, and puts the token's subject in the context (read it
// with auth.SubjectFromContext). It guards POST /user/me.
func RequireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject, err := auth.SubjectFromRequest(r)
		if err != nil {
			httpx.Fail(w, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.WithSubject(r.Context(), subject)))
	})
}
