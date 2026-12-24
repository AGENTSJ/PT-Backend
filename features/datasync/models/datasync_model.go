package models

import "time"

// SyncDownRequest is the query of GET /datasync/down. Since is the
// ServerTime of the client's last sync-down; empty means the client has
// nothing yet and gets everything.
type SyncDownRequest struct {
	Since string `json:"since" validate:"omitempty,datetime=2006-01-02T15:04:05Z07:00"`
}

// SyncRecords holds one list per synced aggregate. Sync-down fills it with
// what changed on the server, soft-deleted rows included so the client can
// drop them; sync-up (POST /datasync/up) sends it with what changed on the
// device. The record types are the same both ways.
type SyncRecords struct {
	Foods           []*FoodRecord           `json:"foods"           validate:"max=5000,dive"`
	Workouts        []*WorkoutRecord        `json:"workouts"        validate:"max=5000,dive"`
	WorkoutNotes    []*WorkoutNoteRecord    `json:"workoutNotes"    validate:"max=5000,dive"`
	PercentageDrops []*PercentageDropRecord `json:"percentageDrops" validate:"max=5000,dive"`
	Sets            []*SetRecord            `json:"sets"            validate:"max=5000,dive"`
	Routines        []*RoutineRecord        `json:"routines"        validate:"max=5000,dive"`
	Days            []*DayRecord            `json:"days"            validate:"max=5000,unique=Date,dive"`
	Sessions        []*SessionRecord        `json:"sessions"        validate:"max=5000,unique=Date,dive"`
	Goals           []*GoalRecord           `json:"goals"           validate:"max=5000,dive"`
	Profiles        []*ProfileRecord        `json:"profiles"        validate:"max=5000,dive"`
	Journeys        []*JourneyRecord        `json:"journeys"        validate:"max=5000,dive"`
	Advices         []*AdviceRecord         `json:"advices"         validate:"max=5000,dive"`
	Activities      []*ActivityRecord       `json:"activities"      validate:"max=5000,unique=Date,dive"`
	// ActiveGoal and ActiveProfile point at the user's current goal and
	// physical profile; nil when unchanged (or, down, when there is none).
	ActiveGoal    *EntityRef  `json:"activeGoal"`
	ActiveProfile *EntityRef  `json:"activeProfile"`
	User          *UserRecord `json:"user"`
}

// SyncDownResponse is SyncRecords plus ServerTime: the database time taken
// before anything was read, which the client sends back as the next Since.
type SyncDownResponse struct {
	ServerTime time.Time `json:"serverTime"`
	SyncRecords
}

// SyncUpResponse returns, per aggregate, the server ID of every record sent,
// so the client can store the IDs of new records. ServerTime is when the
// upload was saved.
type SyncUpResponse struct {
	ServerTime time.Time `json:"serverTime"`
	IDs        SyncUpIDs `json:"ids"`
}

// SyncUpIDs has one list per aggregate of SyncRecords that has client IDs.
type SyncUpIDs struct {
	Foods    []SyncedID `json:"foods"`
	Workouts []SyncedID `json:"workouts"`
	Sets     []SyncedID `json:"sets"`
	Routines []SyncedID `json:"routines"`
	Goals    []SyncedID `json:"goals"`
	Profiles []SyncedID `json:"profiles"`
	Journeys []SyncedID `json:"journeys"`
	Advices  []SyncedID `json:"advices"`
}

// SyncedID pairs a record's client ID with its server ID.
type SyncedID struct {
	ClientID string `json:"clientId"`
	ID       int64  `json:"id"`
}

// EntityRef points at another record: by ClientID when the client made it,
// else by ID. The server resolves ClientID first, so a reference to a record
// created in the same upload works before it has an ID.
type EntityRef struct {
	ClientID *string `json:"clientId" validate:"omitempty,uuid"`
	ID       int64   `json:"id"       validate:"gte=0"`
}

// ---------------------------------------------------------------------------
// Foods
// ---------------------------------------------------------------------------

// FoodRecord is a food with its servings and nutrients (per 100 g).
//
// Down: the user's own foods changed since the last sync, plus the app's
// default foods (IsDefault, no ClientID) logged on the days sent. Up: only the
// user's own foods. Servings and nutrients are set when a food is created and
// never change, so for an existing food only Name, ImageURL and Active are
// saved. A record pointing at a default food is ignored: those are read-only.
type FoodRecord struct {
	ClientID  *string          `json:"clientId"  validate:"required,uuid"`
	ID        int64            `json:"id"        validate:"gte=0"`
	IsDefault bool             `json:"isDefault"`
	Name      string           `json:"name"      validate:"notblank,max=100"`
	ImageURL  *string          `json:"imageUrl"  validate:"omitempty,max=2000"`
	Active    bool             `json:"active"`
	Servings  []ServingRecord  `json:"servings"  validate:"min=1,unique=ServingsName,dive"`
	Macros    []NutrientRecord `json:"macros"    validate:"unique=Nutrient,dive"`
	Micros    []NutrientRecord `json:"micros"    validate:"unique=Nutrient,dive"`
}

// ServingRecord is a named portion of a food. Every food has a 1 g "grams"
// serving.
type ServingRecord struct {
	ServingsName string  `json:"servingsName" validate:"notblank,max=50"`
	InGrams      float64 `json:"inGrams"      validate:"gt=0"`
}

// NutrientRecord is one macro (unit "g") or micro (unit "mg" or "mcg") value
// per 100 g of the food.
type NutrientRecord struct {
	Nutrient string  `json:"nutrient" validate:"notblank,max=30"`
	Unit     string  `json:"unit"     validate:"oneof=g mg mcg"`
	Value    float64 `json:"value"    validate:"gte=0"`
}

// ---------------------------------------------------------------------------
// Workouts
// ---------------------------------------------------------------------------

// WorkoutRecord is a workout with how much one set of it trains each muscle.
//
// Down: the default workouts and the user's own changed since the last sync,
// active or not. Up: only the user's own; the volumes sent replace the
// stored ones. A record pointing at a default workout is ignored.
type WorkoutRecord struct {
	ClientID    *string        `json:"clientId"    validate:"required,uuid"`
	ID          int64          `json:"id"          validate:"gte=0"`
	IsDefault   bool           `json:"isDefault"`
	Name        string         `json:"name"        validate:"notblank,max=100"`
	Description string         `json:"description" validate:"max=5000"`
	ImageURL    *string        `json:"imageUrl"    validate:"omitempty,max=2000"`
	Active      bool           `json:"active"`
	Volumes     []VolumeRecord `json:"volumes"     validate:"unique=MuscleCode,dive"`
}

// VolumeRecord is how much one set of a workout trains MuscleCode.
type VolumeRecord struct {
	MuscleCode string  `json:"muscleCode" validate:"notblank,max=20"`
	Volume     float64 `json:"volume"     validate:"gt=0,lte=100"`
}

// WorkoutNoteRecord is the user's note on a workout (default or their own).
// A nil Note means it was cleared.
type WorkoutNoteRecord struct {
	Workout EntityRef `json:"workout"`
	Note    *string   `json:"note" validate:"omitempty,max=5000"`
}

// PercentageDropRecord is the user's percentage drop on a workout. A nil
// PercentageDrop means it was cleared, so the app default applies.
type PercentageDropRecord struct {
	Workout        EntityRef `json:"workout"`
	PercentageDrop *float64  `json:"percentageDrop" validate:"omitempty,gte=0,lt=100"`
}

// ---------------------------------------------------------------------------
// Sets
// ---------------------------------------------------------------------------

// SetRecord is the user's set of a workout at one weight (Value, in kg) with
// its logs. IsActive is the user's enable/disable toggle; Deleted is the
// soft delete. The logs sent replace the stored ones.
type SetRecord struct {
	ClientID *string        `json:"clientId" validate:"required,uuid"`
	ID       int64          `json:"id"       validate:"gte=0"`
	Workout  EntityRef      `json:"workout"`
	Value    float64        `json:"value"    validate:"gte=0,lte=1000"`
	IsActive bool           `json:"isActive"`
	Deleted  bool           `json:"deleted"`
	Logs     []SetLogRecord `json:"logs"     validate:"max=5000,unique=LogDate,dive"`
}

// SetLogRecord is the reps (Value) done on a set on LogDate, the client's
// local date (yyyy-MM-dd). A set has at most one log per date.
type SetLogRecord struct {
	LogDate string `json:"logDate" validate:"datetime=2006-01-02"`
	Value   int    `json:"value"   validate:"gt=0,lte=1000"`
}

// ---------------------------------------------------------------------------
// Routines
// ---------------------------------------------------------------------------

// RoutineRecord is one of the user's routines with its workouts in order.
// Position orders the user's routines. The workouts sent replace the stored
// ones. CreatedAt is only sent down.
type RoutineRecord struct {
	ClientID    *string     `json:"clientId"    validate:"required,uuid"`
	ID          int64       `json:"id"          validate:"gte=0"`
	Name        string      `json:"name"        validate:"notblank,max=100"`
	Description string      `json:"description" validate:"max=5000"`
	Position    int         `json:"position"    validate:"gte=0"`
	Active      bool        `json:"active"`
	CreatedAt   time.Time   `json:"createdAt"`
	Workouts    []EntityRef `json:"workouts"    validate:"max=100,dive"`
}

// ---------------------------------------------------------------------------
// Days
// ---------------------------------------------------------------------------

// DayRecord is the user's food log on one date (yyyy-MM-dd, the client's
// local date), found by its date. A day always has all five meals (the old
// per-feature endpoints need them). On upload each meal's logged foods are
// replaced by the ones sent; ID is only sent down.
type DayRecord struct {
	ID    int64        `json:"id"`
	Date  string       `json:"date"  validate:"datetime=2006-01-02"`
	Meals []MealRecord `json:"meals" validate:"len=5,unique=MealCode,dive"`
}

// MealRecord is one meal of a day with what was eaten in it.
type MealRecord struct {
	MealCode    string             `json:"mealCode"    validate:"oneof=BreakFast MorningSnacks Lunch EveningSnacks Dinner"`
	Order       int                `json:"order"       validate:"gte=0"`
	LoggedFoods []LoggedFoodRecord `json:"loggedFoods" validate:"max=200,dive"`
}

// LoggedFoodRecord is Quantity servings of the food's serving named
// ServingName (the app uses the 1 g "grams" serving), eaten in a meal.
type LoggedFoodRecord struct {
	ClientID    *string   `json:"clientId"    validate:"required,uuid"`
	ID          int64     `json:"id"          validate:"gte=0"`
	Food        EntityRef `json:"food"`
	ServingName string    `json:"servingName" validate:"notblank,max=50"`
	Quantity    float64   `json:"quantity"    validate:"gt=0"`
}

// ---------------------------------------------------------------------------
// Sessions
// ---------------------------------------------------------------------------

// SessionRecord is the workouts the user trained on one date (yyyy-MM-dd,
// the client's local date), in the order added, found by its date. The
// workouts sent replace the stored ones; ID is only sent down.
type SessionRecord struct {
	ID       int64       `json:"id"`
	Date     string      `json:"date"     validate:"datetime=2006-01-02"`
	Workouts []EntityRef `json:"workouts" validate:"max=100,dive"`
}

// ---------------------------------------------------------------------------
// User, goals, physical profiles and journeys
// ---------------------------------------------------------------------------

// UserRecord is the user's own details. Email is only sent down: it comes
// from the login. Sent when changed.
type UserRecord struct {
	Name        string  `json:"name"        validate:"notblank,max=100"`
	Email       string  `json:"email"`
	Gender      string  `json:"gender"      validate:"oneof=male female other"`
	DateOfBirth *string `json:"dateOfBirth" validate:"omitempty,datetime=2006-01-02"`
}

// GoalRecord is one goal in the user's goal history. Goals never change once
// made, so only new ones are saved; CreatedAt is when the device made it.
type GoalRecord struct {
	ClientID          *string   `json:"clientId"          validate:"required,uuid"`
	ID                int64     `json:"id"                validate:"gte=0"`
	CalorieChangeGoal float64   `json:"calorieChangeGoal" validate:"gte=0,lte=2000"`
	StepGoal          int64     `json:"stepGoal"          validate:"gte=0,lte=100000"`
	TargetWeight      float64   `json:"targetWeight"      validate:"gt=0,lte=700"`
	CreatedAt         time.Time `json:"createdAt"         validate:"required"`
}

// ProfileRecord is one entry in the user's body measurement history
// (height in cm, weight in kg). Like goals, only new ones are saved.
type ProfileRecord struct {
	ClientID      *string   `json:"clientId"      validate:"required,uuid"`
	ID            int64     `json:"id"            validate:"gte=0"`
	Height        float64   `json:"height"        validate:"gt=0,lte=300"`
	Weight        float64   `json:"weight"        validate:"gt=0,lte=700"`
	ActivityLevel string    `json:"activityLevel" validate:"oneof=sedentary lightlyActive moderatelyActive veryActive extraActive"`
	CreatedAt     time.Time `json:"createdAt"     validate:"required"`
}

// JourneyRecord is one of the user's journeys towards a goal. An ongoing
// journey has no TillDate; an ended one has one. The user's ongoing, active
// journey is their active journey. Dates are yyyy-MM-dd.
type JourneyRecord struct {
	ClientID       *string   `json:"clientId"       validate:"required,uuid"`
	ID             int64     `json:"id"             validate:"gte=0"`
	Goal           EntityRef `json:"goal"`
	StartDate      string    `json:"startDate"      validate:"datetime=2006-01-02"`
	TillDate       *string   `json:"tillDate"       validate:"omitempty,datetime=2006-01-02"`
	StoppingReason *string   `json:"stoppingReason" validate:"omitempty,max=500"`
	JourneyState   string    `json:"journeyState"   validate:"oneof=OnGoing Failed Succeeded"`
	Active         bool      `json:"active"`
}

// ---------------------------------------------------------------------------
// Advices and daily activity
// ---------------------------------------------------------------------------

// AdviceRecord is a piece of coaching advice for the user and whether it
// worked. CreatedAt is when the device made it.
type AdviceRecord struct {
	ClientID    *string   `json:"clientId"    validate:"required,uuid"`
	ID          int64     `json:"id"          validate:"gte=0"`
	Title       string    `json:"title"       validate:"notblank,max=200"`
	Description string    `json:"description" validate:"notblank,max=5000"`
	Conditions  string    `json:"conditions"  validate:"notblank,max=5000"`
	Category    string    `json:"category"    validate:"oneof=NUTRITION HYDRATION TRAINING RECOVERY_SLEEP WEIGHT_MANAGEMENT HEALTH_WELLNESS ACTIVITY MENTAL_WELLNESS HABITS SUPPLEMENTS PERFORMANCE"`
	Status      string    `json:"status"      validate:"oneof=onGoing worked notWorked"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"createdAt"   validate:"required"`
}

// ActivityRecord is the user's step total on one date (yyyy-MM-dd, the
// client's local date). Uploading it overwrites that date.
type ActivityRecord struct {
	Date  string `json:"date"  validate:"datetime=2006-01-02"`
	Steps int64  `json:"steps" validate:"gte=0,lte=200000"`
}
