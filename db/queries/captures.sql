-- name: InsertCapture :one
INSERT INTO captures (
    id, raw_text, granularity, next_run_at, created_at, updated_at
) VALUES (
    ?, ?, ?, ?, ?, ?
) RETURNING *;

-- name: GetCapture :one
SELECT * FROM captures WHERE id = ?;

-- name: CountCaptures :one
SELECT count(*) FROM captures;

-- name: ListOpenCaptures :many
SELECT * FROM captures
WHERE ai_status IN ('pending', 'processing', 'failed')
ORDER BY created_at ASC;

-- name: ClaimNextPendingCapture :one
UPDATE captures
SET ai_status = 'processing', updated_at = ?
WHERE id = (
    SELECT pending.id FROM captures AS pending
    WHERE pending.ai_status = 'pending'
      AND pending.next_run_at <= ?
    ORDER BY pending.created_at ASC
    LIMIT 1
)
RETURNING *;

-- name: CompleteCapture :exec
UPDATE captures
SET ai_status = 'done', ai_error = ?, model_output_json = ?, updated_at = ?
WHERE id = ?;

-- name: FailCapture :exec
UPDATE captures
SET ai_status = ?, ai_error = ?, retry_count = retry_count + 1,
    next_run_at = ?, updated_at = ?
WHERE id = ?;

-- name: RequeueCapture :exec
UPDATE captures
SET ai_status = 'pending', ai_error = NULL, next_run_at = ?, updated_at = ?
WHERE id = ? AND ai_status = 'failed';

-- name: DismissCapture :exec
UPDATE captures
SET ai_status = 'done', training_excluded = 1, updated_at = ?
WHERE id = ? AND ai_status = 'failed';

-- name: ReclaimStaleCaptures :exec
UPDATE captures
SET ai_status = 'pending', updated_at = ?
WHERE ai_status = 'processing'
  AND updated_at <= ?;

-- name: MarkCaptureEdited :exec
UPDATE captures
SET user_edited = 1, updated_at = ?
WHERE id = ?;

-- name: ListEditedTrainingCaptures :many
SELECT * FROM captures
WHERE ai_status = 'done'
  AND user_edited = 1
  AND training_excluded = 0
  AND model_output_json IS NOT NULL
ORDER BY created_at ASC;

-- name: ListAcceptedTrainingCaptures :many
SELECT * FROM captures
WHERE ai_status = 'done'
  AND user_edited = 0
  AND training_excluded = 0
  AND model_output_json IS NOT NULL
  AND created_at <= ?
ORDER BY created_at ASC;

-- name: MarkCaptureExported :exec
UPDATE captures
SET training_exported = 1, updated_at = ?
WHERE id = ?;
