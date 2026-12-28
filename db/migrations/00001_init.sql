-- +goose Up
CREATE TABLE tasks (
    id            TEXT PRIMARY KEY,
    raw_input     TEXT NOT NULL,
    title         TEXT NOT NULL,
    category      TEXT NOT NULL DEFAULT 'Inbox',
    priority      TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('low', 'normal', 'high')),
    due_at        TEXT,
    status        TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'done', 'archived')),
    ai_status     TEXT NOT NULL DEFAULT 'pending' CHECK (ai_status IN ('pending', 'processing', 'done', 'failed')),
    ai_error      TEXT,
    retry_count   INTEGER NOT NULL DEFAULT 0,
    next_run_at   TEXT NOT NULL,
    external_refs TEXT NOT NULL DEFAULT '{}',
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    deleted_at    TEXT
);

CREATE INDEX idx_tasks_ai_queue ON tasks(ai_status, next_run_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_tasks_status   ON tasks(status, created_at) WHERE deleted_at IS NULL;

CREATE VIRTUAL TABLE tasks_fts USING fts5(
    title, raw_input, category,
    content='tasks', content_rowid='rowid'
);

-- +goose StatementBegin
CREATE TRIGGER tasks_ai AFTER INSERT ON tasks BEGIN
    INSERT INTO tasks_fts(rowid, title, raw_input, category)
    VALUES (new.rowid, new.title, new.raw_input, new.category);
END;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TRIGGER tasks_au AFTER UPDATE ON tasks BEGIN
    INSERT INTO tasks_fts(tasks_fts, rowid, title, raw_input, category)
    VALUES ('delete', old.rowid, old.title, old.raw_input, old.category);
    INSERT INTO tasks_fts(rowid, title, raw_input, category)
    VALUES (new.rowid, new.title, new.raw_input, new.category);
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS tasks_au;
DROP TRIGGER IF EXISTS tasks_ai;
DROP TABLE IF EXISTS tasks_fts;
DROP TABLE IF EXISTS tasks;
