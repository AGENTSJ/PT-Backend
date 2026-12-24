package datasync

import (
	"context"
	"strings"
	"time"

	"pt/core/apperror"
	. "pt/features/datasync/models"
)

// datasyncOverlap is how far before Since sync-down looks. updated_at is the
// time a statement ran, not when its transaction committed, so a row written
// just before the last sync's ServerTime may have committed just after that
// sync read. Sending a little extra is harmless: applying a record twice on
// the client changes nothing.
const datasyncOverlap = 2 * time.Minute

// DatasyncService holds the business logic for the bulk sync.
type DatasyncService struct {
	datasyncRepo *DatasyncRepository
}

// DatasyncServiceInstance is the one DatasyncService the app uses.
var DatasyncServiceInstance = &DatasyncService{datasyncRepo: datasyncRepository}

// SyncDown returns userID's records changed after req.Since (all of them
// when it is empty). ServerTime is taken before any read, so nothing written
// during the read is skipped by the next sync.
func (s *DatasyncService) SyncDown(ctx context.Context, userID int64, req SyncDownRequest) (*SyncDownResponse, error) {
	var since *time.Time
	if req.Since != "" {
		// The validator has checked the format; this only converts it.
		t, err := time.Parse(time.RFC3339, req.Since)
		if err != nil {
			return nil, apperror.Validation(map[string]string{"since": "must be a date and time (RFC 3339)"})
		}
		t = t.Add(-datasyncOverlap)
		since = &t
	}
	serverTime, err := s.datasyncRepo.ServerTime(ctx)
	if err != nil {
		return nil, err
	}

	res := &SyncDownResponse{ServerTime: serverTime}
	if res.Foods, err = s.datasyncRepo.ListFoods(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Workouts, err = s.datasyncRepo.ListWorkouts(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.WorkoutNotes, err = s.datasyncRepo.ListWorkoutNotes(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.PercentageDrops, err = s.datasyncRepo.ListPercentageDrops(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Sets, err = s.datasyncRepo.ListSets(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Routines, err = s.datasyncRepo.ListRoutines(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Days, err = s.datasyncRepo.ListDays(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Sessions, err = s.datasyncRepo.ListSessions(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.User, err = s.datasyncRepo.GetUser(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Goals, err = s.datasyncRepo.ListGoals(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Profiles, err = s.datasyncRepo.ListProfiles(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.ActiveGoal, res.ActiveProfile, err = s.datasyncRepo.GetActivePointers(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Journeys, err = s.datasyncRepo.ListJourneys(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Advices, err = s.datasyncRepo.ListAdvices(ctx, userID, since); err != nil {
		return nil, err
	}
	if res.Activities, err = s.datasyncRepo.ListActivities(ctx, userID, since); err != nil {
		return nil, err
	}
	return res, nil
}

// SyncUp saves the records userID sent and returns their server IDs.
func (s *DatasyncService) SyncUp(ctx context.Context, userID int64, recs SyncRecords) (*SyncUpResponse, error) {
	lowerClientIDs(&recs)
	ids, err := s.datasyncRepo.SaveRecords(ctx, userID, &recs)
	if err != nil {
		return nil, err
	}
	serverTime, err := s.datasyncRepo.ServerTime(ctx)
	if err != nil {
		return nil, err
	}
	return &SyncUpResponse{ServerTime: serverTime, IDs: *ids}, nil
}

// lowerClientIDs lower-cases every client ID in recs, so they compare equal
// to the ones the server returns whatever case the client used.
func lowerClientIDs(recs *SyncRecords) {
	for _, f := range recs.Foods {
		lowerID(f.ClientID)
	}
	for _, w := range recs.Workouts {
		lowerID(w.ClientID)
	}
	for _, n := range recs.WorkoutNotes {
		lowerRef(&n.Workout)
	}
	for _, d := range recs.PercentageDrops {
		lowerRef(&d.Workout)
	}
	for _, s := range recs.Sets {
		lowerID(s.ClientID)
		lowerRef(&s.Workout)
	}
	for _, rt := range recs.Routines {
		lowerID(rt.ClientID)
		for i := range rt.Workouts {
			lowerRef(&rt.Workouts[i])
		}
	}
	for _, d := range recs.Days {
		for i := range d.Meals {
			for j := range d.Meals[i].LoggedFoods {
				lowerID(d.Meals[i].LoggedFoods[j].ClientID)
				lowerRef(&d.Meals[i].LoggedFoods[j].Food)
			}
		}
	}
	for _, s := range recs.Sessions {
		for i := range s.Workouts {
			lowerRef(&s.Workouts[i])
		}
	}
	for _, g := range recs.Goals {
		lowerID(g.ClientID)
	}
	for _, p := range recs.Profiles {
		lowerID(p.ClientID)
	}
	for _, j := range recs.Journeys {
		lowerID(j.ClientID)
		lowerRef(&j.Goal)
	}
	for _, a := range recs.Advices {
		lowerID(a.ClientID)
	}
	if recs.ActiveGoal != nil {
		lowerRef(recs.ActiveGoal)
	}
	if recs.ActiveProfile != nil {
		lowerRef(recs.ActiveProfile)
	}
}

func lowerID(id *string) {
	if id != nil {
		*id = strings.ToLower(*id)
	}
}

func lowerRef(ref *EntityRef) {
	lowerID(ref.ClientID)
}
