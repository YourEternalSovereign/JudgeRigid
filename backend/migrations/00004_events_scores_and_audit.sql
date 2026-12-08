-- +goose Up
CREATE TABLE outbox_events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    submission_id uuid NOT NULL REFERENCES submissions (id),
    event_type text NOT NULL,
    schema_version integer NOT NULL DEFAULT 1 CHECK (schema_version > 0),
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);

CREATE INDEX outbox_events_pending_idx
    ON outbox_events (created_at, id) WHERE published_at IS NULL;

CREATE TABLE processed_events (
    consumer_name text NOT NULL,
    event_id uuid NOT NULL,
    processed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (consumer_name, event_id)
);

CREATE TABLE user_task_scores (
    user_id bigint NOT NULL REFERENCES users (id),
    task_id bigint NOT NULL REFERENCES tasks (id),
    best_submission_id uuid NOT NULL,
    score integer NOT NULL CHECK (score >= 0),
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, task_id),
    FOREIGN KEY (user_id, best_submission_id) REFERENCES submissions (user_id, id)
);

CREATE TABLE audit_log (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_user_id bigint NOT NULL REFERENCES users (id),
    action text NOT NULL,
    entity_type text NOT NULL,
    entity_id text NOT NULL,
    details jsonb NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_log_entity_idx ON audit_log (entity_type, entity_id, created_at DESC);

-- +goose Down
DROP TABLE audit_log;
DROP TABLE user_task_scores;
DROP TABLE processed_events;
DROP TABLE outbox_events;
