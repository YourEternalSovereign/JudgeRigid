-- +goose Up
CREATE TABLE task_bookmarks (
    user_id bigint NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    task_id bigint NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, task_id)
);

CREATE INDEX task_bookmarks_task_idx ON task_bookmarks (task_id);

-- +goose Down
DROP TABLE task_bookmarks;
