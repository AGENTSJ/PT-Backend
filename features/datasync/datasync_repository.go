package datasync

import (
	"context"
	"time"

	"pt/core/apperror"
	"pt/db"
)

// DatasyncRepository holds all SQL for the bulk sync. It reads and writes
// every synced feature's tables with its own queries, so one upload is one
// transaction without sharing transactions across features. Every query is
// scoped to one user.
type DatasyncRepository struct{}

// datasyncRepository is the one DatasyncRepository the app uses.
var datasyncRepository = &DatasyncRepository{}

// ServerTime returns the database's current time. updated_at is set by the
// database clock, so sync compares against this, never the app server's.
func (r *DatasyncRepository) ServerTime(ctx context.Context) (time.Time, error) {
	var now time.Time
	err := db.Main.QueryRowContext(ctx, `SELECT TODATETIMEOFFSET(SYSUTCDATETIME(), 0)`).Scan(&now)
	if err != nil {
		return time.Time{}, apperror.FromDB(err, "Sync")
	}
	return now, nil
}
