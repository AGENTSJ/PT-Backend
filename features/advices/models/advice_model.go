package models

import "time"

// Advice is a piece of coaching advice for a user: what to do (Description),
// when it applies (Conditions) and whether it worked (Status).
type Advice struct {
	ID          int64          `json:"id"`
	UserID      int64          `json:"userId"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Conditions  string         `json:"conditions"`
	Category    AdviceCategory `json:"category"`
	Status      AdviceStatus   `json:"status"`
	CreatedAt   time.Time      `json:"createdAt"`
}
