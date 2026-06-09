-- name: InsertChart :one
INSERT INTO charts (user_id, label, subject, convention, build_hash)
VALUES ($1, $2, $3, $4, decode($5, 'hex'))
ON CONFLICT (user_id, build_hash) DO NOTHING
RETURNING
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at;

-- name: UpsertChart :one
WITH inserted AS (
    INSERT INTO charts (user_id, label, subject, convention, build_hash)
    VALUES ($1, $2, $3, $4, decode($5, 'hex'))
    ON CONFLICT (user_id, build_hash) DO NOTHING
    RETURNING *
)
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM inserted
UNION ALL
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM charts
WHERE user_id = $1 AND build_hash = decode($5, 'hex')
LIMIT 1;

-- name: GetChart :one
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM charts
WHERE ($1 = '' OR user_id = $1)
  AND build_hash = decode($2, 'hex')
ORDER BY created_at, id
LIMIT 1;

-- name: ListCharts :many
SELECT
    id::text AS repository_key,
    encode(build_hash, 'hex') AS id,
    user_id,
    label,
    subject,
    convention,
    encode(build_hash, 'hex') AS build_hash,
    created_at
FROM charts
WHERE ($1 = '' OR user_id = $1)
  AND ($2::timestamptz IS NULL OR created_at > $2 OR (created_at = $2 AND id > $3::uuid))
ORDER BY created_at, id
LIMIT $4;

-- name: DeleteChart :execrows
DELETE FROM charts
WHERE build_hash = decode($1, 'hex');
