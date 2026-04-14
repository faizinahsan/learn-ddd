-- sql/queries/orders.sql
-- name: CreateOrder :one
INSERT INTO orders (order_number, staff_id, customer_name, customer_phone,
                    subtotal, tax_amount, discount_amount, total_amount,
                    payment_method, payment_status, order_status, notes, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING *;

-- name: GetOrderById :one
SELECT * FROM orders WHERE id = $1;

-- name: GetOrdersByStatus :many
SELECT * FROM orders WHERE order_status = $1 ORDER BY created_at DESC;

-- name: UpdateOrder :one
UPDATE orders
SET subtotal = $2, tax_amount = $3, discount_amount = $4, total_amount = $5,
    payment_method = $6, payment_status = $7, order_status = $8,
    notes = $9, updated_at = $10
WHERE id = $1
RETURNING *;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, menu_item_id, quantity, unit_price, total_price, special_instructions, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetOrderItemsByOrderId :many
SELECT * FROM order_items WHERE order_id = $1 ORDER BY created_at;
