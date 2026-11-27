// Package auth holds the authenticated caller of a request.
//
// An auth middleware puts an AuthUser in the request context; controllers
// read it with UserFromRequest:
//
//	authUser, err := auth.UserFromRequest(r)
//	if err != nil {
//	    httpx.Fail(w, err) // 401
//	    return
//	}
//	foods, err := c.nutritionService.ListFoods(r.Context(), authUser.ID, search)
//
// Today the middleware is user.Authenticate, which loads the user named by the
// X-User-ID header. It will be replaced by JWT verification, which fills the
// same AuthUser from the token's claims, so controllers don't change.
package auth

import (
	"context"
	"net/http"

	"pt/core/apperror"
)

// Role is what a user is allowed to do.
type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)

// AuthUser is the caller of a request, as verified by auth.
type AuthUser struct {
	ID     int64
	AuthID string
	Name   string
	Email  string
	Role   Role
}

type authUserKey struct{}

// WithUser returns a copy of ctx that carries authUser. Only auth middleware
// should call it.
func WithUser(ctx context.Context, authUser *AuthUser) context.Context {
	return context.WithValue(ctx, authUserKey{}, authUser)
}

// UserFromRequest returns the caller set by the auth middleware, or an
// Unauthorized AppError if the route isn't behind it.
func UserFromRequest(r *http.Request) (*AuthUser, error) {
	authUser, ok := r.Context().Value(authUserKey{}).(*AuthUser)
	if !ok {
		return nil, apperror.Unauthorized("Not signed in")
	}
	return authUser, nil
}
