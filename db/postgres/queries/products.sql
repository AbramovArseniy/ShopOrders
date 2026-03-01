-- name: ListProducts :many
SELECT p.id, p.name, p.description, p.price, u.name as unit_name FROM products p LEFT JOIN product_categories pc ON p.id = pc.product_id JOIN units u ON p.unit_id = u.id WHERE sqlc.arg('category_ids')::int[] IS NULL OR pc.category_id = ANY(sqlc.arg('category_ids')::int[]) GROUP BY p.id, u.name ORDER BY p.name, p.id;

-- name: AddProduct :one
INSERT INTO products (name, description, price, unit_id) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: AddCategory :one
INSERT INTO categories (name) VALUES ($1) RETURNING id;

-- name: AddProductCategory :exec
INSERT INTO product_categories (product_id, category_id) VALUES ($1, $2);

-- name: ListCategories :many
SELECT id, name FROM categories ORDER BY name, id;

-- name: GetProduct :one
SELECT p.id, p.name, p.description, p.price, u.name as unit_name FROM products p JOIN units u ON p.unit_id = u.id WHERE p.id = $1;

-- name: ListCategoriesForProduct :many
SELECT c.name FROM categories c JOIN product_categories pc ON c.id = pc.category_id WHERE pc.product_id = $1 ORDER BY c.name, c.id;

-- name: UpdateProduct :exec
UPDATE products SET name = COALESCE(sqlc.narg('name'), name), description = COALESCE(sqlc.narg('description'), description), price = COALESCE(sqlc.narg('price'), price), unit_id = COALESCE(sqlc.narg('unit_id'), unit_id) WHERE id = $1;

-- name: DeleteProductCategories :exec
DELETE FROM product_categories WHERE product_id = $1;