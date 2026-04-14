-- sql/queries/staff.sql
-- name: CreateStaff :one
INSERT INTO staff (name, username, password_hash, role, is_active, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetStaffById :one
SELECT * FROM staff WHERE id = $1;

-- name: GetStaffByUsername :one
SELECT * FROM staff WHERE username = $1;

-- name: GetAllStaff :many
SELECT * FROM staff ORDER BY name;

-- name: UpdateStaff :one
UPDATE staff
SET name = $2, role = $3, is_active = $4, updated_at = $5
WHERE id = $1
RETURNING *;
