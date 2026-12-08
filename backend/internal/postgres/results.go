package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSubmissionNotFound = errors.New("submission not found")
	ErrSubmissionTerminal = errors.New("submission is already terminal")
)

const VisibleTestLimit = 5

type SubmissionStatus struct {
	ID            string     `json:"id"`
	TaskVersionID int64      `json:"task_version_id"`
	TaskSlug      string     `json:"task_slug"`
	TaskTitle     string     `json:"task_title"`
	Status        string     `json:"status"`
	Phase         *string    `json:"phase,omitempty"`
	Verdict       *string    `json:"verdict"`
	CreatedAt     time.Time  `json:"created_at"`
	FinishedAt    *time.Time `json:"finished_at"`
}

type SubmissionResult struct {
	SubmissionStatus
	QueueReason     *string                `json:"queue_reason,omitempty"`
	CompileOutput   *string                `json:"compile_output,omitempty"`
	Tests           []SubmissionTestResult `json:"tests"`
	PassedTests     int                    `json:"passed_tests"`
	ExecutedTests   int                    `json:"executed_tests"`
	ConfiguredTests int                    `json:"configured_tests"`
	DurationMS      *int64                 `json:"duration_ms"`
	PeakMemory      *int64                 `json:"peak_memory_bytes"`
}

type SubmissionTestResult struct {
	Position        int32   `json:"position"`
	Verdict         string  `json:"verdict"`
	DurationMS      *int64  `json:"duration_ms"`
	PeakMemoryBytes *int64  `json:"peak_memory_bytes"`
	PublicInput     *string `json:"public_input,omitempty"`
	PublicExpected  *string `json:"public_expected_output,omitempty"`
}

func ListSubmissions(ctx context.Context, pool *pgxpool.Pool, userID int64, before pgtype.UUID) ([]SubmissionStatus, error) {
	rows, err := pool.Query(ctx, `
		select s.id::text, s.task_version_id, t.slug as task_slug, v.title as task_title,
		       s.status, s.verdict, s.created_at, s.finished_at, `+SubmissionPhaseSQL+` as phase
		from submissions s join task_versions v on v.id = s.task_version_id join tasks t on t.id = v.task_id
		left join submission_attempts a on a.id = s.current_attempt_id
		where s.user_id = $1 and ($2::uuid is null or s.id < $2)
		order by s.id desc limit 50
	`, userID, before)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[SubmissionStatus])
}

func ReadLatestSubmission(ctx context.Context, pool *pgxpool.Pool, userID int64, slug string) (SubmissionResult, error) {
	var id pgtype.UUID
	err := pool.QueryRow(ctx, `
		select s.id from submissions s join task_versions v on v.id = s.task_version_id
		join tasks t on t.id = v.task_id where s.user_id = $1 and t.slug = $2
		order by s.id desc limit 1
	`, userID, slug).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return SubmissionResult{}, ErrSubmissionNotFound
	}
	if err != nil {
		return SubmissionResult{}, err
	}
	return ReadSubmission(ctx, pool, userID, id)
}

func ReadSubmission(ctx context.Context, pool *pgxpool.Pool, userID int64, id pgtype.UUID) (SubmissionResult, error) {
	limit := VisibleTestLimit
	return readSubmission(ctx, pool, userID, id, &limit)
}

func ReadStaffSubmission(ctx context.Context, pool *pgxpool.Pool, userID int64, id pgtype.UUID) (SubmissionResult, error) {
	return readSubmission(ctx, pool, userID, id, nil)
}

func readSubmission(ctx context.Context, pool *pgxpool.Pool, userID int64, id pgtype.UUID, testLimit *int) (SubmissionResult, error) {
	result := SubmissionResult{Tests: []SubmissionTestResult{}}
	var attempt pgtype.Int8
	err := pool.QueryRow(ctx, `
		select s.id::text, s.task_version_id, t.slug, v.title, s.status, s.verdict, s.created_at, s.finished_at,
		       s.current_attempt_id, a.compile_output, stats.passed, stats.executed, stats.duration, stats.memory,
		       `+SubmissionPhaseSQL+` as phase,
		       case when (`+SubmissionPhaseSQL+`) = 'waiting' then case
		         when not exists (select 1 from judge_worker_heartbeats h
		           where h.execution_profile_id = s.execution_profile_id
		             and h.seen_at > statement_timestamp() - make_interval(secs => $3::float8)) then 'worker_unavailable'
		         when s.dispatched_at is null and not exists (select 1 from outbox_events e
		           where e.submission_id = s.id and e.event_type = 'submission.created'
		             and e.published_at is not null) then 'awaiting_publish'
		         when s.dispatched_at is null then 'awaiting_dispatch'
		         when s.status = 'running' or s.available_at > statement_timestamp() then 'retry'
		         else 'awaiting_slot'
		       end end,
            (select count(*) from test_cases where task_version_id = v.id)
		from submissions s join task_versions v on v.id = s.task_version_id join tasks t on t.id = v.task_id
		left join submission_attempts a on a.id = s.current_attempt_id
		cross join lateral (
			select count(*) filter (where verdict = 'accepted') as passed, count(*) as executed,
			       sum(duration_ms)::bigint as duration, max(peak_memory_bytes) as memory
			from submission_test_results where attempt_id = a.id and s.status = 'finished'
		) stats
		where s.id = $1 and s.user_id = $2
	`, id, userID, workerFreshSeconds).Scan(&result.ID, &result.TaskVersionID, &result.TaskSlug, &result.TaskTitle, &result.Status, &result.Verdict,
		&result.CreatedAt, &result.FinishedAt, &attempt, &result.CompileOutput,
		&result.PassedTests, &result.ExecutedTests, &result.DurationMS, &result.PeakMemory, &result.Phase, &result.QueueReason, &result.ConfiguredTests)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, ErrSubmissionNotFound
	}
	if err != nil || result.Status != "finished" {
		return result, err
	}
	rows, err := pool.Query(ctx, `
		select t.position, r.verdict, r.duration_ms, r.peak_memory_bytes,
		       sample.input as public_input, sample.expected_output as public_expected
		from submission_test_results r join test_cases t on t.id = r.test_case_id
		left join lateral (
			select input, expected_output from task_examples
			where task_version_id = t.task_version_id and r.verdict <> 'accepted'
			  and convert_to(input, 'UTF8') = t.input
			  and convert_to(expected_output, 'UTF8') = any(t.expected_outputs)
			order by position limit 1
		) sample on true
		where r.attempt_id = $1
		order by t.position
		limit $2::integer
	`, attempt.Int64, testLimit)
	if err != nil {
		return result, err
	}
	result.Tests, err = pgx.CollectRows(rows, pgx.RowToStructByName[SubmissionTestResult])
	return result, err
}

func CancelSubmission(ctx context.Context, pool *pgxpool.Pool, userID int64, id pgtype.UUID) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		var status string
		var attempt pgtype.Int8
		err := tx.QueryRow(ctx, `
			select status, current_attempt_id from submissions
			where id = $1 and user_id = $2 for update
		`, id, userID).Scan(&status, &attempt)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSubmissionNotFound
		}
		if err != nil || status == "cancelled" {
			return err
		}
		if status != "queued" && status != "running" {
			return ErrSubmissionTerminal
		}
		if status == "running" {
			if _, err := tx.Exec(ctx, `
				update submission_attempts set status = 'cancelled', finished_at = now()
				where id = $1
			`, attempt.Int64); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, "update submissions set status = 'cancelled', finished_at = now() where id = $1", id)
		return err
	})
}
