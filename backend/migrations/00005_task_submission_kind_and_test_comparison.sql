-- +goose Up
ALTER TABLE task_versions
    ADD COLUMN submission_kind text NOT NULL DEFAULT 'function',
    ALTER COLUMN function_signature DROP NOT NULL,
    ALTER COLUMN grader_source DROP NOT NULL,
    ADD CONSTRAINT task_versions_submission_kind_check CHECK (
        (submission_kind = 'function' AND function_signature IS NOT NULL AND grader_source IS NOT NULL)
        OR (submission_kind = 'program' AND function_signature IS NULL AND grader_source IS NULL)
    );

ALTER TABLE test_cases
    ADD COLUMN comparison_kind text NOT NULL DEFAULT 'exact',
    ADD COLUMN alternative_outputs bytea[] NOT NULL DEFAULT '{}',
    ADD CONSTRAINT test_cases_comparison_kind_check CHECK (
        comparison_kind IN (
            'exact', 'text_equals_folded', 'text_contains_folded',
            'numeric_sequence', 'numeric_multiset'
        )
    ),
    ADD CONSTRAINT test_cases_alternative_outputs_check CHECK (
        array_position(alternative_outputs, NULL::bytea) IS NULL
    );

-- +goose Down
-- +goose StatementBegin
DO $rollback$
BEGIN
    IF EXISTS (SELECT 1 FROM task_versions WHERE submission_kind = 'program')
       OR EXISTS (
           SELECT 1 FROM test_cases
           WHERE comparison_kind <> 'exact' OR cardinality(alternative_outputs) > 0
       )
    THEN
        RAISE EXCEPTION 'Cannot roll back while program tasks or extended test comparisons exist';
    END IF;
END;
$rollback$;
-- +goose StatementEnd

ALTER TABLE test_cases
    DROP COLUMN alternative_outputs,
    DROP COLUMN comparison_kind;

ALTER TABLE task_versions
    DROP CONSTRAINT task_versions_submission_kind_check,
    DROP COLUMN submission_kind,
    ALTER COLUMN function_signature SET NOT NULL,
    ALTER COLUMN grader_source SET NOT NULL;
