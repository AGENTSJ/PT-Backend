-- +goose Up

-- Existing users get 'other' as their gender; new users must send one.
ALTER TABLE users
    ADD COLUMN gender     TEXT        NOT NULL DEFAULT 'other' CHECK (gender IN ('male', 'female', 'other')),
    ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT now();
ALTER TABLE users ALTER COLUMN gender DROP DEFAULT;

-- History of a user's body measurements: every change adds a row, so the
-- profile on a given date is the latest row created by then.
-- height is in cm, weight in kg.
CREATE TABLE user_physical_profiles (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id        BIGINT           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    height         DOUBLE PRECISION NOT NULL CHECK (height > 0),
    weight         DOUBLE PRECISION NOT NULL CHECK (weight > 0),
    activity_level TEXT             NOT NULL CHECK (activity_level IN (
        'sedentary', 'lightlyActive', 'moderatelyActive', 'veryActive', 'extraActive'
    )),
    created_at     TIMESTAMPTZ      NOT NULL DEFAULT now(),
    -- Target of the composite FK below, so a user can only point at their own rows.
    UNIQUE (id, user_id)
);

CREATE INDEX idx_user_physical_profiles_user_created ON user_physical_profiles (user_id, created_at);

-- One row per user: which profile is the current one.
CREATE TABLE active_user_physical_profiles (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id           BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    active_profile_id BIGINT NOT NULL,
    FOREIGN KEY (active_profile_id, user_id) REFERENCES user_physical_profiles (id, user_id)
);

-- History of a user's goals, kept like profiles. calorie_change_goal is the
-- daily kcal deficit (cutting) or surplus (bulking); 0 means maintenance.
-- target_weight is in kg.
CREATE TABLE user_goals (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id             BIGINT           NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    calorie_change_goal DOUBLE PRECISION NOT NULL CHECK (calorie_change_goal >= 0),
    step_goal           INTEGER          NOT NULL CHECK (step_goal >= 0),
    target_weight       DOUBLE PRECISION NOT NULL CHECK (target_weight > 0),
    created_at          TIMESTAMPTZ      NOT NULL DEFAULT now(),
    UNIQUE (id, user_id)
);

CREATE INDEX idx_user_goals_user_created ON user_goals (user_id, created_at);

-- One row per user: which goal is the current one. Named ActiveUser in the
-- ER diagram.
CREATE TABLE active_user_goals (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id        BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    active_goal_id BIGINT NOT NULL,
    FOREIGN KEY (active_goal_id, user_id) REFERENCES user_goals (id, user_id)
);

-- A journey is measured against the goal it started with (goal_id). Progress
-- isn't stored: it is computed from the user's days between start_date and
-- till_date. till_date is set when the journey ends.
CREATE TABLE journeys (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    goal_id         BIGINT NOT NULL,
    start_date      DATE   NOT NULL,
    till_date       DATE,
    stopping_reason TEXT,
    journey_state   TEXT   NOT NULL CHECK (journey_state IN ('OnGoing', 'Failed', 'Succeeded')),
    FOREIGN KEY (goal_id, user_id) REFERENCES user_goals (id, user_id),
    UNIQUE (id, user_id),
    CHECK ((journey_state = 'OnGoing') = (till_date IS NULL)),
    CHECK (till_date >= start_date)
);

CREATE INDEX idx_journeys_user_start ON journeys (user_id, start_date);

-- A user has at most one ongoing journey. active_journeys already says which
-- one it is; this index also guards journeys itself against concurrent starts.
CREATE UNIQUE INDEX uq_journeys_user_ongoing ON journeys (user_id) WHERE journey_state = 'OnGoing';

-- One row per user while a journey is ongoing; removed when it ends.
CREATE TABLE active_journeys (
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id           BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    active_journey_id BIGINT NOT NULL,
    FOREIGN KEY (active_journey_id, user_id) REFERENCES journeys (id, user_id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE active_journeys;
DROP TABLE journeys;
DROP TABLE active_user_goals;
DROP TABLE user_goals;
DROP TABLE active_user_physical_profiles;
DROP TABLE user_physical_profiles;
ALTER TABLE users DROP COLUMN created_at, DROP COLUMN gender;
