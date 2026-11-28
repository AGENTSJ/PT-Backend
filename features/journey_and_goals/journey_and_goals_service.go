package journeyandgoals

import (
	"context"
	"strings"
	"time"

	"pt/core/apperror"
	. "pt/features/journey_and_goals/models"
)

// JourneyAndGoalsService holds the business logic for goals and journeys.
// Calculations (maintenance calories, progress, badges) stay in the app; the
// server stores the records they are based on.
type JourneyAndGoalsService struct {
	journeyAndGoalsRepo *JourneyAndGoalsRepository
}

func NewJourneyAndGoalsService(journeyAndGoalsRepo *JourneyAndGoalsRepository) *JourneyAndGoalsService {
	return &JourneyAndGoalsService{journeyAndGoalsRepo: journeyAndGoalsRepo}
}

// ---------------------------------------------------------------------------
// Goals
// ---------------------------------------------------------------------------

// CreateGoal saves new goal values and makes them the active goal. Goals are
// locked while a journey is ongoing, because the journey is measured against
// the goal it started with.
func (s *JourneyAndGoalsService) CreateGoal(ctx context.Context, userID int64, req CreateGoalRequest) (*UserGoal, error) {
	journey, err := s.journeyAndGoalsRepo.GetActiveJourney(ctx, userID)
	if err != nil {
		return nil, err
	}
	if journey != nil {
		return nil, apperror.Conflict("Goals are locked while a journey is ongoing")
	}

	g := &UserGoal{
		UserID:            userID,
		CalorieChangeGoal: req.CalorieChangeGoal,
		StepGoal:          req.StepGoal,
		TargetWeight:      req.TargetWeight,
	}
	if err := s.journeyAndGoalsRepo.CreateGoal(ctx, g); err != nil {
		return nil, err
	}
	return g, nil
}

// GetActiveGoal returns nil if the user has no goal yet.
func (s *JourneyAndGoalsService) GetActiveGoal(ctx context.Context, userID int64) (*UserGoal, error) {
	return s.journeyAndGoalsRepo.GetActiveGoal(ctx, userID)
}

// GetGoalOn returns the goal the user had on date: their latest goal created
// by the end of that day (UTC), or nil if there is none.
func (s *JourneyAndGoalsService) GetGoalOn(ctx context.Context, userID int64, date time.Time) (*UserGoal, error) {
	return s.journeyAndGoalsRepo.GetGoalBefore(ctx, userID, date.AddDate(0, 0, 1))
}

func (s *JourneyAndGoalsService) ListGoals(ctx context.Context, userID int64) ([]*UserGoal, error) {
	return s.journeyAndGoalsRepo.ListGoals(ctx, userID)
}

// ---------------------------------------------------------------------------
// Journeys
// ---------------------------------------------------------------------------

// StartJourney starts an ongoing journey measured against the user's active
// goal. A user can have only one ongoing journey.
func (s *JourneyAndGoalsService) StartJourney(ctx context.Context, userID int64, req StartJourneyRequest) (*Journey, error) {
	startDate, err := parseDate("startDate", req.StartDate)
	if err != nil {
		return nil, err
	}

	active, err := s.journeyAndGoalsRepo.GetActiveJourney(ctx, userID)
	if err != nil {
		return nil, err
	}
	if active != nil {
		return nil, apperror.Conflict("A journey is already ongoing")
	}

	goal, err := s.journeyAndGoalsRepo.GetActiveGoal(ctx, userID)
	if err != nil {
		return nil, err
	}
	if goal == nil {
		return nil, apperror.Conflict("Set a goal before starting a journey")
	}

	j := &Journey{
		UserID:       userID,
		StartDate:    startDate,
		JourneyState: JourneyStateOnGoing,
		Goal:         *goal,
	}
	if err := s.journeyAndGoalsRepo.CreateJourney(ctx, j); err != nil {
		return nil, err
	}
	// Reload so the response includes StartPhysicalProfile, like every other journey read.
	return s.journeyAndGoalsRepo.GetJourney(ctx, userID, j.ID)
}

// GetActiveJourney returns nil if the user has no ongoing journey.
func (s *JourneyAndGoalsService) GetActiveJourney(ctx context.Context, userID int64) (*Journey, error) {
	return s.journeyAndGoalsRepo.GetActiveJourney(ctx, userID)
}

func (s *JourneyAndGoalsService) ListJourneys(ctx context.Context, userID int64) ([]*Journey, error) {
	return s.journeyAndGoalsRepo.ListJourneys(ctx, userID)
}

// StopJourney ends an ongoing journey as Failed, with the user's reason.
func (s *JourneyAndGoalsService) StopJourney(ctx context.Context, userID, id int64, req StopJourneyRequest) (*Journey, error) {
	reason := strings.TrimSpace(req.StoppingReason)
	return s.endJourney(ctx, userID, id, JourneyStateFailed, req.TillDate, &reason)
}

// CompleteJourney ends an ongoing journey as Succeeded. The app decides when
// the goal is reached.
func (s *JourneyAndGoalsService) CompleteJourney(ctx context.Context, userID, id int64, req CompleteJourneyRequest) (*Journey, error) {
	return s.endJourney(ctx, userID, id, JourneyStateSucceeded, req.TillDate, nil)
}

func (s *JourneyAndGoalsService) endJourney(ctx context.Context, userID, id int64, state JourneyState, tillDateText string, reason *string) (*Journey, error) {
	tillDate, err := parseDate("tillDate", tillDateText)
	if err != nil {
		return nil, err
	}

	j, err := s.journeyAndGoalsRepo.GetJourney(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if j.JourneyState != JourneyStateOnGoing {
		return nil, apperror.Conflict("Journey has already ended")
	}
	if tillDate.Before(j.StartDate) {
		return nil, apperror.Validation(map[string]string{"tillDate": "must not be before the start date"})
	}

	j.JourneyState = state
	j.TillDate = &tillDate
	j.StoppingReason = reason
	if err := s.journeyAndGoalsRepo.EndJourney(ctx, j); err != nil {
		return nil, err
	}
	return j, nil
}

// DeleteJourney removes an ended journey. An ongoing journey must be stopped
// first.
func (s *JourneyAndGoalsService) DeleteJourney(ctx context.Context, userID, id int64) error {
	j, err := s.journeyAndGoalsRepo.GetJourney(ctx, userID, id)
	if err != nil {
		return err
	}
	if j.JourneyState == JourneyStateOnGoing {
		return apperror.Conflict("Stop the journey before removing it")
	}
	return s.journeyAndGoalsRepo.DeleteJourney(ctx, userID, id)
}

// parseDate parses a yyyy-MM-dd request field (already checked by the
// validator) to midnight UTC.
func parseDate(field, value string) (time.Time, error) {
	t, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, apperror.Validation(map[string]string{field: "must be a date (yyyy-MM-dd)"})
	}
	return t, nil
}
