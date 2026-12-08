-- +goose Up
ALTER TABLE submission_requests DROP CONSTRAINT submission_requests_user_id_submission_id_fkey,
    ADD FOREIGN KEY (user_id, submission_id) REFERENCES submissions (user_id, id) ON DELETE CASCADE;
ALTER TABLE submission_attempts DROP CONSTRAINT submission_attempts_submission_id_fkey,
    ADD FOREIGN KEY (submission_id) REFERENCES submissions (id) ON DELETE CASCADE;
ALTER TABLE submission_test_results DROP CONSTRAINT submission_test_results_attempt_id_fkey,
    ADD FOREIGN KEY (attempt_id) REFERENCES submission_attempts (id) ON DELETE CASCADE;
ALTER TABLE outbox_events DROP CONSTRAINT outbox_events_submission_id_fkey,
    ADD FOREIGN KEY (submission_id) REFERENCES submissions (id) ON DELETE CASCADE;
ALTER TABLE processed_events ADD FOREIGN KEY (event_id) REFERENCES outbox_events (id) ON DELETE CASCADE NOT VALID;
ALTER TABLE user_task_scores ALTER COLUMN best_submission_id DROP NOT NULL,
    DROP CONSTRAINT user_task_scores_user_id_best_submission_id_fkey,
    ADD FOREIGN KEY (user_id, best_submission_id) REFERENCES submissions (user_id, id) ON DELETE SET NULL (best_submission_id);

CREATE INDEX submission_requests_submission_idx ON submission_requests (user_id, submission_id);
CREATE INDEX outbox_events_submission_idx ON outbox_events (submission_id);
CREATE INDEX processed_events_event_idx ON processed_events (event_id);
CREATE INDEX outbox_events_replay_idx ON outbox_events (published_at, id)
    WHERE event_type = 'submission.created' AND published_at IS NOT NULL;
CREATE INDEX submissions_pending_dispatch_idx ON submissions (id)
    WHERE status = 'queued' AND dispatched_at IS NULL;
CREATE INDEX submissions_retention_idx ON submissions (created_at, id)
    WHERE status IN ('finished', 'cancelled', 'failed');

-- +goose StatementBegin
CREATE FUNCTION prune_submissions(apply boolean, batch_size integer) RETURNS integer
LANGUAGE sql VOLATILE AS $$
    WITH candidates AS MATERIALIZED (
        SELECT s.id
        FROM submissions s
        WHERE s.status IN ('finished', 'cancelled', 'failed')
          AND s.created_at <= statement_timestamp() - interval '20 days'
          AND NOT EXISTS (
              SELECT 1 FROM submission_requests r
              WHERE r.user_id = s.user_id AND r.submission_id = s.id AND r.expires_at > statement_timestamp()
          )
          AND (
            NOT EXISTS (
                SELECT 1 FROM submissions recent
                WHERE recent.user_id = s.user_id AND recent.created_at >= statement_timestamp() - interval '1 year'
            )
            OR EXISTS (
                SELECT 1 FROM submissions newer
                WHERE newer.user_id = s.user_id AND (newer.created_at, newer.id) > (s.created_at, s.id)
                OFFSET 49
            )
          )
        ORDER BY s.created_at, s.id
        LIMIT greatest(1, least(batch_size, 500))
        FOR UPDATE OF s SKIP LOCKED
    ), removed AS (
        DELETE FROM submissions s USING candidates c WHERE apply AND s.id = c.id RETURNING s.id
    )
    SELECT CASE WHEN apply THEN (SELECT count(*) FROM removed)
                           ELSE (SELECT count(*) FROM candidates) END::integer
$$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION prune_submissions(boolean, integer) FROM PUBLIC;

-- +goose Down
DROP FUNCTION prune_submissions(boolean, integer);
DROP INDEX submissions_retention_idx, submissions_pending_dispatch_idx, outbox_events_replay_idx, processed_events_event_idx,
    outbox_events_submission_idx, submission_requests_submission_idx;
ALTER TABLE processed_events DROP CONSTRAINT processed_events_event_id_fkey;
-- A pruned historical submission cannot be restored by rolling back the schema.
DELETE FROM user_task_scores WHERE best_submission_id IS NULL;
ALTER TABLE user_task_scores ALTER COLUMN best_submission_id SET NOT NULL,
    DROP CONSTRAINT user_task_scores_user_id_best_submission_id_fkey,
    ADD FOREIGN KEY (user_id, best_submission_id) REFERENCES submissions (user_id, id);
ALTER TABLE outbox_events DROP CONSTRAINT outbox_events_submission_id_fkey,
    ADD FOREIGN KEY (submission_id) REFERENCES submissions (id);
ALTER TABLE submission_test_results DROP CONSTRAINT submission_test_results_attempt_id_fkey,
    ADD FOREIGN KEY (attempt_id) REFERENCES submission_attempts (id);
ALTER TABLE submission_attempts DROP CONSTRAINT submission_attempts_submission_id_fkey,
    ADD FOREIGN KEY (submission_id) REFERENCES submissions (id);
ALTER TABLE submission_requests DROP CONSTRAINT submission_requests_user_id_submission_id_fkey,
    ADD FOREIGN KEY (user_id, submission_id) REFERENCES submissions (user_id, id);
