package postgres_test

import (
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestRetentionKeepsRecentAndLatestSubmissionsAndPrunesInactiveHistory(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	if _, err := f.Pool.Exec(ctx, `
		insert into submissions (user_id, task_version_id, execution_profile_id, source_code, source_sha256, status, finished_at, created_at)
		select $1::bigint, $2::bigint, $3::bigint, 'past', sha256('past'::bytea), 'cancelled', now(), now() - interval '21 days' - n * interval '1 minute'
		from generate_series(1, 52) n
		union all select $1::bigint, $2::bigint, $3::bigint, 'recent', sha256('recent'::bytea), 'cancelled', now(), now() - interval '19 days'
	`, f.UserID, f.VersionID, f.ProfileID); err != nil {
		t.Fatal(err)
	}
	inactive := f
	inactive.UserID = f.OtherUserID
	id, event := submitted(t, inactive, "inactive")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	attempt := claim(t, f)
	if err := postgres.FinishAttempt(ctx, f.Pool, attempt, postgres.AttemptResult{
		Verdict: "accepted", Tests: []postgres.TestResult{{TestCaseID: f.TestID, Verdict: "accepted"}},
	}); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"update submissions set created_at = now() - interval '1 year 1 day' where id = $1",
		"update submission_requests set expires_at = now() - interval '1 day' where submission_id = $1",
		"insert into user_task_scores (user_id, task_id, best_submission_id, score) select s.user_id, v.task_id, s.id, 1 from submissions s join task_versions v on v.id = s.task_version_id where s.id = $1",
	} {
		if _, err := f.Pool.Exec(ctx, statement, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.Pool.Exec(ctx, `
		insert into submissions (user_id, task_version_id, execution_profile_id, source_code, source_sha256, created_at)
		values ($1, $2, $3, 'pending', sha256('pending'::bytea), now() - interval '2 years')
	`, f.OtherUserID, f.VersionID, f.ProfileID); err != nil {
		t.Fatal(err)
	}

	count := func(query string, args ...any) int {
		t.Helper()
		var value int
		if err := f.Pool.QueryRow(ctx, query, args...).Scan(&value); err != nil {
			t.Fatal(err)
		}
		return value
	}
	if got := count("select prune_submissions(false, 20)"); got != 4 {
		t.Fatalf("preview = %d", got)
	}
	if got := count("select count(*) from submissions"); got != 55 {
		t.Fatalf("preview modified submissions: %d", got)
	}
	if got := count("select prune_submissions(true, 2)"); got != 2 {
		t.Fatalf("first batch = %d", got)
	}
	if got := count("select prune_submissions(true, 20)"); got != 2 {
		t.Fatalf("second batch = %d", got)
	}
	if got := count("select prune_submissions(true, 20)"); got != 0 {
		t.Fatalf("second run was not idempotent: %d", got)
	}
	if got := count("select count(*) from submissions where user_id=$1", f.UserID); got != 50 {
		t.Fatalf("active history = %d", got)
	}
	if got := count("select count(*) from submissions where user_id=$1 and status='queued'", f.OtherUserID); got != 1 {
		t.Fatalf("old pending submission was deleted: %d", got)
	}
	for _, query := range []string{
		"select count(*) from submission_attempts", "select count(*) from submission_test_results",
		"select count(*) from submission_requests", "select count(*) from outbox_events", "select count(*) from processed_events",
	} {
		if got := count(query); got != 0 {
			t.Fatalf("dependent submission data remains: %s = %d", query, got)
		}
	}
	if got := count("select count(*) from user_task_scores where score=1 and best_submission_id is null"); got != 1 {
		t.Fatalf("aggregate score lost: %d", got)
	}
	if got := count("select count(*) from users"); got != 2 {
		t.Fatalf("account was deleted: %d", got)
	}
}
