-- name: InsertRawTask :one
INSERT INTO tasks (
    id, raw_input, title, next_run_at, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?
) RETURNING *;

-- name: InsertExtractedTask :one
INSERT INTO tasks (
    id, capture_id, parent_task_id, sort_order, raw_input, title,
    category, priority, due_at, source_quote, time_phrase,
    state_id, description, starts_at,
    ai_status, next_run_at, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?,
    ?, ?, ?, ?, ?,
    ?, ?, ?,
    'done', ?, ?, ?
) RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = ? AND deleted_at IS NULL;

-- name: CountTasks :one
SELECT count(*) FROM tasks WHERE deleted_at IS NULL;

-- name: ListActiveTasks :many
SELECT * FROM tasks
WHERE deleted_at IS NULL AND status = ?
ORDER BY created_at DESC, sort_order ASC;

-- name: ListVisibleTasks :many
SELECT * FROM tasks
WHERE deleted_at IS NULL
ORDER BY created_at ASC, sort_order ASC;

-- name: ListRecentTopLevel :many
SELECT * FROM tasks
WHERE deleted_at IS NULL AND parent_task_id IS NULL
ORDER BY created_at DESC
LIMIT 3;

-- name: ListChildTasks :many
SELECT * FROM tasks
WHERE parent_task_id = ? AND deleted_at IS NULL
ORDER BY sort_order ASC, created_at ASC;

-- name: ListTasksByCapture :many
SELECT * FROM tasks
WHERE capture_id = ? AND deleted_at IS NULL
ORDER BY parent_task_id IS NOT NULL, sort_order ASC, created_at ASC;

-- name: ListAllVisibleTasks :many
SELECT * FROM tasks
WHERE deleted_at IS NULL;

-- name: ListAllTasks :many
SELECT * FROM tasks;

-- name: UpdateTaskExternalRefs :exec
UPDATE tasks
SET external_refs = ?, updated_at = ?
WHERE id = ?;

-- name: UpdateTaskFields :one
UPDATE tasks
SET title = ?, category = ?, priority = ?, due_at = ?,
    starts_at = ?, description = ?, state_id = ?,
    finished_at = ?, user_edited = 1, updated_at = ?
WHERE id = ? AND deleted_at IS NULL
RETURNING *;

-- name: UpdateTaskState :one
UPDATE tasks
SET state_id = ?, finished_at = ?, user_edited = 1, updated_at = ?
WHERE id = ? AND deleted_at IS NULL
RETURNING *;

-- name: UpdateTaskDates :exec
UPDATE tasks
SET starts_at = ?, due_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: SoftDeleteTask :exec
UPDATE tasks
SET deleted_at = ?, user_edited = 1, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: SoftDeleteChildren :exec
UPDATE tasks
SET deleted_at = ?, user_edited = 1, updated_at = ?
WHERE parent_task_id = ? AND deleted_at IS NULL;

-- name: ClaimNextPendingTask :one
UPDATE tasks
SET ai_status = 'processing', updated_at = ?
WHERE id = (
    SELECT pending.id FROM tasks AS pending
    WHERE pending.ai_status = 'pending'
      AND pending.deleted_at IS NULL
      AND pending.next_run_at <= ?
    ORDER BY pending.created_at ASC
    LIMIT 1
)
RETURNING *;

-- name: CompleteTaskAI :exec
UPDATE tasks
SET title = ?, category = ?, priority = ?, due_at = ?,
    ai_status = 'done', ai_error = NULL, updated_at = ?
WHERE id = ?;

-- name: FailTaskAI :exec
UPDATE tasks
SET ai_status = ?, ai_error = ?, retry_count = retry_count + 1,
    next_run_at = ?, updated_at = ?
WHERE id = ?;

-- name: ReclaimStaleProcessing :exec
UPDATE tasks
SET ai_status = 'pending', updated_at = ?
WHERE ai_status = 'processing'
  AND deleted_at IS NULL
  AND updated_at <= ?;
