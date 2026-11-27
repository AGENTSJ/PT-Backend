-- +goose Up
CREATE TABLE foods (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL UNIQUE,
    image_url  TEXT,
    active     BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE food_servings (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    food_id       BIGINT           NOT NULL REFERENCES foods (id) ON DELETE CASCADE,
    servings_name TEXT             NOT NULL,
    quantity      DOUBLE PRECISION NOT NULL CHECK (quantity > 0)
);

CREATE INDEX idx_food_servings_food_id ON food_servings (food_id);

-- +goose Down
DROP TABLE food_servings;
DROP TABLE foods;
