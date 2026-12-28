-- +goose Up
CREATE TABLE task_states (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    sort_order INTEGER NOT NULL,
    created_at TEXT NOT NULL
);

INSERT INTO task_states (id, name, sort_order, created_at) VALUES
    ('01900000-0000-7000-8000-000000000101', 'Not started', 0, '2026-01-01T00:00:00Z'),
    ('01900000-0000-7000-8000-000000000102', 'Started', 1, '2026-01-01T00:00:00Z'),
    ('01900000-0000-7000-8000-000000000103', 'Done', 2, '2026-01-01T00:00:00Z');

ALTER TABLE tasks ADD COLUMN state_id TEXT REFERENCES task_states(id);
ALTER TABLE tasks ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN starts_at TEXT;

UPDATE tasks
SET state_id = '01900000-0000-7000-8000-000000000101',
    description = CASE WHEN description = '' THEN raw_input ELSE description END;

CREATE INDEX idx_tasks_state ON tasks(state_id);

CREATE TABLE tags (
    id   TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE task_tags (
    task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    tag_id  TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (task_id, tag_id)
);

-- +goose Down
DROP TABLE IF EXISTS task_tags;
DROP TABLE IF EXISTS tags;
DROP INDEX IF EXISTS idx_tasks_state;
