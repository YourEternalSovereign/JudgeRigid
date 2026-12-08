package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type JudgeMetrics struct {
	Queue, Compiling, Testing, Workers, InfrastructureErrors, RecentStarts int64
	OldestSeconds                                                          float64
	QueueP95, CompileP95, TestsP95, JudgeP95                               *float64
}

// ReadJudgeMetrics takes a consistent snapshot. Latencies and errors use a 15-minute window.
func ReadJudgeMetrics(ctx context.Context, pool *pgxpool.Pool, profileID int64) (JudgeMetrics, error) {
	var m JudgeMetrics
	err := pool.QueryRow(ctx, `
		with active as (
			select s.created_at, `+SubmissionPhaseSQL+` as phase
			from submissions s left join submission_attempts a on a.id = s.current_attempt_id
			where s.execution_profile_id = $1 and s.status in ('queued', 'running')
		), queue as (
			select count(*) filter (where phase = 'waiting') as waiting,
				count(*) filter (where phase = 'compiling') as compiling,
				count(*) filter (where phase = 'testing') as testing,
				coalesce(extract(epoch from statement_timestamp() - min(created_at)
					filter (where phase = 'waiting')), 0) as oldest
			from active
		), waits as (
			select percentile_cont(0.95) within group (order by extract(epoch from a.started_at - s.created_at)) as p95
			from submission_attempts a join submissions s on s.id = a.submission_id
			where s.execution_profile_id = $1 and a.attempt_no = 1
				and a.started_at > statement_timestamp() - interval '15 minutes'
		), starts as (
			select count(*) as n
			from submission_attempts a join submissions s on s.id = a.submission_id
			where s.execution_profile_id = $1 and a.started_at > statement_timestamp() - interval '1 minute'
		), recent as (
			select
				count(*) filter (where a.status in ('failed', 'expired')) as errors,
				percentile_cont(0.95) within group (order by a.compile_time_ms / 1000.0)
					filter (where a.status = 'finished') as compile_p95,
				percentile_cont(0.95) within group (order by extract(epoch from a.finished_at - a.tests_started_at))
					filter (where a.status = 'finished') as tests_p95,
				percentile_cont(0.95) within group (order by extract(epoch from a.finished_at - a.started_at))
					filter (where a.status = 'finished') as judge_p95
			from submission_attempts a join submissions s on s.id = a.submission_id
			where s.execution_profile_id = $1 and a.finished_at > statement_timestamp() - interval '15 minutes'
		)
		select waiting, compiling, testing, oldest::float8,
			(select count(*) from judge_worker_heartbeats where execution_profile_id = $1
				and seen_at > statement_timestamp() - make_interval(secs => $2::float8)),
			errors, starts.n, waits.p95, compile_p95, tests_p95, judge_p95
		from queue cross join waits cross join recent cross join starts
	`, profileID, workerFreshSeconds).Scan(&m.Queue, &m.Compiling, &m.Testing, &m.OldestSeconds,
		&m.Workers, &m.InfrastructureErrors, &m.RecentStarts, &m.QueueP95, &m.CompileP95, &m.TestsP95, &m.JudgeP95)
	return m, err
}
