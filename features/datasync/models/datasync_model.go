package models

import "time"

// SyncDownRequest is the query of GET /datasync/down. Since is the
// ServerTime of the client's last sync-down; empty means the client has
// nothing yet and gets everything.
type SyncDownRequest struct {
	Since string `json:"since" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
}

// SyncDownResponse holds everything of the user's that changed after Since,
// soft-deleted rows included so the client can drop them. ServerTime is the
// database time taken before anything was read; the client sends it back as
// the next Since. Each aggregate adds its list here.
type SyncDownResponse struct {
	ServerTime time.Time `json:"serverTime"`
}

// SyncUpRequest carries the client's records changed since its last sync, one
// list per aggregate. Records are matched by ClientID, then by ID. Each
// aggregate adds its list here; until then an unknown list is rejected.
type SyncUpRequest struct{}

// SyncUpResponse returns, per aggregate, the server ID of every record sent,
// so the client can store IDs of new records. ServerTime is when the upload
// was saved.
type SyncUpResponse struct {
	ServerTime time.Time `json:"serverTime"`
	IDs        SyncUpIDs `json:"ids"`
}

// SyncUpIDs has one list per aggregate of SyncUpRequest.
type SyncUpIDs struct{}

// SyncedID pairs a record's client ID with its server ID.
type SyncedID struct {
	ClientID string `json:"clientId"`
	ID       int64  `json:"id"`
}
