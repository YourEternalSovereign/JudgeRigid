-- +goose Up
ALTER TABLE submission_attempts ADD COLUMN tests_started_at timestamptz;

CREATE TABLE judge_worker_heartbeats (
    execution_profile_id bigint NOT NULL REFERENCES execution_profiles (id) ON DELETE CASCADE,
    worker_id text NOT NULL,
    seen_at timestamptz NOT NULL,
    PRIMARY KEY (execution_profile_id, worker_id)
);

CREATE INDEX submission_attempts_recent_idx
    ON submission_attempts (finished_at) WHERE finished_at IS NOT NULL;
CREATE INDEX submission_attempts_started_idx
    ON submission_attempts (started_at);
CREATE INDEX outbox_events_submission_created_idx
    ON outbox_events (submission_id) WHERE event_type = 'submission.created';

-- +goose Down
DROP INDEX outbox_events_submission_created_idx;
DROP INDEX submission_attempts_started_idx;
DROP INDEX submission_attempts_recent_idx;
DROP TABLE judge_worker_heartbeats;
ALTER TABLE submission_attempts DROP COLUMN tests_started_at;
