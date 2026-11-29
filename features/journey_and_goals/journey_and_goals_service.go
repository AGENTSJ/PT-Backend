package journeyandgoals

import (
	"context"
	"math"
	"strings"
	"time"

	"pt/core/apperror"
	"pt/features/activity"
	activitymodels "pt/features/activity/models"
	. "pt/features/journey_and_goals/models"
	usermodels "pt/features/user/models"
)

// JourneyAndGoalsService holds the business logic for goals and journeys.
// Journey progress (calories changed, steps walked) is computed here on every
// read; badges and percentages stay in the app.
type JourneyAndGoalsService struct {
	journeyAndGoalsRepo *JourneyAndGoalsRepository
	activityService     *activity.ActivityService
}

// JourneyAndGoalsServiceInstance is the one JourneyAndGoalsService the app
// uses. Logging a journey syncs steps through the shared activity service.
var JourneyAndGoalsServiceInstance = &JourneyAndGoalsService{journeyAndGoalsRepo: journeyAndGoalsRepository, activityService: activity.ActivityServiceInstance}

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
	j, err = s.journeyAndGoalsRepo.GetJourney(ctx, userID, j.ID)
	if err != nil {
		return nil, err
	}
	if err := s.setProgress(ctx, userID, []*Journey{j}); err != nil {
		return nil, err
	}
	return j, nil
}

// GetActiveJourney returns nil if the user has no ongoing journey.
func (s *JourneyAndGoalsService) GetActiveJourney(ctx context.Context, userID int64) (*Journey, error) {
	j, err := s.journeyAndGoalsRepo.GetActiveJourney(ctx, userID)
	if err != nil || j == nil {
		return nil, err
	}
	if err := s.setProgress(ctx, userID, []*Journey{j}); err != nil {
		return nil, err
	}
	return j, nil
}

func (s *JourneyAndGoalsService) ListJourneys(ctx context.Context, userID int64) ([]*Journey, error) {
	journeys, err := s.journeyAndGoalsRepo.ListJourneys(ctx, userID)
	if err != nil {
		return nil, err
	}
	if err := s.setProgress(ctx, userID, journeys); err != nil {
		return nil, err
	}
	return journeys, nil
}

// LogJourney syncs the steps the client sends (any dates, like
// ActivityService.SyncSteps) and returns the ongoing journey with its
// progress recomputed. Nothing journey-specific is stored: progress always
// comes from the logged days.
func (s *JourneyAndGoalsService) LogJourney(ctx context.Context, userID int64, req activitymodels.SyncStepsRequest) (*Journey, error) {
	j, err := s.journeyAndGoalsRepo.GetActiveJourney(ctx, userID)
	if err != nil {
		return nil, err
	}
	if j == nil {
		return nil, apperror.Conflict("No journey is ongoing")
	}
	if _, err := s.activityService.SyncSteps(ctx, userID, req); err != nil {
		return nil, err
	}
	if err := s.setProgress(ctx, userID, []*Journey{j}); err != nil {
		return nil, err
	}
	return j, nil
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
	if err := s.setProgress(ctx, userID, []*Journey{j}); err != nil {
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

// ---------------------------------------------------------------------------
// Journey progress
// ---------------------------------------------------------------------------

// Same values as the app.
const (
	// A goal within this many kg of the start weight is a maintenance journey.
	maintenanceWeightToleranceKg = 0.5
	// A day within this percentage of maintenance counts as adhered.
	maintenanceAdherencePercent = 10
)

// setProgress computes Progress for each of userID's journeys, loading the
// days they cover in one query.
func (s *JourneyAndGoalsService) setProgress(ctx context.Context, userID int64, journeys []*Journey) error {
	if len(journeys) == 0 {
		return nil
	}
	from := journeys[0].StartDate
	var to *time.Time // nil: no end, needed while a journey is ongoing
	ongoing := false
	for _, j := range journeys {
		if j.StartDate.Before(from) {
			from = j.StartDate
		}
		if j.TillDate == nil {
			ongoing = true
		} else if to == nil || j.TillDate.After(*to) {
			to = j.TillDate
		}
	}
	if ongoing {
		to = nil
	}

	days, err := s.journeyAndGoalsRepo.ListJourneyDays(ctx, userID, from, to)
	if err != nil {
		return err
	}
	for _, j := range journeys {
		j.Progress = journeyProgress(j, days)
	}
	return nil
}

// journeyProgress computes j's progress from days (oldest first; may include
// days outside j). See JourneyProgress.
func journeyProgress(j *Journey, days []JourneyDay) JourneyProgress {
	var logged []JourneyDay
	for _, d := range days {
		if d.Date.Before(j.StartDate) || (j.TillDate != nil && d.Date.After(*j.TillDate)) {
			continue
		}
		logged = append(logged, d)
	}

	p := JourneyProgress{LoggedDays: len(logged)}
	for _, d := range logged {
		p.StepsWalked += d.Steps
	}

	// The mode is fixed by the weight the journey started at. Without a
	// profile on the start date, the first logged day's weight is used.
	var startWeight *float64
	if j.StartPhysicalProfile != nil {
		startWeight = &j.StartPhysicalProfile.Weight
	} else if len(logged) > 0 {
		startWeight = logged[0].Weight
	}
	if startWeight == nil {
		return p // no physical profile at all
	}
	mode := journeyMode(*startWeight, j.Goal)
	p.Mode = &mode

	var caloriesChange float64
	adheredDays := 0
	for _, d := range logged {
		maintenance, ok := maintenanceCalories(d)
		if !ok {
			return p // calories and adherence stay nil
		}
		eaten := dayCalories(d)
		switch mode {
		case JourneyModeCut:
			caloriesChange += maintenance - eaten
		case JourneyModeBulk:
			caloriesChange += eaten - maintenance
		}
		if maintenance > 0 && math.Abs(eaten-maintenance)/maintenance*100 <= maintenanceAdherencePercent {
			adheredDays++
		}
	}
	p.CaloriesChangeAchieved = &caloriesChange
	p.AdheredDays = &adheredDays
	return p
}

// journeyMode is maintenance when the goal weight is about the start weight
// or there is no calorie change goal; otherwise a cut or bulk towards the
// goal weight.
func journeyMode(startWeight float64, goal UserGoal) JourneyMode {
	if math.Abs(goal.TargetWeight-startWeight) <= maintenanceWeightToleranceKg || goal.CalorieChangeGoal == 0 {
		return JourneyModeMaintenance
	}
	if goal.TargetWeight < startWeight {
		return JourneyModeCut
	}
	return JourneyModeBulk
}

// dayCalories is the kcal eaten on d: protein and carbohydrate give 4 kcal/g
// and fat 9 kcal/g, as in the nutrition feature. Fiber is not counted.
func dayCalories(d JourneyDay) float64 {
	return 4*d.Protein + 4*d.Carbohydrate + 9*d.Fat
}

// maintenanceCalories is the kcal the user burns on d, as in the app:
// BMR (Mifflin-St Jeor) + 150 NEAT + thermic effect of food + walking (steps,
// at least 3500, at 0.5 s per step and 3 kcal per minute). ok is false when
// the user has no date of birth or no physical profile.
func maintenanceCalories(d JourneyDay) (kcal float64, ok bool) {
	if d.Weight == nil || d.Height == nil || d.DateOfBirth == nil {
		return 0, false
	}
	age := float64(ageOn(*d.DateOfBirth, d.Date))
	bmr := 10*(*d.Weight) + 6.25*(*d.Height) - 5*age
	if d.Gender == usermodels.GenderMale {
		bmr += 5
	} else {
		bmr -= 161
	}

	const neat = 150
	// kcal per gram eaten: about 30% of protein's 4, 10% of carbohydrate's 4
	// and 3% of fat's 9.
	thermicEffect := 1.2*d.Protein + 0.4*d.Carbohydrate + 0.27*d.Fat

	steps := max(d.Steps, 3500)
	walkingMinutes := (steps + 1) / 2 / 60 // seconds (rounded) to whole minutes
	return bmr + neat + thermicEffect + float64(walkingMinutes)*3, true
}

// ageOn is the age in whole years, on date, of someone born on dateOfBirth.
func ageOn(dateOfBirth, date time.Time) int {
	age := date.Year() - dateOfBirth.Year()
	if date.Month() < dateOfBirth.Month() || (date.Month() == dateOfBirth.Month() && date.Day() < dateOfBirth.Day()) {
		age--
	}
	return age
}
