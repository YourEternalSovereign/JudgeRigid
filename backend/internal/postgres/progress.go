package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

const workerFreshSeconds = 12

func RecordWorkerHeartbeat(ctx context.Context, pool *pgxpool.Pool, profileID int64, workerID string) error {
	_, err := pool.Exec(ctx, `
		insert into judge_worker_heartbeats values ($1, $2, clock_timestamp())
		on conflict (execution_profile_id, worker_id) do update set seen_at = excluded.seen_at
	`, profileID, workerID)
	return err
}

func RemoveWorkerHeartbeat(ctx context.Context, pool *pgxpool.Pool, profileID int64, workerID string) error {
	_, err := pool.Exec(ctx, `
		delete from judge_worker_heartbeats where execution_profile_id = $1 and worker_id = $2
	`, profileID, workerID)
	return err
}

func StartAttemptTests(ctx context.Context, pool *pgxpool.Pool, attempt Attempt, compileMS int64) error {
	tag, err := pool.Exec(ctx, `
		update submission_attempts a
		set tests_started_at = coalesce(a.tests_started_at, clock_timestamp()), compile_time_ms = $3
		from submissions s
		where s.id = $1 and s.status = 'running' and s.current_attempt_id = a.id
			and a.id = $2 and a.status = 'running' and a.lease_until > clock_timestamp()
	`, attempt.SubmissionID, attempt.ID, compileMS)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrStaleAttempt
	}
	return err
}

// SubmissionPhaseSQL expects submissions as s and their current attempt as a.
const SubmissionPhaseSQL = `
	case
		when s.status = 'queued' or (s.status = 'running' and a.lease_until <= statement_timestamp()) then 'waiting'
		when s.status = 'running' and a.tests_started_at is null then 'compiling'
		when s.status = 'running' then 'testing'
	end
`
