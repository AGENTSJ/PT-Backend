-- +goose Up

-- Tables follow temp_dump/routine_workout_db_er.drawio. Additions to the
-- diagram are marked "not in the ER".
--
-- SQL Server refuses two cascade paths from one table to another. users
-- cascades both to workouts and directly to each per-user table below, so
-- those tables' FKs to workouts don't cascade. Workouts are only ever
-- soft-deleted; a hard delete only happens when a user is deleted, and the
-- user's rows go in that same statement.

-- The workout catalog, like foods: user_id NULL is an app default workout,
-- visible to every user and read-only to them; otherwise it is a custom
-- workout only its owner can see. Workouts are soft-deleted (active = 0)
-- because sessions and logged sets keep pointing at them.
CREATE TABLE workouts (
    id          BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id     BIGINT REFERENCES users (id) ON DELETE CASCADE,
    name        NVARCHAR(200) NOT NULL,
    description NVARCHAR(MAX) NOT NULL DEFAULT N'',
    image_url   NVARCHAR(MAX),
    active      BIT           NOT NULL DEFAULT 1
);

-- Same naming rules as foods: active names are unique per owner, and the one
-- index covers default workouts too (NULLs are equal in it).
CREATE UNIQUE INDEX uq_workouts_user_active_name ON workouts (user_id, name) WHERE active = 1;

-- How much one set of the workout trains a muscle. Part of the workout
-- definition, so shared by everyone for default workouts. One row per muscle.
CREATE TABLE workout_volumes (
    workout_id  BIGINT       NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    muscle_code NVARCHAR(20) NOT NULL CHECK (muscle_code IN (
        N'chest', N'back', N'frontDeltoid', N'medialDeltoid', N'rearDeltoid',
        N'biceps', N'triceps', N'forearms', N'abdominals', N'obliques', N'glutes',
        N'quadriceps', N'hamstrings', N'calves', N'traps', N'lats', N'neck',
        N'lowerBack', N'hipFlexors', N'adductors', N'abductors'
    )),
    volume      FLOAT        NOT NULL CHECK (volume > 0),
    PRIMARY KEY (workout_id, muscle_code)
);

-- A user's private journal on a workout (default or custom): one per pair.
CREATE TABLE workout_notes (
    workout_id BIGINT        NOT NULL REFERENCES workouts (id),
    user_id    BIGINT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    note       NVARCHAR(MAX) NOT NULL,
    PRIMARY KEY (workout_id, user_id)
);

-- How much a user's reps drop per set already done on the same muscles.
-- No row means the app default. "drop" is a reserved word in SQL, so the
-- column is drop_percent.
CREATE TABLE workout_percentage_drops (
    id           BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id      BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    workout_id   BIGINT NOT NULL REFERENCES workouts (id),
    drop_percent FLOAT  NOT NULL CHECK (drop_percent >= 0 AND drop_percent < 100),
    UNIQUE (workout_id, user_id)
);

-- A user's set of a workout at one weight (value, in kg). Weights are unique
-- per user and workout: a set is "this workout at this weight", tracked over
-- time. Sets are disabled (is_active = 0) rather than deleted to keep
-- their history.
CREATE TABLE workout_sets (
    id         BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    workout_id BIGINT NOT NULL REFERENCES workouts (id),
    value      FLOAT  NOT NULL CHECK (value >= 0),
    is_active  BIT    NOT NULL DEFAULT 1,
    UNIQUE (user_id, workout_id, value)
);

CREATE INDEX idx_workout_sets_workout_id ON workout_sets (workout_id);

-- Reps (value) done on a set. A set is logged at most once per day.
-- log_date (not in the ER) is the client's local date; created_at is when it
-- was saved. The set's PR is MAX(value), not stored.
CREATE TABLE work_set_logs (
    id             BIGINT IDENTITY(1, 1) PRIMARY KEY,
    workout_set_id BIGINT         NOT NULL REFERENCES workout_sets (id) ON DELETE CASCADE,
    log_date       DATE           NOT NULL,
    value          INT            NOT NULL CHECK (value > 0),
    created_at     DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME(),
    UNIQUE (workout_set_id, log_date)
);

-- A user's custom routines. position (not in the ER) is the user's ordering
-- of their routines; it isn't unique, so a reorder is a plain UPDATE.
CREATE TABLE routines (
    id          BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id     BIGINT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        NVARCHAR(200)  NOT NULL,
    description NVARCHAR(MAX)  NOT NULL DEFAULT N'',
    position    INT            NOT NULL,
    created_at  DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME()
);

CREATE UNIQUE INDEX uq_routines_user_name ON routines (user_id, name);

-- position (not in the ER) orders the workouts within a routine.
CREATE TABLE workouts_in_routine (
    routine_id BIGINT         NOT NULL REFERENCES routines (id) ON DELETE CASCADE,
    workout_id BIGINT         NOT NULL REFERENCES workouts (id),
    position   INT            NOT NULL,
    created_at DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (routine_id, workout_id)
);

CREATE INDEX idx_workouts_in_routine_workout_id ON workouts_in_routine (workout_id);

-- One row per user per trained date: which workouts they did that day.
-- date_key is the client's local date. What was lifted lives in
-- work_set_logs, not here.
CREATE TABLE session_history (
    id       BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id  BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    date_key DATE   NOT NULL,
    UNIQUE (user_id, date_key)
);

-- Workouts of a session, in the order they were added (id).
CREATE TABLE workouts_in_session (
    id                 BIGINT IDENTITY(1, 1) PRIMARY KEY,
    session_history_id BIGINT NOT NULL REFERENCES session_history (id) ON DELETE CASCADE,
    workout_id         BIGINT NOT NULL REFERENCES workouts (id),
    UNIQUE (session_history_id, workout_id)
);

CREATE INDEX idx_workouts_in_session_workout_id ON workouts_in_session (workout_id);

-- Coaching advice for a user, with whether it worked. created_at is not in
-- the ER (the app shows the date an advice was added).
CREATE TABLE advices (
    id          BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id     BIGINT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title       NVARCHAR(400)  NOT NULL,
    description NVARCHAR(MAX)  NOT NULL,
    conditions  NVARCHAR(MAX)  NOT NULL,
    category    NVARCHAR(30)   NOT NULL CHECK (category IN (
        N'NUTRITION', N'HYDRATION', N'TRAINING', N'RECOVERY_SLEEP', N'WEIGHT_MANAGEMENT',
        N'HEALTH_WELLNESS', N'ACTIVITY', N'MENTAL_WELLNESS', N'HABITS', N'SUPPLEMENTS', N'PERFORMANCE'
    )),
    status      NVARCHAR(10)   NOT NULL CHECK (status IN (N'onGoing', N'worked', N'notWorked')),
    created_at  DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME()
);

CREATE INDEX idx_advices_user_id ON advices (user_id);

-- +goose Down
DROP TABLE advices;
DROP TABLE workouts_in_session;
DROP TABLE session_history;
DROP TABLE workouts_in_routine;
DROP TABLE routines;
DROP TABLE work_set_logs;
DROP TABLE workout_sets;
DROP TABLE workout_percentage_drops;
DROP TABLE workout_notes;
DROP TABLE workout_volumes;
DROP TABLE workouts;
