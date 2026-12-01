-- +goose Up

-- A user can have several sets of a workout at the same weight. The unique
-- constraint was created unnamed, so look up its generated name.
-- +goose StatementBegin
DECLARE @name SYSNAME = (
    SELECT name FROM sys.key_constraints
    WHERE parent_object_id = OBJECT_ID(N'workout_sets') AND type = 'UQ'
);
IF @name IS NOT NULL
BEGIN
    DECLARE @sql NVARCHAR(MAX) = N'ALTER TABLE workout_sets DROP CONSTRAINT ' + QUOTENAME(@name);
    EXEC sp_executesql @sql;
END
-- +goose StatementEnd

-- +goose Down
-- Fails while a user has two sets of a workout at the same weight; remove
-- those first.
ALTER TABLE workout_sets ADD CONSTRAINT uq_workout_sets_user_workout_value UNIQUE (user_id, workout_id, value);
