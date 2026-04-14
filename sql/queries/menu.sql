-- sql/queries/menu.sql
-- name: CreateMenuCategory :one
INSERT INTO menu_categories (name, description, is_active, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetMenuCategoryById :one
SELECT * FROM menu_categories WHERE id = $1;

-- name: GetAllMenuCategories :many
SELECT * FROM menu_categories WHERE is_active = true ORDER BY name;

-- name: CreateMenuItem :one
INSERT INTO menu_items (category_id, name, description, price, cost, is_available, preparation_time, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: GetMenuItemById :one
SELECT * FROM menu_items WHERE id = $1 AND deleted_at IS NULL;

-- name: GetAvailableMenuItems :many
SELECT * FROM menu_items WHERE is_available = true AND deleted_at IS NULL ORDER BY name;

-- name: UpdateMenuItem :one
UPDATE menu_items
SET name = $2, description = $3, price = $4, cost = $5,
    is_available = $6, preparation_time = $7, updated_at = $8
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;
