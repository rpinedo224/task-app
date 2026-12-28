-- +goose Up
CREATE TABLE captures (
    id          TEXT PRIMARY KEY,
    raw_text    TEXT NOT NULL,
    granularity TEXT NOT NULL DEFAULT 'normal' CHECK (granularity IN ('coarse', 'normal', 'micro')),
    ai_status   TEXT NOT NULL DEFAULT 'pending' CHECK (ai_status IN ('pending', 'processing', 'done', 'failed')),
    ai_error    TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,
    next_run_at TEXT NOT NULL,
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL
);

CREATE INDEX idx_captures_ai_queue ON captures(ai_status, next_run_at);

ALTER TABLE tasks ADD COLUMN capture_id TEXT REFERENCES captures(id) ON DELETE SET NULL;
ALTER TABLE tasks ADD COLUMN parent_task_id TEXT REFERENCES tasks(id) ON DELETE CASCADE;
ALTER TABLE tasks ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0;

CREATE INDEX idx_tasks_capture ON tasks(capture_id);
CREATE INDEX idx_tasks_parent ON tasks(parent_task_id, sort_order);

INSERT INTO captures (
    id, raw_text, granularity, ai_status, retry_count, next_run_at, created_at, updated_at
)
SELECT
    id,
    raw_input,
    'normal',
    'done',
    retry_count,
    next_run_at,
    created_at,
    updated_at
FROM tasks;

UPDATE tasks SET capture_id = id, ai_status = 'done', ai_error = NULL;

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_parent;
DROP INDEX IF EXISTS idx_tasks_capture;
DROP INDEX IF EXISTS idx_captures_ai_queue;
DROP TABLE IF EXISTS captures;
