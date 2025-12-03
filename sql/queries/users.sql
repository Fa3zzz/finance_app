-- name: CreateUser :one
INSERT INTO users (username, email , password_hash, created_at)
VALUES ($1, $2, $3, NOW())
RETURNING *;


-- name: UserLogin :one
UPDATE users
SET api_key = encode(gen_random_bytes(32), 'hex')
WHERE username = $1
RETURNING *;

-- name: GetUserByUsername :one
SELECT * FROM users
WHERE username = $1;


-- name: GetUserByAPIKey :one
SELECT * FROM users
WHERE api_key = $1;
