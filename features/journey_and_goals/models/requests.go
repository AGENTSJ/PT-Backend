package models

// Dates in requests are the client's local date, as yyyy-MM-dd.

type CreateGoalRequest struct {
	CalorieChangeGoal float64 `json:"calorieChangeGoal" validate:"gte=0,lte=2000"`
	StepGoal          int64   `json:"stepGoal"          validate:"gte=0,lte=100000"`
	TargetWeight      float64 `json:"targetWeight"      validate:"gt=0,lte=700"`
}

type StartJourneyRequest struct {
	StartDate string `json:"startDate" validate:"notblank,datetime=2006-01-02"`
}

type StopJourneyRequest struct {
	TillDate       string `json:"tillDate"       validate:"notblank,datetime=2006-01-02"`
	StoppingReason string `json:"stoppingReason" validate:"notblank,max=500"`
}

type CompleteJourneyRequest struct {
	TillDate string `json:"tillDate" validate:"notblank,datetime=2006-01-02"`
}
