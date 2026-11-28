package models

// JourneyState is where a journey is in its life: OnGoing until the user
// stops it (Failed) or completes it (Succeeded).
type JourneyState string

const (
	JourneyStateOnGoing   JourneyState = "OnGoing"
	JourneyStateFailed    JourneyState = "Failed"
	JourneyStateSucceeded JourneyState = "Succeeded"
)
