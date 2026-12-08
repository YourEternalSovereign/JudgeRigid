package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	maxAttempts  = 3
	leaseSeconds = 15
)

var (
	ErrUnknownDispatch = errors.New("submission event does not match outbox")
	ErrStaleAttempt    = errors.New("submission attempt is no longer current")
)

type Attempt struct {
	ID            int64
	Number        int
	SubmissionID  pgtype.UUID
	TaskVersionID int64
	Source        []byte
}

type TestResult struct {
	TestCaseID      int64
	Verdict         string
	DurationMS      int64
	PeakMemoryBytes int64
}

type AttemptResult struct {
	Verdict       string
	CompileTimeMS int64
	CompileOutput string
	ErrorCode     string
	Tests         []TestResult
}

// DispatchSubmission records a Kafka event and makes its submission claimable in one transaction.
func DispatchSubmission(ctx context.Context, pool *pgxpool.Pool, group string, eventID, submissionID pgtype.UUID) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var id pgtype.UUID
		err := tx.QueryRow(ctx, `
			select e.id from submissions s join outbox_events e on e.submission_id = s.id
			where e.id = $1 and s.id = $2 and e.event_type = 'submission.created' and e.schema_version = 1
			for update of s
		`, eventID, submissionID).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUnknownDispatch
		}
		if err != nil {
			return err
		}
		result, err := tx.Exec(ctx, `
			insert into processed_events (consumer_name, event_id)
			values ($1, $2) on conflict do nothing
		`, group, eventID)
		if err != nil || result.RowsAffected() == 0 {
			return err
		}
		_, err = tx.Exec(ctx, `
			update submissions set dispatched_at = now()
			where id = $1 and dispatched_at is null
		`, submissionID)
		return err
	})
}

func RejectSubmissionEvent(ctx context.Context, pool *pgxpool.Pool, topic string, partition int32, offset int64, reason string) error {
	_, err := pool.Exec(ctx, `
		insert into rejected_submission_events (topic, partition_id, record_offset, reason)
		values ($1, $2, $3, $4) on conflict do nothing
	`, topic, partition, offset, reason)
	return err
}

// ClaimSubmission locks one submission and issues a new fencing token, the attempt ID.
func ClaimSubmission(ctx context.Context, pool *pgxpool.Pool, workerID string, profileID int64) (Attempt, error) {
	var attempt Attempt
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var previousID pgtype.Int8
		var status string
		err := tx.QueryRow(ctx, `
			select s.id, s.task_version_id, s.source_code, s.status, a.id, coalesce(a.attempt_no, 0) + 1
			from submissions s
			left join submission_attempts a on a.id = s.current_attempt_id
			where s.execution_profile_id = $1 and s.dispatched_at is not null
			  and ((s.status = 'queued' and s.available_at <= now())
			    or (s.status = 'running' and a.lease_until <= now()))
			order by s.available_at, s.created_at, s.id
			limit 1 for update of s skip locked
		`, profileID).Scan(&attempt.SubmissionID, &attempt.TaskVersionID, &attempt.Source, &status, &previousID, &attempt.Number)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if status == "running" {
			// A heartbeat may have renewed the lease since the selection snapshot.
			expired, err := tx.Exec(ctx, `
				update submission_attempts set status = 'expired', finished_at = clock_timestamp()
				where id = $1 and status = 'running' and lease_until <= clock_timestamp()
			`, previousID.Int64)
			if err != nil {
				return err
			}
			if expired.RowsAffected() == 0 {
				attempt = Attempt{}
				return nil
			}
		}
		if attempt.Number > maxAttempts {
			_, err := tx.Exec(ctx, `
				update submissions set status = 'failed', finished_at = now() where id = $1
			`, attempt.SubmissionID)
			return err
		}
		if err := tx.QueryRow(ctx, `
			insert into submission_attempts (submission_id, attempt_no, worker_id, status, lease_until)
			values ($1, $2, $3, 'running', clock_timestamp() + make_interval(secs => $4::float8))
			returning id
		`, attempt.SubmissionID, attempt.Number, workerID, leaseSeconds).Scan(&attempt.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			update submissions set status = 'running', current_attempt_id = $2 where id = $1
		`, attempt.SubmissionID, attempt.ID)
		return err
	})
	if err != nil {
		return Attempt{}, fmt.Errorf("claim submission: %w", err)
	}
	return attempt, nil
}

// FinishAttempt saves the current attempt's verdict or schedules an infrastructure retry.
func FinishAttempt(ctx context.Context, pool *pgxpool.Pool, attempt Attempt, result AttemptResult) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var number int
		err := tx.QueryRow(ctx, `
			select a.attempt_no
			from submissions s join submission_attempts a on a.id = s.current_attempt_id
			where s.id = $1 and s.current_attempt_id = $2 and s.status = 'running'
				and a.status = 'running' and a.lease_until > clock_timestamp()
			for update of s
		`, attempt.SubmissionID, attempt.ID).Scan(&number)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrStaleAttempt
		}
		if err != nil {
			return err
		}
		if result.ErrorCode != "" {
			if _, err := tx.Exec(ctx, `
				update submission_attempts set status = 'failed', finished_at = now(), error_code = $2
				where id = $1
			`, attempt.ID, result.ErrorCode); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				update submissions set
				  status = case when $2 then 'failed' else 'queued' end,
				  finished_at = case when $2 then now() end,
				  available_at = now() + make_interval(secs => $3::float8)
				where id = $1
			`, attempt.SubmissionID, number >= maxAttempts, number)
			return err
		}
		if len(result.Tests) > 0 {
			_, err := tx.CopyFrom(ctx, pgx.Identifier{"submission_test_results"},
				[]string{"attempt_id", "test_case_id", "verdict", "duration_ms", "peak_memory_bytes"},
				pgx.CopyFromSlice(len(result.Tests), func(i int) ([]any, error) {
					test := result.Tests[i]
					return []any{attempt.ID, test.TestCaseID, test.Verdict, test.DurationMS, test.PeakMemoryBytes}, nil
				}))
			if err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			update submission_attempts set status = 'finished', finished_at = now(), compile_time_ms = $2, compile_output = nullif($3, '')
			where id = $1
		`, attempt.ID, result.CompileTimeMS, result.CompileOutput); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			update submissions set status = 'finished', verdict = $2, finished_at = now()
			where id = $1
		`, attempt.SubmissionID, result.Verdict)
		return err
	})
}

// RenewAttempt extends an active lease without reviving expired or cancelled attempts.
func RenewAttempt(ctx context.Context, pool *pgxpool.Pool, attempt Attempt) (bool, error) {
	tag, err := pool.Exec(ctx, `
		update submission_attempts a
		set lease_until = clock_timestamp() + make_interval(secs => $3::float8)
		from submissions s
		where s.id = $1 and s.status = 'running' and s.current_attempt_id = a.id
			and a.id = $2 and a.submission_id = s.id and a.status = 'running'
			and a.lease_until > clock_timestamp()
	`, attempt.SubmissionID, attempt.ID, leaseSeconds)
	return tag.RowsAffected() == 1, err
}
