-- +goose Up

-- Clearing a workout note or percentage drop used to delete its row, which
-- leaves nothing for sync-down to send. Now it sets the value to NULL and
-- bumps updated_at, so devices learn it was cleared. Reads see NULL either
-- way: no row and a NULL value both mean "no note" / "app default".

ALTER TABLE workout_notes ALTER COLUMN note NVARCHAR(MAX) NULL;

-- The CHECK on drop_percent was created unnamed, and SQL Server won't alter a
-- column a CHECK refers to, so drop it by its generated name first and re-add
-- it named.
-- +goose StatementBegin
DECLARE @name SYSNAME = (
    SELECT cc.name FROM sys.check_constraints cc
    JOIN sys.columns c ON c.object_id = cc.parent_object_id AND c.column_id = cc.parent_column_id
    WHERE cc.parent_object_id = OBJECT_ID(N'workout_percentage_drops') AND c.name = N'drop_percent'
);
IF @name IS NOT NULL
BEGIN
    DECLARE @sql NVARCHAR(MAX) = N'ALTER TABLE workout_percentage_drops DROP CONSTRAINT ' + QUOTENAME(@name);
    EXEC sp_executesql @sql;
END
-- +goose StatementEnd

ALTER TABLE workout_percentage_drops ALTER COLUMN drop_percent FLOAT NULL;
ALTER TABLE workout_percentage_drops ADD CONSTRAINT ck_workout_percentage_drops_drop_percent
    CHECK (drop_percent >= 0 AND drop_percent < 100);

-- +goose Down
-- Cleared rows mean the same as no row, so remove them before NOT NULL.
DELETE FROM workout_percentage_drops WHERE drop_percent IS NULL;
ALTER TABLE workout_percentage_drops DROP CONSTRAINT ck_workout_percentage_drops_drop_percent;
ALTER TABLE workout_percentage_drops ALTER COLUMN drop_percent FLOAT NOT NULL;
ALTER TABLE workout_percentage_drops ADD CHECK (drop_percent >= 0 AND drop_percent < 100);

DELETE FROM workout_notes WHERE note IS NULL;
ALTER TABLE workout_notes ALTER COLUMN note NVARCHAR(MAX) NOT NULL;
