-- +goose Up
ALTER TABLE tasks ADD COLUMN finished_at TEXT;
ALTER TABLE task_states ADD COLUMN locked INTEGER NOT NULL DEFAULT 0;

UPDATE task_states
SET locked = 1
WHERE id IN (
    '01900000-0000-7000-8000-000000000101',
    '01900000-0000-7000-8000-000000000103'
);

UPDATE task_states SET sort_order = 0 WHERE id = '01900000-0000-7000-8000-000000000101';
UPDATE task_states SET sort_order = 1 WHERE id = '01900000-0000-7000-8000-000000000102';
UPDATE task_states SET sort_order = 2 WHERE id = '01900000-0000-7000-8000-000000000103';

UPDATE tasks
SET starts_at = date('now', 'localtime')
WHERE starts_at IS NULL OR starts_at = '';

UPDATE tasks
SET due_at = starts_at
WHERE due_at IS NULL OR due_at = '';

UPDATE tasks
SET starts_at = due_at
WHERE (starts_at IS NULL OR starts_at = '') AND due_at IS NOT NULL AND due_at != '';

-- +goose Down
SELECT 1;
