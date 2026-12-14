-- +goose Up
ALTER TABLE ingredients
    ADD COLUMN approved BOOLEAN NOT NULL DEFAULT true,
    ADD COLUMN suggested_by UUID REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX idx_ingredients_pending ON ingredients(created_at DESC) WHERE approved = false;

-- +goose Down
DROP INDEX IF EXISTS idx_ingredients_pending;
ALTER TABLE ingredients
    DROP COLUMN IF EXISTS suggested_by,
    DROP COLUMN IF EXISTS approved;
