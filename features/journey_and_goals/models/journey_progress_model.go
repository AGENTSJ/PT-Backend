package models

import (
	"time"

	usermodels "pt/features/user/models"
)

// JourneyMode is how a journey is measured: a cut or bulk accumulates calorie
// change towards the goal weight; maintenance counts days eaten near
// maintenance.
type JourneyMode string

const (
	JourneyModeCut         JourneyMode = "cut"
	JourneyModeBulk        JourneyMode = "bulk"
	JourneyModeMaintenance JourneyMode = "maintenance"
)

// JourneyProgress is computed on every read and never stored. It covers the
// journey's logged days: days from StartDate to TillDate (or onwards while
// OnGoing) with at least one food logged.
//
// CaloriesChangeAchieved is the summed daily deficit (cut) or surplus (bulk)
// against maintenance; always 0 for maintenance. StepsWalked is the summed
// synced steps of the logged days. AdheredDays counts logged days within
// MaintenanceAdherencePercent of maintenance (used by maintenance journeys).
//
// Mode is nil only when no start weight is known (no physical profile).
// CaloriesChangeAchieved and AdheredDays are nil when a logged day's
// maintenance can't be computed: no date of birth or no physical profile.
type JourneyProgress struct {
	Mode                   *JourneyMode `json:"mode"`
	LoggedDays             int          `json:"loggedDays"`
	CaloriesChangeAchieved *float64     `json:"caloriesChangeAchieved"`
	StepsWalked            int64        `json:"stepsWalked"`
	AdheredDays            *int         `json:"adheredDays"`
}

// JourneyDay is what one logged day contributes to journey progress: the
// macros eaten (grams), the synced steps (0 if none), and the user's body on
// that day. Weight and Height are nil only when the user has no physical
// profile; DateOfBirth is nil for users created before it was collected.
type JourneyDay struct {
	Date         time.Time
	Protein      float64
	Carbohydrate float64
	Fat          float64
	Steps        int64
	Weight       *float64
	Height       *float64
	Gender       usermodels.Gender
	DateOfBirth  *time.Time
}
