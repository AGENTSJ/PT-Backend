-- +goose Up

-- Columns for the hybrid sync (/datasync). The app keeps its data on the
-- device and syncs it in bulk; old app versions keep using the per-feature
-- endpoints, which stay as they are.
--
-- * updated_at: when the row last changed. Sync-down sends what changed after
--   the client's last sync. SQL Server has no ON UPDATE, so every write path
--   sets it explicitly. A change to a child row (a logged food, a set log, a
--   routine's workouts...) also bumps its parent's updated_at, because sync
--   sends a parent together with all of its children.
-- * client_id: the ID the app gave the row on the device. Sync-up merges on
--   it, so a retried upload doesn't create the row twice. NULL for rows
--   written by the per-feature endpoints.
-- * active / deleted: core rows are soft-deleted so sync-down can tell the
--   device to drop them. workout_sets already has is_active (the user's
--   enable/disable toggle), so its soft-delete flag is "deleted" instead.
--
-- Every DEFAULT is named so Down can drop it before its column.

ALTER TABLE users                         ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_users_updated_at                         DEFAULT SYSUTCDATETIME();
ALTER TABLE food_servings                 ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_food_servings_updated_at                 DEFAULT SYSUTCDATETIME();
ALTER TABLE macro_nutrients               ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_macro_nutrients_updated_at               DEFAULT SYSUTCDATETIME();
ALTER TABLE micro_nutrients               ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_micro_nutrients_updated_at               DEFAULT SYSUTCDATETIME();
ALTER TABLE days                          ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_days_updated_at                          DEFAULT SYSUTCDATETIME();
ALTER TABLE meals                         ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_meals_updated_at                         DEFAULT SYSUTCDATETIME();
ALTER TABLE active_user_physical_profiles ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_active_user_physical_profiles_updated_at DEFAULT SYSUTCDATETIME();
ALTER TABLE active_user_goals             ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_active_user_goals_updated_at             DEFAULT SYSUTCDATETIME();
ALTER TABLE active_journeys               ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_active_journeys_updated_at               DEFAULT SYSUTCDATETIME();
ALTER TABLE workout_volumes               ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workout_volumes_updated_at               DEFAULT SYSUTCDATETIME();
ALTER TABLE workout_notes                 ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workout_notes_updated_at                 DEFAULT SYSUTCDATETIME();
ALTER TABLE workout_percentage_drops      ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workout_percentage_drops_updated_at      DEFAULT SYSUTCDATETIME();
ALTER TABLE work_set_logs                 ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_work_set_logs_updated_at                 DEFAULT SYSUTCDATETIME();
ALTER TABLE workouts_in_routine           ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workouts_in_routine_updated_at           DEFAULT SYSUTCDATETIME();
ALTER TABLE session_history               ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_session_history_updated_at               DEFAULT SYSUTCDATETIME();
ALTER TABLE workouts_in_session           ADD updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workouts_in_session_updated_at           DEFAULT SYSUTCDATETIME();

-- Core tables: updated_at and client_id, plus a soft-delete flag where the
-- table didn't have one.
ALTER TABLE foods ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_foods_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL;
ALTER TABLE workouts ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workouts_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL;
ALTER TABLE logged_foods ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_logged_foods_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL;
ALTER TABLE user_physical_profiles ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_user_physical_profiles_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL;
ALTER TABLE user_goals ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_user_goals_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL;
ALTER TABLE workout_sets ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_workout_sets_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL,
    deleted    BIT NOT NULL CONSTRAINT df_workout_sets_deleted DEFAULT 0;
ALTER TABLE routines ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_routines_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL,
    active     BIT NOT NULL CONSTRAINT df_routines_active DEFAULT 1;
ALTER TABLE advices ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_advices_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL,
    active     BIT NOT NULL CONSTRAINT df_advices_active DEFAULT 1;
ALTER TABLE journeys ADD
    updated_at DATETIMEOFFSET NOT NULL CONSTRAINT df_journeys_updated_at DEFAULT SYSUTCDATETIME(),
    client_id  UNIQUEIDENTIFIER NULL,
    active     BIT NOT NULL CONSTRAINT df_journeys_active DEFAULT 1;

-- A client ID is a UUID, so it is unique across all users. Rows without one
-- (written by the per-feature endpoints) don't take part.
CREATE UNIQUE INDEX uq_foods_client_id                  ON foods (client_id)                  WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_workouts_client_id               ON workouts (client_id)               WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_logged_foods_client_id           ON logged_foods (client_id)           WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_user_physical_profiles_client_id ON user_physical_profiles (client_id) WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_user_goals_client_id             ON user_goals (client_id)             WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_workout_sets_client_id           ON workout_sets (client_id)           WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_routines_client_id               ON routines (client_id)               WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_advices_client_id                ON advices (client_id)                WHERE client_id IS NOT NULL;
CREATE UNIQUE INDEX uq_journeys_client_id               ON journeys (client_id)               WHERE client_id IS NOT NULL;

-- Soft-deleted rows mustn't block new ones: a deleted routine's name can be
-- reused, and a deleted journey doesn't count as the ongoing one.
DROP INDEX uq_routines_user_name ON routines;
CREATE UNIQUE INDEX uq_routines_user_active_name ON routines (user_id, name) WHERE active = 1;
DROP INDEX uq_journeys_user_ongoing ON journeys;
CREATE UNIQUE INDEX uq_journeys_user_active_ongoing ON journeys (user_id) WHERE journey_state = N'OnGoing' AND active = 1;

-- Sync-down reads a user's root rows changed after a time.
CREATE INDEX idx_foods_user_updated                  ON foods (user_id, updated_at);
CREATE INDEX idx_workouts_user_updated               ON workouts (user_id, updated_at);
CREATE INDEX idx_workout_sets_user_updated           ON workout_sets (user_id, updated_at);
CREATE INDEX idx_routines_user_updated               ON routines (user_id, updated_at);
CREATE INDEX idx_advices_user_updated                ON advices (user_id, updated_at);
CREATE INDEX idx_journeys_user_updated               ON journeys (user_id, updated_at);
CREATE INDEX idx_user_goals_user_updated             ON user_goals (user_id, updated_at);
CREATE INDEX idx_user_physical_profiles_user_updated ON user_physical_profiles (user_id, updated_at);
CREATE INDEX idx_days_user_updated                   ON days (user_id, updated_at);
CREATE INDEX idx_session_history_user_updated        ON session_history (user_id, updated_at);
CREATE INDEX idx_daily_activities_user_updated       ON daily_activities (user_id, updated_at);

-- +goose Down
DROP INDEX idx_daily_activities_user_updated ON daily_activities;
DROP INDEX idx_session_history_user_updated ON session_history;
DROP INDEX idx_days_user_updated ON days;
DROP INDEX idx_user_physical_profiles_user_updated ON user_physical_profiles;
DROP INDEX idx_user_goals_user_updated ON user_goals;
DROP INDEX idx_journeys_user_updated ON journeys;
DROP INDEX idx_advices_user_updated ON advices;
DROP INDEX idx_routines_user_updated ON routines;
DROP INDEX idx_workout_sets_user_updated ON workout_sets;
DROP INDEX idx_workouts_user_updated ON workouts;
DROP INDEX idx_foods_user_updated ON foods;

-- Fails if soft-deleted rows now clash with active ones (a reused routine
-- name, a second ongoing journey); remove those rows first.
DROP INDEX uq_journeys_user_active_ongoing ON journeys;
CREATE UNIQUE INDEX uq_journeys_user_ongoing ON journeys (user_id) WHERE journey_state = N'OnGoing';
DROP INDEX uq_routines_user_active_name ON routines;
CREATE UNIQUE INDEX uq_routines_user_name ON routines (user_id, name);

DROP INDEX uq_journeys_client_id ON journeys;
DROP INDEX uq_advices_client_id ON advices;
DROP INDEX uq_routines_client_id ON routines;
DROP INDEX uq_workout_sets_client_id ON workout_sets;
DROP INDEX uq_user_goals_client_id ON user_goals;
DROP INDEX uq_user_physical_profiles_client_id ON user_physical_profiles;
DROP INDEX uq_logged_foods_client_id ON logged_foods;
DROP INDEX uq_workouts_client_id ON workouts;
DROP INDEX uq_foods_client_id ON foods;

ALTER TABLE journeys DROP CONSTRAINT df_journeys_updated_at, df_journeys_active;
ALTER TABLE journeys DROP COLUMN updated_at, client_id, active;
ALTER TABLE advices DROP CONSTRAINT df_advices_updated_at, df_advices_active;
ALTER TABLE advices DROP COLUMN updated_at, client_id, active;
ALTER TABLE routines DROP CONSTRAINT df_routines_updated_at, df_routines_active;
ALTER TABLE routines DROP COLUMN updated_at, client_id, active;
ALTER TABLE workout_sets DROP CONSTRAINT df_workout_sets_updated_at, df_workout_sets_deleted;
ALTER TABLE workout_sets DROP COLUMN updated_at, client_id, deleted;
ALTER TABLE user_goals DROP CONSTRAINT df_user_goals_updated_at;
ALTER TABLE user_goals DROP COLUMN updated_at, client_id;
ALTER TABLE user_physical_profiles DROP CONSTRAINT df_user_physical_profiles_updated_at;
ALTER TABLE user_physical_profiles DROP COLUMN updated_at, client_id;
ALTER TABLE logged_foods DROP CONSTRAINT df_logged_foods_updated_at;
ALTER TABLE logged_foods DROP COLUMN updated_at, client_id;
ALTER TABLE workouts DROP CONSTRAINT df_workouts_updated_at;
ALTER TABLE workouts DROP COLUMN updated_at, client_id;
ALTER TABLE foods DROP CONSTRAINT df_foods_updated_at;
ALTER TABLE foods DROP COLUMN updated_at, client_id;

ALTER TABLE workouts_in_session DROP CONSTRAINT df_workouts_in_session_updated_at;
ALTER TABLE workouts_in_session DROP COLUMN updated_at;
ALTER TABLE session_history DROP CONSTRAINT df_session_history_updated_at;
ALTER TABLE session_history DROP COLUMN updated_at;
ALTER TABLE workouts_in_routine DROP CONSTRAINT df_workouts_in_routine_updated_at;
ALTER TABLE workouts_in_routine DROP COLUMN updated_at;
ALTER TABLE work_set_logs DROP CONSTRAINT df_work_set_logs_updated_at;
ALTER TABLE work_set_logs DROP COLUMN updated_at;
ALTER TABLE workout_percentage_drops DROP CONSTRAINT df_workout_percentage_drops_updated_at;
ALTER TABLE workout_percentage_drops DROP COLUMN updated_at;
ALTER TABLE workout_notes DROP CONSTRAINT df_workout_notes_updated_at;
ALTER TABLE workout_notes DROP COLUMN updated_at;
ALTER TABLE workout_volumes DROP CONSTRAINT df_workout_volumes_updated_at;
ALTER TABLE workout_volumes DROP COLUMN updated_at;
ALTER TABLE active_journeys DROP CONSTRAINT df_active_journeys_updated_at;
ALTER TABLE active_journeys DROP COLUMN updated_at;
ALTER TABLE active_user_goals DROP CONSTRAINT df_active_user_goals_updated_at;
ALTER TABLE active_user_goals DROP COLUMN updated_at;
ALTER TABLE active_user_physical_profiles DROP CONSTRAINT df_active_user_physical_profiles_updated_at;
ALTER TABLE active_user_physical_profiles DROP COLUMN updated_at;
ALTER TABLE meals DROP CONSTRAINT df_meals_updated_at;
ALTER TABLE meals DROP COLUMN updated_at;
ALTER TABLE days DROP CONSTRAINT df_days_updated_at;
ALTER TABLE days DROP COLUMN updated_at;
ALTER TABLE micro_nutrients DROP CONSTRAINT df_micro_nutrients_updated_at;
ALTER TABLE micro_nutrients DROP COLUMN updated_at;
ALTER TABLE macro_nutrients DROP CONSTRAINT df_macro_nutrients_updated_at;
ALTER TABLE macro_nutrients DROP COLUMN updated_at;
ALTER TABLE food_servings DROP CONSTRAINT df_food_servings_updated_at;
ALTER TABLE food_servings DROP COLUMN updated_at;
ALTER TABLE users DROP CONSTRAINT df_users_updated_at;
ALTER TABLE users DROP COLUMN updated_at;
