package activity

import (
	"context"
	"fmt"
	"time"

	"pt/core/apperror"
	. "pt/features/activity/models"
)

// maxActivityRange is the longest date range ListActivities returns, in days.
const maxActivityRange = 366

// ActivityService holds the business logic for daily activities.
type ActivityService struct {
	activityRepo *ActivityRepository
}

// ActivityServiceInstance is the one ActivityService the app uses; other features
// import it instead of building their own.
var ActivityServiceInstance = &ActivityService{activityRepo: activityRepository}

// SyncSteps saves the step totals the client sends, one per date, overwriting
// what is stored for those dates. It returns the saved activities in request
// order.
func (s *ActivityService) SyncSteps(ctx context.Context, userID int64, req SyncStepsRequest) ([]*DailyActivity, error) {
	activities := make([]*DailyActivity, len(req.Days))
	for i, d := range req.Days {
		// The validator has checked the format; this only converts it.
		date, err := time.Parse(time.DateOnly, d.Date)
		if err != nil {
			return nil, apperror.Validation(map[string]string{
				fmt.Sprintf("days[%d].date", i): "must be a date (yyyy-MM-dd)",
			})
		}
		activities[i] = &DailyActivity{UserID: userID, ActivityDate: date, Steps: d.Steps}
	}
	if err := s.activityRepo.UpsertSteps(ctx, userID, activities); err != nil {
		return nil, err
	}
	return activities, nil
}

// ListActivities returns the synced activities from from to to (inclusive).
func (s *ActivityService) ListActivities(ctx context.Context, userID int64, from, to time.Time) ([]*DailyActivity, error) {
	if to.Before(from) {
		return nil, apperror.BadRequest("to must not be before from")
	}
	if to.Sub(from) >= maxActivityRange*24*time.Hour {
		return nil, apperror.BadRequest(fmt.Sprintf("Date range must be at most %d days", maxActivityRange))
	}
	return s.activityRepo.ListActivities(ctx, userID, from, to)
}
