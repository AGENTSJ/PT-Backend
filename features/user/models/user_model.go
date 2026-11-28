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
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	AuthID    string    `json:"authId"`
	Role      auth.Role `json:"role"`
	Gender    Gender    `json:"gender"`
	CreatedAt time.Time `json:"createdAt"`
}

// CreateUserRequest has no role: new users are always auth.RoleUser, so a
// client can't make itself an admin.
type CreateUserRequest struct {
	Name   string `json:"name"   validate:"notblank,max=100"`
	Email  string `json:"email"  validate:"notblank,email,max=254"`
	AuthID string `json:"authId" validate:"notblank,max=128"`
	Gender Gender `json:"gender" validate:"oneof=male female other"`
}
