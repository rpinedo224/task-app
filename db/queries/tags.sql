-- name: GetTagByName :one
SELECT * FROM tags WHERE name = ?;

-- name: InsertTag :one
INSERT INTO tags (id, name) VALUES (?, ?)
RETURNING *;

-- name: ListTagsForTask :many
SELECT tags.name FROM tags
JOIN task_tags ON task_tags.tag_id = tags.id
WHERE task_tags.task_id = ?
ORDER BY tags.name ASC;

-- name: ListAllTaskTags :many
SELECT task_tags.task_id, tags.name FROM task_tags
JOIN tags ON tags.id = task_tags.tag_id
ORDER BY tags.name ASC;

-- name: ClearTaskTags :exec
DELETE FROM task_tags WHERE task_id = ?;

-- name: AddTaskTag :exec
INSERT OR IGNORE INTO task_tags (task_id, tag_id) VALUES (?, ?);
