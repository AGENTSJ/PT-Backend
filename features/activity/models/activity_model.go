package models

import "time"

// DailyActivity is a user's activity on one date. ActivityDate is the
// client's local date at midnight UTC. There is one per user per date.
type DailyActivity struct {
	ID           int64     `json:"id"`
	UserID       int64     `json:"userId"`
	ActivityDate time.Time `json:"activityDate"`
	Steps        int64     `json:"steps"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// SyncStepsRequest carries the step totals of one or more days, so days the
// app wasn't opened can be sent later. Each date may appear once.
type SyncStepsRequest struct {
	Days []SyncStepsDay `json:"days" validate:"min=1,max=366,unique=Date,dive"`
}

// SyncStepsDay is one day's total steps. Date is the client's local date.
type SyncStepsDay struct {
	Date  string `json:"date"  validate:"notblank,datetime=2006-01-02"`
	Steps int64  `json:"steps" validate:"gte=0,lte=200000"`
}
