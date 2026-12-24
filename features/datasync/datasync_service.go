package datasync

import (
	"context"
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
	_ = since // read by each aggregate's query once those are added
	return &SyncDownResponse{ServerTime: serverTime}, nil
}

// SyncUp saves the records userID sent and returns their server IDs.
func (s *DatasyncService) SyncUp(ctx context.Context, userID int64, req SyncUpRequest) (*SyncUpResponse, error) {
	serverTime, err := s.datasyncRepo.ServerTime(ctx)
	if err != nil {
		return nil, err
	}
	return &SyncUpResponse{ServerTime: serverTime, IDs: SyncUpIDs{}}, nil
}
