package models

import "time"

// Day is one tracked date of a user, with its meals ordered by Meal.Order.
// DateTime is the date at midnight UTC.
type Day struct {
	ID       int64     `json:"id"`
	UserID   int64     `json:"userId"`
	DateTime time.Time `json:"dateTime"`
	Meals    []*Meal   `json:"meals"`
}
