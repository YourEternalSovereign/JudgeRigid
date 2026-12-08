-- +goose Up
ALTER TABLE submissions ADD COLUMN dispatched_at timestamptz;
ALTER TABLE submission_attempts ADD COLUMN compile_output text;

CREATE INDEX submissions_dispatched_idx
    ON submissions (execution_profile_id, available_at, created_at, id)
    WHERE status = 'queued' AND dispatched_at IS NOT NULL;

CREATE TABLE rejected_submission_events (
    topic text NOT NULL,
    partition_id integer NOT NULL,
    record_offset bigint NOT NULL,
    reason text NOT NULL,
    rejected_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (topic, partition_id, record_offset)
);

-- +goose Down
DROP TABLE rejected_submission_events;
ALTER TABLE submission_attempts DROP COLUMN compile_output;
DROP INDEX submissions_dispatched_idx;
ALTER TABLE submissions DROP COLUMN dispatched_at;
