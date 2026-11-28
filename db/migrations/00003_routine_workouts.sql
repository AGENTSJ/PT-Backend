-- +goose Up

-- Tables follow temp_dump/routine_workout_db_er.drawio. Additions to the
-- diagram are marked "not in the ER".

-- The workout catalog, like foods: user_id NULL is an app default workout,
-- visible to every user and read-only to them; otherwise it is a custom
-- workout only its owner can see. Workouts are soft-deleted (active = false)
-- because sessions and logged sets keep pointing at them.
CREATE TABLE workouts (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT REFERENCES users (id) ON DELETE CASCADE,
    name        TEXT    NOT NULL,
    description TEXT    NOT NULL DEFAULT '',
    image_url   TEXT,
    active      BOOLEAN NOT NULL DEFAULT TRUE
);

-- Same naming rules as foods: active names are unique per owner, defaults
-- need their own index because NULLs are distinct.
CREATE UNIQUE INDEX uq_workouts_user_active_name ON workouts (user_id, lower(name)) WHERE active;
CREATE UNIQUE INDEX uq_workouts_default_active_name ON workouts (lower(name)) WHERE active AND user_id IS NULL;

-- How much one set of the workout trains a muscle. Part of the workout
-- definition, so shared by everyone for default workouts. One row per muscle.
CREATE TABLE workout_volumes (
    workout_id  BIGINT           NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    muscle_code TEXT             NOT NULL CHECK (muscle_code IN (
        'chest', 'back', 'frontDeltoid', 'medialDeltoid', 'rearDeltoid',
        'biceps', 'triceps', 'forearms', 'abdominals', 'obliques', 'glutes',
        'quadriceps', 'hamstrings', 'calves', 'traps', 'lats', 'neck',
        'lowerBack', 'hipFlexors', 'adductors', 'abductors'
    )),
    volume      DOUBLE PRECISION NOT NULL CHECK (volume > 0),
    PRIMARY KEY (workout_id, muscle_code)
);

-- A user's private journal on a workout (default or custom): one per pair.
CREATE TABLE workout_notes (
    workout_id BIGINT NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    note       TEXT   NOT NULL,
    PRIMARY KEY (workout_id, user_id)
);

-- How much a user's reps drop per set already done on the same muscles.
-- No row means the app default. "drop" is a reserved word in SQL, so the
-- column is drop_percent.
CREATE TABLE workout_percentage_drops (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      BIGINT           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    workout_id   BIGINT           NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    drop_percent DOUBLE PRECISION NOT NULL CHECK (drop_percent >= 0 AND drop_percent < 100),
    UNIQUE (workout_id, user_id)
);

-- A user's set of a workout at one weight (value, in kg). Weights are unique
-- per user and workout: a set is "this workout at this weight", tracked over
-- time. Sets are disabled (is_active = false) rather than deleted to keep
-- their history.
CREATE TABLE workout_sets (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    workout_id BIGINT           NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    value      DOUBLE PRECISION NOT NULL CHECK (value >= 0),
    is_active  BOOLEAN          NOT NULL DEFAULT TRUE,
    UNIQUE (user_id, workout_id, value)
);

CREATE INDEX idx_workout_sets_workout_id ON workout_sets (workout_id);

-- Reps (value) done on a set. A set is logged at most once per day.
-- log_date (not in the ER) is the client's local date; created_at is when it
-- was saved. The set's PR is MAX(value), not stored.
CREATE TABLE work_set_logs (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    workout_set_id BIGINT      NOT NULL REFERENCES workout_sets (id) ON DELETE CASCADE,
    log_date       DATE        NOT NULL,
    value          INTEGER     NOT NULL CHECK (value > 0),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (workout_set_id, log_date)
);

-- A user's custom routines. position (not in the ER) is the user's ordering
-- of their routines; it isn't unique, so a reorder is a plain UPDATE.
CREATE TABLE routines (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    position    INTEGER     NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX uq_routines_user_name ON routines (user_id, lower(name));

-- position (not in the ER) orders the workouts within a routine.
CREATE TABLE workouts_in_routine (
    routine_id BIGINT      NOT NULL REFERENCES routines (id) ON DELETE CASCADE,
    workout_id BIGINT      NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    position   INTEGER     NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (routine_id, workout_id)
);

CREATE INDEX idx_workouts_in_routine_workout_id ON workouts_in_routine (workout_id);

-- One row per user per trained date: which workouts they did that day.
-- date_key is the client's local date. What was lifted lives in
-- work_set_logs, not here.
CREATE TABLE session_history (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id  BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    date_key DATE   NOT NULL,
    UNIQUE (user_id, date_key)
);

-- Workouts of a session, in the order they were added (id).
CREATE TABLE workouts_in_session (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_history_id BIGINT NOT NULL REFERENCES session_history (id) ON DELETE CASCADE,
    workout_id         BIGINT NOT NULL REFERENCES workouts (id) ON DELETE CASCADE,
    UNIQUE (session_history_id, workout_id)
);

CREATE INDEX idx_workouts_in_session_workout_id ON workouts_in_session (workout_id);

-- Coaching advice for a user, with whether it worked. created_at is not in
-- the ER (the app shows the date an advice was added).
CREATE TABLE advices (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL,
    conditions  TEXT        NOT NULL,
    category    TEXT        NOT NULL CHECK (category IN (
        'NUTRITION', 'HYDRATION', 'TRAINING', 'RECOVERY_SLEEP', 'WEIGHT_MANAGEMENT',
        'HEALTH_WELLNESS', 'ACTIVITY', 'MENTAL_WELLNESS', 'HABITS', 'SUPPLEMENTS', 'PERFORMANCE'
    )),
    status      TEXT        NOT NULL CHECK (status IN ('onGoing', 'worked', 'notWorked')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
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
