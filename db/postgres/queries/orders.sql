-- name: ListOrders :many
SELECT
    o.id as order_id,
    o.user_id,
    o.order_date,
    os.id as status_id,
    os.status_name,
    SUM(oi.quantity * p.price)::double precision as total_price
FROM orders o
JOIN order_statuses os ON o.status_id = os.id
JOIN order_items oi ON o.id = oi.order_id
JOIN products p ON oi.product_id = p.id
WHERE o.user_id = sqlc.arg('user_id')::bigint
    AND (
        array_length(sqlc.narg('status_ids')::int[], 1) IS NULL
        OR os.id = ANY(sqlc.narg('status_ids')::int[])
    )
    AND (
        sqlc.narg('order_date_from')::timestamp IS NULL
        OR o.order_date >= sqlc.narg('order_date_from')::timestamp
    )
    AND (
        sqlc.narg('order_date_to')::timestamp IS NULL
        OR o.order_date <= sqlc.narg('order_date_to')::timestamp
    )
GROUP BY o.id, os.id
ORDER BY o.planned_completion_date;

-- name: GetOrder :one
SELECT  o.id as order_id,
    o.user_id,
    o.order_date,
    o.planned_completion_date,
    os.id as status_id,
    os.status_name
FROM orders o
JOIN order_statuses os ON o.status_id = os.id
WHERE o.id = $1 AND o.user_id = $2;

-- name: GetOrderItems :many
SELECT
    oi.id as order_item_id,
    oi.product_id,
    p.name as product_name,
    p.description as product_description,
    p.price as product_price,
    u.name as product_unit,
    oi.quantity
FROM order_items oi
JOIN products p ON oi.product_id = p.id
JOIN units u ON p.unit_id = u.id
WHERE oi.order_id = $1;

-- name: CreateOrder :one
INSERT INTO orders (user_id, planned_completion_date, status_id, order_date) VALUES ($1, $2, 1, now()) RETURNING id;

-- name: CreateOrderItem :one
INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3) RETURNING id;