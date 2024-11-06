-- name: GetElection :one
SELECT * FROM election
WHERE id = ?;

-- name: CreateElection :one
INSERT INTO election (id, name, protocol, start, end)
VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: UpdateElection :one
UPDATE election
SET name = ?, start = ?, end = ?, protocol = ?
WHERE id = ?
RETURNING *;

-- name: DeleteElection :exec
DELETE FROM election
WHERE id = ?;

-- name: ListElections :many
SELECT * FROM election
ORDER BY name
LIMIT ? OFFSET ?;

-- name: GetCurrentElections :many
SELECT id FROM election
WHERE DATETIME('now') BETWEEN start AND end
ORDER BY name;
