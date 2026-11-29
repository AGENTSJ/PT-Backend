-- +goose Up

-- SQL Server conventions used in every migration:
-- * The database must use a case-insensitive collation (the default,
--   SQL_Latin1_General_CP1_CI_AS). Unique names and searches rely on it to
--   ignore case.
-- * Text limits are twice the API's character limits: NVARCHAR counts UTF-16
--   units, and characters such as emoji take two. Text without an API limit
--   is NVARCHAR(MAX).
-- * Timestamps are DATETIMEOFFSET defaulting to SYSUTCDATETIME(), so they
--   are stored in UTC.

-- auth_id is the user's ID at the auth provider. Its binary collation makes
-- it match exactly, case included, unlike the other text columns.
CREATE TABLE users (
    id      BIGINT IDENTITY(1, 1) PRIMARY KEY,
    name    NVARCHAR(200)                         NOT NULL,
    email   NVARCHAR(512)                         NOT NULL UNIQUE,
    auth_id NVARCHAR(256) COLLATE Latin1_General_BIN2 NOT NULL UNIQUE,
    role    NVARCHAR(10)                          NOT NULL DEFAULT N'user' CHECK (role IN (N'user', N'admin'))
);

-- The food catalog. user_id NULL is an app default food, visible to every
-- user and read-only to them; otherwise it is a custom food only its owner can
-- see. Every nutrient value is per 100 g of the food.
CREATE TABLE foods (
    id        BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id   BIGINT REFERENCES users (id) ON DELETE CASCADE,
    name      NVARCHAR(200) NOT NULL,
    image_url NVARCHAR(MAX),
    active    BIT           NOT NULL DEFAULT 1
);

-- Foods are soft-deleted (active = 0) because logged foods keep pointing at
-- them, so only active foods need unique names. SQL Server treats NULLs as
-- equal in a unique index, so this one index also keeps default foods
-- (user_id NULL) unique. A custom food may share a default food's name. It
-- also serves the active-foods lookups.
CREATE UNIQUE INDEX uq_foods_user_active_name ON foods (user_id, name) WHERE active = 1;

CREATE TABLE food_servings (
    id            BIGINT IDENTITY(1, 1) PRIMARY KEY,
    food_id       BIGINT        NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    servings_name NVARCHAR(100) NOT NULL,
    in_grams      FLOAT         NOT NULL CHECK (in_grams > 0),
    UNIQUE (food_id, servings_name)
);

CREATE TABLE macro_nutrients (
    id       BIGINT IDENTITY(1, 1) PRIMARY KEY,
    food_id  BIGINT       NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    nutrient NVARCHAR(20) NOT NULL CHECK (nutrient IN (N'protein', N'fat', N'carbohydrate', N'fiber')),
    unit     NVARCHAR(5)  NOT NULL DEFAULT N'g' CHECK (unit = N'g'),
    value    FLOAT        NOT NULL CHECK (value >= 0),
    UNIQUE (food_id, nutrient)
);

CREATE TABLE micro_nutrients (
    id       BIGINT IDENTITY(1, 1) PRIMARY KEY,
    food_id  BIGINT       NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    nutrient NVARCHAR(30) NOT NULL CHECK (nutrient IN (
        N'vitaminA', N'vitaminC', N'vitaminD', N'vitaminE', N'vitaminK', N'thiamin',
        N'riboflavin', N'niacin', N'vitaminB6', N'folate', N'vitaminB12',
        N'pantothenicAcid', N'biotin', N'calcium', N'iron', N'magnesium',
        N'phosphorus', N'potassium', N'sodium', N'zinc', N'copper', N'manganese',
        N'selenium', N'iodine', N'chromium', N'molybdenum', N'fluoride', N'chloride'
    )),
    unit     NVARCHAR(5)  NOT NULL CHECK (unit IN (N'mcg', N'mg')),
    value    FLOAT        NOT NULL CHECK (value >= 0),
    UNIQUE (food_id, nutrient)
);

-- One row per user per tracked date.
CREATE TABLE days (
    id        BIGINT IDENTITY(1, 1) PRIMARY KEY,
    user_id   BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    date_time DATE   NOT NULL,
    UNIQUE (user_id, date_time)
);

-- "order" is a reserved word in SQL, so the column is sort_order.
CREATE TABLE meals (
    id         BIGINT IDENTITY(1, 1) PRIMARY KEY,
    day_id     BIGINT       NOT NULL REFERENCES days (id) ON DELETE CASCADE,
    meal_code  NVARCHAR(20) NOT NULL CHECK (meal_code IN (N'BreakFast', N'MorningSnacks', N'Lunch', N'EveningSnacks', N'Dinner')),
    sort_order INT          NOT NULL,
    UNIQUE (day_id, meal_code)
);

-- quantity is a number of servings: grams eaten = quantity * food_servings.in_grams.
-- No cascade from food_servings: a serving that has been logged can't be deleted.
CREATE TABLE logged_foods (
    id         BIGINT IDENTITY(1, 1) PRIMARY KEY,
    meal_id    BIGINT NOT NULL REFERENCES meals (id) ON DELETE CASCADE,
    serving_id BIGINT NOT NULL REFERENCES food_servings (id),
    quantity   FLOAT  NOT NULL CHECK (quantity > 0)
);

CREATE INDEX idx_logged_foods_meal_id ON logged_foods (meal_id);
CREATE INDEX idx_logged_foods_serving_id ON logged_foods (serving_id);

-- +goose Down
DROP TABLE logged_foods;
DROP TABLE meals;
DROP TABLE days;
DROP TABLE micro_nutrients;
DROP TABLE macro_nutrients;
DROP TABLE food_servings;
DROP TABLE foods;
DROP TABLE users;
