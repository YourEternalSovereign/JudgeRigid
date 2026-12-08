-- +goose Up
CREATE TABLE submissions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id bigint NOT NULL REFERENCES users (id),
    task_version_id bigint NOT NULL REFERENCES task_versions (id),
    execution_profile_id bigint NOT NULL REFERENCES execution_profiles (id),
    source_code text NOT NULL,
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'running', 'finished', 'cancelled', 'failed')),
    verdict text CHECK (verdict IN (
        'accepted', 'wrong_answer', 'compile_error', 'runtime_error',
        'time_limit_exceeded', 'memory_limit_exceeded', 'output_limit_exceeded'
    )),
    created_at timestamptz NOT NULL DEFAULT now(),
    available_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    UNIQUE (user_id, id),
    CHECK ((status = 'finished') = (verdict IS NOT NULL)),
    CHECK ((status IN ('finished', 'cancelled', 'failed')) = (finished_at IS NOT NULL))
);

CREATE INDEX submissions_queue_idx
    ON submissions (available_at, created_at, id) WHERE status = 'queued';
CREATE INDEX submissions_user_history_idx
    ON submissions (user_id, created_at DESC, id DESC);

CREATE TABLE submission_requests (
    user_id bigint NOT NULL REFERENCES users (id),
    idempotency_key text NOT NULL,
    request_hash bytea NOT NULL,
    submission_id uuid NOT NULL,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (user_id, idempotency_key),
    FOREIGN KEY (user_id, submission_id) REFERENCES submissions (user_id, id)
);

CREATE INDEX submission_requests_expiry_idx ON submission_requests (expires_at);

CREATE TABLE submission_attempts (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    submission_id uuid NOT NULL REFERENCES submissions (id),
    attempt_no integer NOT NULL CHECK (attempt_no > 0),
    worker_id text NOT NULL,
    status text NOT NULL
        CHECK (status IN ('running', 'finished', 'failed', 'expired', 'cancelled')),
    lease_until timestamptz NOT NULL,
    started_at timestamptz NOT NULL DEFAULT now(),
    finished_at timestamptz,
    compile_time_ms integer CHECK (compile_time_ms >= 0),
    error_code text,
    UNIQUE (submission_id, attempt_no),
    UNIQUE (submission_id, id),
    CHECK ((status = 'running') = (finished_at IS NULL))
);

CREATE UNIQUE INDEX submission_attempts_running_idx
    ON submission_attempts (submission_id) WHERE status = 'running';
CREATE INDEX submission_attempts_lease_idx
    ON submission_attempts (lease_until, id) WHERE status = 'running';

ALTER TABLE submissions
    ADD COLUMN current_attempt_id bigint,
    ADD CONSTRAINT submissions_current_attempt_fk
        FOREIGN KEY (id, current_attempt_id)
        REFERENCES submission_attempts (submission_id, id);

CREATE TABLE submission_test_results (
    attempt_id bigint NOT NULL REFERENCES submission_attempts (id),
    test_case_id bigint NOT NULL REFERENCES test_cases (id),
    verdict text NOT NULL CHECK (verdict IN (
        'accepted', 'wrong_answer', 'runtime_error',
        'time_limit_exceeded', 'memory_limit_exceeded', 'output_limit_exceeded'
    )),
    duration_ms integer CHECK (duration_ms >= 0),
    peak_memory_bytes bigint CHECK (peak_memory_bytes >= 0),
    PRIMARY KEY (attempt_id, test_case_id)
);

-- +goose Down
DROP TABLE submission_test_results;
ALTER TABLE submissions DROP COLUMN current_attempt_id;
DROP TABLE submission_attempts;
DROP TABLE submission_requests;
DROP TABLE submissions;
