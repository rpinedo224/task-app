-- name: ListStates :many
SELECT * FROM task_states
ORDER BY sort_order ASC, created_at ASC;

-- name: GetState :one
SELECT * FROM task_states WHERE id = ?;

-- name: GetFirstState :one
SELECT * FROM task_states
ORDER BY sort_order ASC, created_at ASC
LIMIT 1;

-- name: GetLastState :one
SELECT * FROM task_states
ORDER BY sort_order DESC, created_at DESC
LIMIT 1;

-- name: GetStateByName :one
SELECT * FROM task_states WHERE name = ?;

-- name: CountStates :one
SELECT count(*) FROM task_states;

-- name: InsertState :one
INSERT INTO task_states (id, name, sort_order, locked, created_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: RenameState :one
UPDATE task_states
SET name = ?
WHERE id = ?
RETURNING *;

-- name: UpdateStateOrder :exec
UPDATE task_states
SET sort_order = ?
WHERE id = ?;

-- name: MaxStateOrder :one
SELECT COALESCE(MAX(sort_order), -1) FROM task_states;

-- name: ReassignTasksToState :exec
UPDATE tasks
SET state_id = ?, updated_at = ?
WHERE state_id = ? AND deleted_at IS NULL;

-- name: DeleteState :exec
DELETE FROM task_states WHERE id = ?;
