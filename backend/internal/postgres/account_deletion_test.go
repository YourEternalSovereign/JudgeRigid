package postgres_test

import (
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestDeleteUserCascadesSubmissionData(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	submissionID, eventID := submitted(t, f, "delete-account")
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", eventID, submissionID); err != nil {
		t.Fatal(err)
	}
	if err := postgres.FinishAttempt(ctx, f.Pool, claim(t, f), postgres.AttemptResult{
		Verdict: "accepted",
		Tests:   []postgres.TestResult{{TestCaseID: f.TestID, Verdict: "accepted"}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Pool.Exec(ctx, `
		insert into user_task_scores (user_id, task_id, best_submission_id, score)
		select s.user_id, v.task_id, s.id, 1
		from submissions s join task_versions v on v.id = s.task_version_id where s.id = $1
	`, submissionID); err != nil {
		t.Fatal(err)
	}
	other := f
	other.UserID = f.OtherUserID
	otherSubmissionID, _ := submitted(t, other, "keep-account")

	if _, err := f.Pool.Exec(ctx, "delete from users where id = $1", f.UserID); err != nil {
		t.Fatal(err)
	}
	for _, check := range []struct {
		query string
		args  []any
		want  int
	}{
		{"select count(*) from users where id = $1", []any{f.UserID}, 0},
		{"select count(*) from submissions where user_id = $1", []any{f.UserID}, 0},
		{"select count(*) from submission_requests where user_id = $1", []any{f.UserID}, 0},
		{"select count(*) from user_task_scores where user_id = $1", []any{f.UserID}, 0},
		{"select count(*) from submission_attempts where submission_id = $1", []any{submissionID}, 0},
		{"select count(*) from submission_test_results", nil, 0},
		{"select count(*) from outbox_events where submission_id = $1", []any{submissionID}, 0},
		{"select count(*) from processed_events where event_id = $1", []any{eventID}, 0},
		{"select count(*) from submissions where id = $1 and user_id = $2", []any{otherSubmissionID, f.OtherUserID}, 1},
	} {
		var got int
		if err := f.Pool.QueryRow(ctx, check.query, check.args...).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != check.want {
			t.Errorf("%s: got %d rows, want %d", check.query, got, check.want)
		}
	}
}
