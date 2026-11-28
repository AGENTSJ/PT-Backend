package models

import (
	"time"

	physicalprofilemodels "pt/features/user_physical_profile/models"
)

// Journey is a period in which the user works towards Goal. Progress isn't
// stored: the server computes it on every read from the user's logged days
// between StartDate and TillDate (or onwards while OnGoing).
//
// StartDate and TillDate are dates at midnight UTC. TillDate is nil while the
// journey is OnGoing. StoppingReason is set only when it was stopped (Failed).
// StartPhysicalProfile (from the user_physical_profile feature) is the user's profile on StartDate:
// their latest profile created by the end of that day (UTC), or nil if they
// had none yet.
type Journey struct {
	ID                   int64                                      `json:"id"`
	UserID               int64                                      `json:"userId"`
	StartDate            time.Time                                  `json:"startDate"`
	TillDate             *time.Time                                 `json:"tillDate"`
	StoppingReason       *string                                    `json:"stoppingReason"`
	JourneyState         JourneyState                               `json:"journeyState"`
	Goal                 UserGoal                                   `json:"goal"`
	StartPhysicalProfile *physicalprofilemodels.UserPhysicalProfile `json:"startPhysicalProfile"`
	Progress             JourneyProgress                            `json:"progress"`
}
