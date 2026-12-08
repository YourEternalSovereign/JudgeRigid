package postgres_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestDefaultExecutionProfileQueuesForMatchingWorker(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	profile, err := postgres.ExecutionProfileFromEnv(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	id, err := profile.Resolve(ctx, f.Pool)
	if err != nil || id == f.ProfileID || id <= 0 {
		t.Fatalf("resolve default profile: %d, %v", id, err)
	}
	legacy, err := (postgres.ExecutionProfile{ID: f.ProfileID, Key: "missing"}).Resolve(ctx, f.Pool)
	if err != nil || legacy != f.ProfileID {
		t.Fatalf("resolve legacy profile: %d, %v", legacy, err)
	}
	if _, err := (postgres.ExecutionProfile{Key: "missing"}).Resolve(ctx, f.Pool); err == nil {
		t.Fatal("missing execution profile resolved")
	}
	legacyFixture := f
	f.ProfileID = id
	submission, event := submitted(t, f, "default-profile")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, submission); err != nil {
		t.Fatal(err)
	}
	wrongWorker, err := postgres.ClaimSubmission(ctx, f.Pool, "legacy-worker", legacyFixture.ProfileID)
	if err != nil || wrongWorker.ID != 0 {
		t.Fatalf("different profile claimed submission: %+v, %v", wrongWorker, err)
	}
	claim(t, f)
}

func uuid(t *testing.T, value string) (id pgtype.UUID) {
	t.Helper()
	if err := id.Scan(value); err != nil {
		t.Fatal(err)
	}
	return
}

func submitted(t *testing.T, f testsupport.Fixture, key string) (pgtype.UUID, pgtype.UUID) {
	t.Helper()
	ctx := t.Context()
	params := postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: key,
	}
	receipt, err := postgres.CreateSubmission(ctx, f.Pool, params)
	if err != nil || receipt.TaskVersionID != f.VersionID {
		t.Fatalf("create: %+v, %v", receipt, err)
	}
	retry, err := postgres.CreateSubmission(ctx, f.Pool, params)
	if retry != receipt || err != nil {
		t.Fatalf("retry: %+v, %v", retry, err)
	}
	params.SourceCode = "different"
	if _, err := postgres.CreateSubmission(ctx, f.Pool, params); !errors.Is(err, postgres.ErrIdempotencyConflict) {
		t.Fatalf("conflict: %v", err)
	}
	params.IdempotencyKey, params.TaskSlug = key+"-missing", "missing"
	if _, err := postgres.CreateSubmission(ctx, f.Pool, params); !errors.Is(err, postgres.ErrSubmissionTask) {
		t.Fatalf("missing task: %v", err)
	}
	id := uuid(t, receipt.ID)
	var eventID pgtype.UUID
	if err := f.Pool.QueryRow(ctx, "select id from outbox_events where submission_id=$1", id).Scan(&eventID); err != nil {
		t.Fatal(err)
	}
	return id, eventID
}

func claim(t *testing.T, f testsupport.Fixture) postgres.Attempt {
	t.Helper()
	attempt, err := postgres.ClaimSubmission(t.Context(), f.Pool, "test-worker", f.ProfileID)
	if err != nil {
		t.Fatal(err)
	}
	return attempt
}

func TestSubmissionLeaseAndVerdict(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	id, eventID := submitted(t, f, "lease")
	if claim(t, f).ID != 0 {
		t.Fatal("submission became claimable before Kafka dispatch")
	}
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", id, id); !errors.Is(err, postgres.ErrUnknownDispatch) {
		t.Fatalf("unrecognized event: %v", err)
	}
	fail := errors.New("Kafka unavailable")
	if _, _, err := postgres.PublishNextSubmissionEvent(ctx, f.Pool, func(context.Context, postgres.SubmissionEvent) error {
		return fail
	}); !errors.Is(err, fail) {
		t.Fatalf("publish failure: %v", err)
	}
	var called bool
	event, ok, err := postgres.PublishNextSubmissionEvent(ctx, f.Pool, func(_ context.Context, e postgres.SubmissionEvent) error {
		called = e.ID == eventID.String() && e.SubmissionID == id.String() && e.SchemaVersion == 1
		return nil
	})
	if err != nil || !called || !ok || event.ID != eventID.String() {
		t.Fatalf("publish: %+v, %t, %v", event, ok, err)
	}
	if _, sent, err := postgres.PublishNextSubmissionEvent(ctx, f.Pool, nil); sent || err != nil {
		t.Fatalf("expected empty outbox: %t %v", sent, err)
	}
	for range 2 {
		if err := postgres.DispatchSubmission(ctx, f.Pool, "test", eventID, id); err != nil {
			t.Fatal(err)
		}
	}
	var group sync.WaitGroup
	results := make(chan postgres.Attempt, 4)
	for range cap(results) {
		group.Go(func() {
			attempt, err := postgres.ClaimSubmission(ctx, f.Pool, "instance", f.ProfileID)
			if err != nil {
				t.Error(err)
			}
			results <- attempt
		})
	}
	group.Wait()
	close(results)
	var first postgres.Attempt
	for attempt := range results {
		if attempt.ID == 0 {
			continue
		}
		if first.ID != 0 {
			t.Fatal("multiple workers claimed the same submission")
		}
		first = attempt
	}
	if first.Number != 1 || first.SubmissionID != id {
		t.Fatalf("claim: %+v", first)
	}
	expectPhase := func(want string) {
		t.Helper()
		result, err := postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
		if err != nil || result.Phase == nil || *result.Phase != want {
			t.Fatalf("phase %q: %+v, %v", want, result, err)
		}
	}
	expectPhase("compiling")
	if err := postgres.StartAttemptTests(ctx, f.Pool, first, 12); err != nil {
		t.Fatal(err)
	}
	expectPhase("testing")
	var initialLease, renewedLease time.Time
	if err := f.Pool.QueryRow(ctx, `
		update submission_attempts set lease_until = now() + interval '5 seconds'
		where id = $1 returning lease_until
	`, first.ID).Scan(&initialLease); err != nil {
		t.Fatal(err)
	}
	if current, err := postgres.RenewAttempt(ctx, f.Pool, first); err != nil || !current {
		t.Fatalf("renew active attempt: %t %v", current, err)
	}
	if err := f.Pool.QueryRow(ctx, "select lease_until from submission_attempts where id = $1", first.ID).Scan(&renewedLease); err != nil {
		t.Fatal(err)
	}
	if !renewedLease.After(initialLease) {
		t.Fatalf("lease did not advance: %v -> %v", initialLease, renewedLease)
	}
	if _, err := f.Pool.Exec(ctx, "update submission_attempts set lease_until=now() where id=$1", first.ID); err != nil {
		t.Fatal(err)
	}
	if current, err := postgres.RenewAttempt(ctx, f.Pool, first); err != nil || current {
		t.Fatalf("expired attempt was renewed: %t %v", current, err)
	}
	expectPhase("waiting")
	second := claim(t, f)
	if second.ID == first.ID || second.Number != 2 {
		t.Fatalf("reclaim: %+v", second)
	}
	if err := postgres.StartAttemptTests(ctx, f.Pool, first, 12); !errors.Is(err, postgres.ErrStaleAttempt) {
		t.Fatalf("old attempt updated progress: %v", err)
	}
	expectPhase("compiling")
	res := postgres.AttemptResult{Verdict: "accepted", CompileTimeMS: 12, Tests: []postgres.TestResult{
		{TestCaseID: f.TestID, Verdict: "accepted", DurationMS: 3, PeakMemoryBytes: 123},
	}}
	if err := postgres.FinishAttempt(ctx, f.Pool, first, res); !errors.Is(err, postgres.ErrStaleAttempt) {
		t.Fatalf("old attempt overwrote result: %v", err)
	}
	if err := postgres.FinishAttempt(ctx, f.Pool, second, res); err != nil {
		t.Fatal(err)
	}
	current, err := postgres.RenewAttempt(ctx, f.Pool, second)
	if err != nil || current {
		t.Fatalf("terminal attempt still active: %t %v", current, err)
	}
	saved, err := postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || saved.Verdict == nil || *saved.Verdict != "accepted" || len(saved.Tests) != 1 || *saved.Tests[0].PeakMemoryBytes != 123 {
		t.Fatalf("saved result: %+v, %v", saved, err)
	}
	if _, err := postgres.ReadSubmission(ctx, f.Pool, f.OtherUserID, id); !errors.Is(err, postgres.ErrSubmissionNotFound) {
		t.Fatalf("other user read result: %v", err)
	}
	if err := postgres.CancelSubmission(ctx, f.Pool, f.UserID, id); !errors.Is(err, postgres.ErrSubmissionTerminal) {
		t.Fatalf("finished submission cancelled: %v", err)
	}
}

func TestClaimDoesNotStealRenewedLease(t *testing.T) {
	f := testsupport.Database(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	id, event := submitted(t, f, "concurrent-renewal")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	first := claim(t, f)
	if _, err := f.Pool.Exec(ctx, "update submission_attempts set lease_until=now() where id=$1", first.ID); err != nil {
		t.Fatal(err)
	}

	// Hold an uncommitted renewal so the claimant sees the expired lease in its snapshot.
	heartbeat, err := f.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer heartbeat.Rollback(t.Context())
	var heartbeatPID int32
	if err := heartbeat.QueryRow(ctx, `
		update submission_attempts set lease_until=now()+interval '1 minute'
		where id=$1 returning pg_backend_pid()
	`, first.ID).Scan(&heartbeatPID); err != nil {
		t.Fatal(err)
	}

	var second postgres.Attempt
	claimResult := make(chan error, 1)
	go func() {
		var err error
		second, err = postgres.ClaimSubmission(ctx, f.Pool, "other instance", f.ProfileID)
		claimResult <- err
	}()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting bool
		if err := f.Pool.QueryRow(ctx, `
			select exists (select 1 from pg_stat_activity
				where $1::integer = any(pg_blocking_pids(pid)))
		`, heartbeatPID).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			break
		}
		select {
		case err := <-claimResult:
			t.Fatalf("claim ended before it saw the concurrent renewal: %+v %v", second, err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-ticker.C:
		}
	}
	if err := heartbeat.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-claimResult; err != nil || second.ID != 0 {
		t.Fatalf("claim stole a renewed lease: %+v %v", second, err)
	}
}

func TestInfrastructureRetryAndCancellation(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	id, event := submitted(t, f, "retry")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	for number := 1; number <= 3; number++ {
		attempt := claim(t, f)
		if attempt.Number != number {
			t.Fatalf("attempt number: %d, want %d", attempt.Number, number)
		}
		if err := postgres.FinishAttempt(ctx, f.Pool, attempt, postgres.AttemptResult{ErrorCode: "test_error"}); err != nil {
			t.Fatal(err)
		}
		if _, err := f.Pool.Exec(ctx, "update submissions set available_at=now() where id=$1", id); err != nil {
			t.Fatal(err)
		}
	}
	state, err := postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || state.Status != "failed" || state.Verdict != nil || claim(t, f).ID != 0 {
		t.Fatalf("failed status: %+v %v", state, err)
	}
	id, event = submitted(t, f, "cancel")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	attempt := claim(t, f)
	current, err := postgres.RenewAttempt(ctx, f.Pool, attempt)
	if err != nil || !current {
		t.Fatalf("active attempt: %t %v", current, err)
	}
	for range 2 {
		if err := postgres.CancelSubmission(ctx, f.Pool, f.UserID, id); err != nil {
			t.Fatal(err)
		}
	}
	if err := postgres.FinishAttempt(ctx, f.Pool, attempt, postgres.AttemptResult{Verdict: "accepted"}); !errors.Is(err, postgres.ErrStaleAttempt) {
		t.Fatalf("cancelled attempt completed: %v", err)
	}
	state, err = postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || state.Status != "cancelled" || state.FinishedAt == nil {
		t.Fatalf("cancelled status: %+v %v", state, err)
	}
}

func TestCatalogAndPinnedVersion(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	topics, err := postgres.ListTopics(ctx, f.Pool)
	if err != nil || len(topics) != 1 || topics[0].Slug != "basic" {
		t.Fatalf("topics: %+v %v", topics, err)
	}
	published, err := postgres.ListTopicTasks(ctx, f.Pool, "basic")
	if err != nil || len(published) != 1 {
		t.Fatalf("topic tasks: %+v %v", published, err)
	}
	if _, err := postgres.ListTopicTasks(ctx, f.Pool, "missing"); !errors.Is(err, postgres.ErrTopicNotFound) {
		t.Fatal(err)
	}
	if _, err := postgres.GetTask(ctx, f.Pool, "sample"); err != nil {
		t.Fatal(err)
	}
	if _, err := postgres.GetTask(ctx, f.Pool, "missing"); !errors.Is(err, postgres.ErrTaskNotFound) {
		t.Fatal(err)
	}
	task, err := postgres.LoadJudgeTask(ctx, f.Pool, f.VersionID)
	if err != nil || len(task.TestCases) != 1 || string(task.TestCases[0].ExpectedOutputs[0]) != "abc" {
		t.Fatalf("task version: %+v %v", task, err)
	}
	if _, err := postgres.LoadJudgeTask(ctx, f.Pool, -1); err == nil {
		t.Fatal("missing task version was loaded")
	}
	id, _ := submitted(t, f, "source")
	s, err := postgres.LoadJudgeSubmission(ctx, f.Pool, id.String())
	if err != nil || s.TaskVersionID != f.VersionID || s.ExecutionProfileID != f.ProfileID || string(s.Source) != "int main(){}" {
		t.Fatalf("submission context: %+v %v", s, err)
	}
	if _, err := postgres.LoadJudgeSubmission(ctx, f.Pool, "invalid"); err == nil {
		t.Fatal("invalid UUID was loaded")
	}
}

func TestSubmissionTestVisibility(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	id, event := submitted(t, f, "visibility")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	attempt := claim(t, f)
	tests := []postgres.TestResult{{TestCaseID: f.TestID, Verdict: "accepted"}}
	for pos := 2; pos <= 14; pos++ {
		var id int64
		err := f.Pool.QueryRow(ctx, `insert into test_cases(task_version_id,position,input,expected_outputs)
			values ($1,$2,'private',array['hidden'::bytea]) returning id`, f.VersionID, pos).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		verdict := "accepted"
		if pos == 14 {
			verdict = "wrong_answer"
		}
		tests = append(tests, postgres.TestResult{TestCaseID: id, Verdict: verdict})
	}
	if err := postgres.FinishAttempt(ctx, f.Pool, attempt, postgres.AttemptResult{Verdict: "wrong_answer", Tests: tests}); err != nil {
		t.Fatal(err)
	}
	result, err := postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || len(result.Tests) != 5 || result.Tests[4].Position != 5 ||
		result.Verdict == nil || *result.Verdict != "wrong_answer" ||
		result.Tests[4].PublicInput != nil || result.Tests[4].PublicExpected != nil || result.ExecutedTests != 14 || result.PassedTests != 13 {
		t.Fatalf("student results: %+v %v", result, err)
	}
	staff, err := postgres.ReadStaffSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || len(staff.Tests) != 14 || staff.Tests[13].Position != 14 || staff.Tests[13].Verdict != "wrong_answer" {
		t.Fatalf("staff results: %+v %v", staff, err)
	}
	if latest, err := postgres.ReadLatestSubmission(ctx, f.Pool, f.UserID, "sample"); err != nil || latest.ID != result.ID || latest.TaskSlug != "sample" {
		t.Fatalf("latest result: %+v %v", latest, err)
	}
	if _, err := postgres.ReadLatestSubmission(ctx, f.Pool, f.OtherUserID, "sample"); !errors.Is(err, postgres.ErrSubmissionNotFound) {
		t.Fatalf("another user's latest result: %v", err)
	}

	id, event = submitted(t, f, "first-five")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	tests[1].Verdict = "wrong_answer"
	if err := postgres.FinishAttempt(ctx, f.Pool, claim(t, f), postgres.AttemptResult{Verdict: "wrong_answer", Tests: tests[:5]}); err != nil {
		t.Fatal(err)
	}
	result, err = postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || len(result.Tests) != 5 || result.Tests[1].Verdict != "wrong_answer" || result.Tests[4].Position != 5 ||
		result.ConfiguredTests != 14 || result.ExecutedTests != 5 {
		t.Fatalf("first five: %+v %v", result, err)
	}

	id, event = submitted(t, f, "public-example")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	if err := postgres.FinishAttempt(ctx, f.Pool, claim(t, f), postgres.AttemptResult{Verdict: "wrong_answer",
		Tests: []postgres.TestResult{{TestCaseID: f.TestID, Verdict: "wrong_answer"}}}); err != nil {
		t.Fatal(err)
	}
	result, err = postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || len(result.Tests) != 1 || result.Tests[0].PublicInput == nil ||
		result.Tests[0].PublicExpected == nil || *result.Tests[0].PublicExpected != "abc" {
		t.Fatalf("public failure result: %+v %v", result, err)
	}
}

func TestExpiredAttemptsExhausted(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	id, event := submitted(t, f, "expired")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	for n := 1; n <= 3; n++ {
		attempt := claim(t, f)
		if attempt.Number != n || attempt.ID == 0 {
			t.Fatalf("lease %d: %+v", n, attempt)
		}
		if _, err := f.Pool.Exec(ctx, "update submission_attempts set lease_until=now() where id=$1", attempt.ID); err != nil {
			t.Fatal(err)
		}
	}
	if attempt := claim(t, f); attempt.ID != 0 {
		t.Fatalf("unexpected fourth attempt: %+v", attempt)
	}
	result, err := postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || result.Status != "failed" || result.FinishedAt == nil {
		t.Fatalf("terminal state: %+v %v", result, err)
	}
}

func TestSubmissionTransactionsRollbackOnInvalidData(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	params := postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: -1, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "invalid-profile",
	}
	if _, err := postgres.CreateSubmission(ctx, f.Pool, params); err == nil {
		t.Fatal("missing execution profile accepted")
	}
	var submissions, events int
	if err := f.Pool.QueryRow(ctx, "select (select count(*) from submissions), (select count(*) from outbox_events)").Scan(&submissions, &events); err != nil ||
		submissions != 0 || events != 0 {
		t.Fatalf("partial submission write: %d %d %v", submissions, events, err)
	}
	id, event := submitted(t, f, "invalid-test-result")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	attempt := claim(t, f)
	invalid := postgres.AttemptResult{Verdict: "accepted", Tests: []postgres.TestResult{{TestCaseID: -1, Verdict: "accepted"}}}
	if err := postgres.FinishAttempt(ctx, f.Pool, attempt, invalid); err == nil {
		t.Fatal("invalid test accepted")
	}
	state, err := postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || state.Status != "running" || state.Verdict != nil {
		t.Fatalf("partial verdict write: %+v %v", state, err)
	}
	if err := postgres.FinishAttempt(ctx, f.Pool, attempt, postgres.AttemptResult{Verdict: "compile_error", CompileOutput: "invalid syntax"}); err != nil {
		t.Fatal(err)
	}
	state, err = postgres.ReadSubmission(ctx, f.Pool, f.UserID, id)
	if err != nil || state.Status != "finished" || state.CompileOutput == nil || *state.CompileOutput != "invalid syntax" {
		t.Fatalf("compiler diagnostic: %+v %v", state, err)
	}
	if _, err := f.Pool.Exec(ctx, "delete from test_cases"); err == nil {
		if _, err := postgres.LoadJudgeTask(ctx, f.Pool, f.VersionID); err == nil {
			t.Fatal("task with no tests accepted")
		}
	} else {
		t.Fatal(err)
	}
}

func TestNoSubmissionIsCommittedIfOutboxWriteFails(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	if _, err := f.Pool.Exec(ctx, "drop table outbox_events cascade"); err != nil {
		t.Fatal(err)
	}
	_, err := postgres.CreateSubmission(ctx, f.Pool, postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "no-outbox",
	})
	if err == nil || !strings.Contains(err.Error(), "insert submission event") {
		t.Fatalf("unexpected submission result: %v", err)
	}
	var submissions, requests int
	err = f.Pool.QueryRow(ctx, "select (select count(*) from submissions), (select count(*) from submission_requests)").Scan(&submissions, &requests)
	if err != nil || submissions != 0 || requests != 0 {
		t.Fatalf("partial write: %d submissions, %d requests, %v", submissions, requests, err)
	}
}

func TestDatabaseUnavailableDoesNotLookLikeEmptyQueue(t *testing.T) {
	f := testsupport.Database(t)
	f.Pool.Close()
	if _, err := postgres.ClaimSubmission(t.Context(), f.Pool, "worker", f.ProfileID); err == nil {
		t.Fatal("database failure reported as empty queue")
	}
	if _, err := postgres.ListSubmissions(t.Context(), f.Pool, f.UserID, pgtype.UUID{}); err == nil {
		t.Fatal("database failure reported as empty history")
	}
	if _, err := postgres.LoadJudgeSubmission(t.Context(), f.Pool, "0192ff25-aabc-744a-b807-63df5a755278"); err == nil {
		t.Fatal("failed to report database failure")
	}
}

func TestCatalogOnlyTaskDoesNotAcceptASubmission(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	if _, err := f.Pool.Exec(ctx, "delete from test_cases where task_version_id=$1", f.VersionID); err != nil {
		t.Fatal(err)
	}
	task, err := postgres.GetTask(ctx, f.Pool, "sample")
	if err != nil || task.JudgeAvailable {
		t.Fatalf("expected a visible catalog-only task: %+v, %v", task, err)
	}
	list, err := postgres.ListTopicTasks(ctx, f.Pool, "basic")
	if err != nil || len(list) != 1 || list[0].JudgeAvailable {
		t.Fatalf("expected a visible catalog-only task in topic: %+v, %v", list, err)
	}
	_, err = postgres.CreateSubmission(ctx, f.Pool, postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "catalog-only",
	})
	if !errors.Is(err, postgres.ErrSubmissionTask) {
		t.Fatalf("catalog-only task accepted a submission: %v", err)
	}
}
