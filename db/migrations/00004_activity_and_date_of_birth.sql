-- +goose Up

-- Needed for the BMR in journey maintenance calories. Nullable because
-- existing users have none; new users must send one.
ALTER TABLE users ADD date_of_birth DATE;

-- A user's activity per date: one row per user per day. The client syncs it
-- from the device's health data, with the date of each day it sends, so days
-- the app wasn't opened can be pushed later. A sync overwrites the day.
CREATE TABLE daily_activities (
    id            BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id       BIGINT         NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    activity_date DATE           NOT NULL,
    steps         INT            NOT NULL CHECK (steps >= 0),
    updated_at    DATETIMEOFFSET NOT NULL DEFAULT SYSUTCDATETIME(),
    UNIQUE (user_id, activity_date)
);

-- +goose Down
DROP TABLE daily_activities;
ALTER TABLE users DROP COLUMN date_of_birth;
