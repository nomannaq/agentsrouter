-- name: CreateOrg :one
INSERT INTO orgs (name) VALUES ($1) RETURNING *;

-- name: ActiveAPIKeyByPrefix :one
SELECT * FROM api_keys WHERE prefix = $1 AND revoked_at IS NULL;
