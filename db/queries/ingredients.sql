-- name: CreateIngredient :one
INSERT INTO ingredients (id, name, protein, fat, carbohydrates, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    $1, -- name
    $2, -- protein
    $3, -- fat
    $4, -- carbohydrates
    NOW(),
    NOW()
)
RETURNING id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by;

-- name: CreateIngredientSuggestion :one
INSERT INTO ingredients (id, name, protein, fat, carbohydrates, approved, suggested_by, created_at, updated_at)
VALUES (
    gen_random_uuid(),
    $1, -- name
    $2, -- protein
    $3, -- fat
    $4, -- carbohydrates
    false,
    $5, -- suggested_by
    NOW(),
    NOW()
)
RETURNING id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by;

-- name: GetIngredientById :one
SELECT id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by
FROM ingredients
WHERE id = $1 AND approved = true;

-- name: GetIngredientByName :one
SELECT id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by
FROM ingredients
WHERE name = $1;

-- name: ListIngredients :many
SELECT id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by
FROM ingredients
WHERE approved = true AND name ILIKE '%' || sqlc.arg('search_query')::text || '%'
ORDER BY name ASC
LIMIT $1 OFFSET $2;

-- name: ListPendingIngredients :many
SELECT
    i.id,
    i.name,
    i.protein,
    i.fat,
    i.carbohydrates,
    i.created_at,
    i.updated_at,
    i.suggested_by,
    u.username AS suggested_by_username
FROM ingredients i
LEFT JOIN users u ON u.id = i.suggested_by
WHERE i.approved = false
ORDER BY i.created_at DESC, i.id ASC
LIMIT $1 OFFSET $2;

-- name: UpdateIngredient :one
UPDATE ingredients
SET name = $2, protein = $3, fat = $4, carbohydrates = $5, updated_at = NOW()
WHERE id = $1
RETURNING id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by;

-- name: ApproveIngredient :one
UPDATE ingredients
SET approved = true, updated_at = NOW()
WHERE id = $1 AND approved = false
RETURNING id, name, protein, fat, carbohydrates, created_at, updated_at, approved, suggested_by;

-- name: DeleteIngredient :exec
DELETE FROM ingredients
WHERE id = $1;