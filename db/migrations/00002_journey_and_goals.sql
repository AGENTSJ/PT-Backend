-- +goose Up

-- Existing users get 'other' as their gender; new users must send one. The
-- constraints are named so Down can drop them before the columns.
ALTER TABLE users ADD
    gender     NVARCHAR(10)   NOT NULL CONSTRAINT df_users_gender DEFAULT N'other'
                              CONSTRAINT ck_users_gender CHECK (gender IN (N'male', N'female', N'other')),
    created_at DATETIMEOFFSET NOT NULL CONSTRAINT df_users_created_at DEFAULT SYSUTCDATETIME();
ALTER TABLE users DROP CONSTRAINT df_users_gender;

-- History of a user's body measurements: every change adds a row, so the
-- profile on a given date is the latest row created by then.
-- height is in cm, weight in kg.
CREATE TABLE user_physical_profiles (
    id             BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id        BIGINT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    height         FLOAT          NOT NULL CHECK (height > 0),
    weight         FLOAT          NOT NULL CHECK (weight > 0),
    activity_level NVARCHAR(20)   NOT NULL CHECK (activity_level IN (
        N'sedentary', N'lightlyActive', N'moderatelyActive', N'veryActive', N'extraActive'
    )),
    created_at     DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME(),
    -- Target of the composite FK below, so a user can only point at their own rows.
    UNIQUE (id, user_id)
);

CREATE INDEX idx_user_physical_profiles_user_created ON user_physical_profiles (user_id, created_at);

-- One row per user: which profile is the current one.
CREATE TABLE active_user_physical_profiles (
    id                BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id           BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    active_profile_id BIGINT NOT NULL,
    FOREIGN KEY (active_profile_id, user_id) REFERENCES user_physical_profiles (id, user_id)
);

-- History of a user's goals, kept like profiles. calorie_change_goal is the
-- daily kcal deficit (cutting) or surplus (bulking); 0 means maintenance.
-- target_weight is in kg.
CREATE TABLE user_goals (
    id                  BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id             BIGINT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    calorie_change_goal FLOAT          NOT NULL CHECK (calorie_change_goal >= 0),
    step_goal           INT            NOT NULL CHECK (step_goal >= 0),
    target_weight       FLOAT          NOT NULL CHECK (target_weight > 0),
    created_at          DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME(),
    UNIQUE (id, user_id)
);

CREATE INDEX idx_user_goals_user_created ON user_goals (user_id, created_at);

-- One row per user: which goal is the current one. Named ActiveUser in the
-- ER diagram.
CREATE TABLE active_user_goals (
    id             BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id        BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    active_goal_id BIGINT NOT NULL,
    FOREIGN KEY (active_goal_id, user_id) REFERENCES user_goals (id, user_id)
);

-- A journey is measured against the goal it started with (goal_id). Progress
-- isn't stored: it is computed from the user's days between start_date and
-- till_date. till_date is set when the journey ends.
CREATE TABLE journeys (
    id              BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id         BIGINT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    goal_id         BIGINT         NOT NULL,
    start_date      DATE           NOT NULL,
    till_date       DATE,
    stopping_reason NVARCHAR(1000),
    journey_state   NVARCHAR(10)   NOT NULL CHECK (journey_state IN (N'OnGoing', N'Failed', N'Succeeded')),
    FOREIGN KEY (goal_id, user_id) REFERENCES user_goals (id, user_id),
    UNIQUE (id, user_id),
    -- An ongoing journey has no till_date; an ended one has one.
    CHECK ((journey_state = N'OnGoing' AND till_date IS NULL)
        OR (journey_state <> N'OnGoing' AND till_date IS NOT NULL)),
    CHECK (till_date >= start_date)
);

CREATE INDEX idx_journeys_user_start ON journeys (user_id, start_date);

-- A user has at most one ongoing journey. active_journeys already says which
-- one it is; this index also guards journeys itself against concurrent starts.
CREATE UNIQUE INDEX uq_journeys_user_ongoing ON journeys (user_id) WHERE journey_state = N'OnGoing';

-- One row per user while a journey is ongoing; removed when it ends. The FK
-- to journeys doesn't cascade: users already cascades here directly, and SQL
-- Server refuses two cascade paths between the same tables. Only ended
-- journeys can be deleted, and those have no row here.
CREATE TABLE active_journeys (
    id                BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id           BIGINT NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    active_journey_id BIGINT NOT NULL,
    FOREIGN KEY (active_journey_id, user_id) REFERENCES journeys (id, user_id)
);

-- +goose Down
DROP TABLE active_journeys;
DROP TABLE journeys;
DROP TABLE active_user_goals;
DROP TABLE user_goals;
DROP TABLE active_user_physical_profiles;
DROP TABLE user_physical_profiles;
ALTER TABLE users DROP CONSTRAINT ck_users_gender, df_users_created_at;
ALTER TABLE users DROP COLUMN created_at, gender;
