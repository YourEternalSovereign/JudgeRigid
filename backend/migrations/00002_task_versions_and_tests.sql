-- +goose Up
CREATE TABLE task_versions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_id bigint NOT NULL REFERENCES tasks (id),
    version integer NOT NULL CHECK (version > 0),
    title text NOT NULL,
    statement text NOT NULL,
    function_signature text NOT NULL,
    grader_source text NOT NULL,
    checker_kind text NOT NULL,
    time_limit_ms integer NOT NULL CHECK (time_limit_ms > 0),
    memory_limit_bytes bigint NOT NULL CHECK (memory_limit_bytes > 0),
    output_limit_bytes bigint NOT NULL CHECK (output_limit_bytes > 0),
    published_at timestamptz,
    UNIQUE (task_id, version),
    UNIQUE (task_id, id)
);

ALTER TABLE tasks
    ADD COLUMN published_version_id bigint,
    ADD CONSTRAINT tasks_published_version_fk
        FOREIGN KEY (id, published_version_id)
        REFERENCES task_versions (task_id, id);

CREATE TABLE task_examples (
    task_version_id bigint NOT NULL REFERENCES task_versions (id),
    position integer NOT NULL CHECK (position > 0),
    input text NOT NULL,
    expected_output text NOT NULL,
    PRIMARY KEY (task_version_id, position)
);

CREATE TABLE test_cases (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    task_version_id bigint NOT NULL REFERENCES task_versions (id),
    position integer NOT NULL CHECK (position > 0),
    input bytea NOT NULL,
    expected_output bytea NOT NULL,
    UNIQUE (task_version_id, position)
);

CREATE TABLE execution_profiles (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language text NOT NULL,
    image_digest text NOT NULL,
    compile_args text[] NOT NULL,
    runner_version text NOT NULL
);

-- +goose Down
DROP TABLE execution_profiles;
DROP TABLE test_cases;
DROP TABLE task_examples;
ALTER TABLE tasks DROP COLUMN published_version_id;
DROP TABLE task_versions;
