package models

import (
	"time"

	"pt/core/auth"
)

type Gender string

const (
	GenderMale   Gender = "male"
	GenderFemale Gender = "female"
	GenderOther  Gender = "other"
)

// User is an app user. AuthID is the user's ID at the auth provider.
type User struct {
	ID     int64     `json:"id"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
	AuthID string    `json:"authId"`
	Role   auth.Role `json:"role"`
	Gender Gender    `json:"gender"`
	// DateOfBirth is a date at midnight UTC. Users created before it was
	// collected have none.
	DateOfBirth *time.Time `json:"dateOfBirth"`
	CreatedAt   time.Time  `json:"createdAt"`
}

// RegisterUserRequest is the body of POST /user/me. There's no authId: it is
// the verified token's subject, so a client can't register as someone else.
// There's no role either: new users are always auth.RoleUser, so a client
// can't make itself an admin.
type RegisterUserRequest struct {
	Name   string `json:"name"   validate:"notblank,max=100"`
	Email  string `json:"email"  validate:"notblank,email,max=254"`
	Gender Gender `json:"gender" validate:"oneof=male female other"`
	// DateOfBirth is yyyy-MM-dd and must be in the past.
	DateOfBirth string `json:"dateOfBirth" validate:"notblank,datetime=2006-01-02"`
}

// UpdateUserRequest replaces the editable details of the signed-in user.
// Email and AuthID come from the auth provider and can't be changed here.
type UpdateUserRequest struct {
	Name   string `json:"name"   validate:"notblank,max=100"`
	Gender Gender `json:"gender" validate:"oneof=male female other"`
	// DateOfBirth is yyyy-MM-dd and must be in the past.
	DateOfBirth string `json:"dateOfBirth" validate:"notblank,datetime=2006-01-02"`
}
