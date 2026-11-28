-- +goose Up

-- auth_id is the user's ID at the auth provider.
CREATE TABLE users (
    id      BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name    TEXT NOT NULL,
    email   TEXT NOT NULL UNIQUE,
    auth_id TEXT NOT NULL UNIQUE,
    role    TEXT NOT NULL DEFAULT 'user' CHECK (role IN ('user', 'admin'))
);

-- The food catalog. user_id NULL is an app default food, visible to every
-- user and read-only to them; otherwise it is a custom food only its owner can
-- see. Every nutrient value is per 100 g of the food.
CREATE TABLE foods (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id   BIGINT REFERENCES users (id) ON DELETE CASCADE,
    name      TEXT    NOT NULL,
    image_url TEXT,
    active    BOOLEAN NOT NULL DEFAULT TRUE
);

-- Foods are soft-deleted (active = false) because logged foods keep pointing
-- at them, so only active foods need unique names. NULLs are distinct in a
-- unique index, so default foods need their own index. A custom food may share
-- a default food's name. These also serve the active-foods lookups.
CREATE UNIQUE INDEX uq_foods_user_active_name ON foods (user_id, lower(name)) WHERE active;
CREATE UNIQUE INDEX uq_foods_default_active_name ON foods (lower(name)) WHERE active AND user_id IS NULL;

CREATE TABLE food_servings (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    food_id       BIGINT           NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    servings_name TEXT             NOT NULL,
    in_grams      DOUBLE PRECISION NOT NULL CHECK (in_grams > 0),
    UNIQUE (food_id, servings_name)
);

CREATE TABLE macro_nutrients (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    food_id  BIGINT           NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    nutrient TEXT             NOT NULL CHECK (nutrient IN ('protein', 'fat', 'carbohydrate', 'fiber')),
    unit     TEXT             NOT NULL DEFAULT 'g' CHECK (unit = 'g'),
    value    DOUBLE PRECISION NOT NULL CHECK (value >= 0),
    UNIQUE (food_id, nutrient)
);

CREATE TABLE micro_nutrients (
    id       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    food_id  BIGINT           NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    nutrient TEXT             NOT NULL CHECK (nutrient IN (
        'vitaminA', 'vitaminC', 'vitaminD', 'vitaminE', 'vitaminK', 'thiamin',
        'riboflavin', 'niacin', 'vitaminB6', 'folate', 'vitaminB12',
        'pantothenicAcid', 'biotin', 'calcium', 'iron', 'magnesium',
        'phosphorus', 'potassium', 'sodium', 'zinc', 'copper', 'manganese',
        'selenium', 'iodine', 'chromium', 'molybdenum', 'fluoride', 'chloride'
    )),
    unit     TEXT             NOT NULL CHECK (unit IN ('mcg', 'mg')),
    value    DOUBLE PRECISION NOT NULL CHECK (value >= 0),
    UNIQUE (food_id, nutrient)
);

-- One row per user per tracked date.
CREATE TABLE days (
    id        BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id   BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    date_time DATE   NOT NULL,
    UNIQUE (user_id, date_time)
);

-- "order" is a reserved word in SQL, so the column is sort_order.
CREATE TABLE meals (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    day_id     BIGINT  NOT NULL REFERENCES days (id) ON DELETE CASCADE,
    meal_code  TEXT    NOT NULL CHECK (meal_code IN ('BreakFast', 'MorningSnacks', 'Lunch', 'EveningSnacks', 'Dinner')),
    sort_order INTEGER NOT NULL,
    UNIQUE (day_id, meal_code)
);

-- quantity is a number of servings: grams eaten = quantity * food_servings.in_grams.
-- No cascade from food_servings: a serving that has been logged can't be deleted.
CREATE TABLE logged_foods (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meal_id    BIGINT           NOT NULL REFERENCES meals (id) ON DELETE CASCADE,
    serving_id BIGINT           NOT NULL REFERENCES food_servings (id),
    quantity   DOUBLE PRECISION NOT NULL CHECK (quantity > 0)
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
