package postgres_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestSameActiveSourceCreatesOneSubmissionAndEvent(t *testing.T) {
	f := testsupport.Database(t)
	ctx := t.Context()
	type result struct {
		receipt postgres.SubmissionReceipt
		err     error
	}
	submit := func(userID, profileID int64, key, source string) (postgres.SubmissionReceipt, error) {
		return postgres.CreateSubmission(ctx, f.Pool, postgres.CreateSubmissionParams{
			UserID: userID, ExecutionProfileID: profileID, TaskSlug: "sample", SourceCode: source, IdempotencyKey: key,
		})
	}
	const source = "int main(){return 0;}"
	var group sync.WaitGroup
	results := make(chan result, 12)
	for i := range cap(results) {
		group.Go(func() {
			receipt, err := submit(f.UserID, f.ProfileID, fmt.Sprintf("distinct-%d", i), source)
			results <- result{receipt, err}
		})
	}
	group.Wait()
	close(results)
	var first postgres.SubmissionReceipt
	for r := range results {
		if r.err != nil || r.receipt.ID == "" {
			t.Fatalf("submission: %+v %v", r.receipt, r.err)
		}
		if first.ID == "" {
			first = r.receipt
		}
		if r.receipt != first {
			t.Fatalf("identical active source got two IDs: %+v %+v", first, r.receipt)
		}
	}
	var subs, outbox, requests int
	err := f.Pool.QueryRow(ctx, `select (select count(*) from submissions),
		(select count(*) from outbox_events), (select count(*) from submission_requests)`).Scan(&subs, &outbox, &requests)
	if err != nil || subs != 1 || outbox != 1 || requests != cap(results) {
		t.Fatalf("duplicate writes: submissions=%d events=%d keys=%d err=%v", subs, outbox, requests, err)
	}
	id := uuid(t, first.ID)
	var event pgtype.UUID
	if err := f.Pool.QueryRow(ctx, "select id from outbox_events where submission_id=$1", id).Scan(&event); err != nil {
		t.Fatal(err)
	}
	if err := postgres.DispatchSubmission(ctx, f.Pool, "test", event, id); err != nil {
		t.Fatal(err)
	}
	attempt := claim(t, f)
	if attempt.SubmissionID != id {
		t.Fatalf("claimed a different submission: %+v", attempt)
	}
	if got, err := submit(f.UserID, f.ProfileID, "during-run", source); err != nil || got != first {
		t.Fatalf("running submission was queued again: %+v %v", got, err)
	}
	if got, err := submit(f.OtherUserID, f.ProfileID, "other-user", source); err != nil || got.ID == first.ID {
		t.Fatalf("cross-user submission was shared: %+v %v", got, err)
	}
	if got, err := submit(f.UserID, f.ProfileID, "different-source", source+" "); err != nil || got.ID == first.ID {
		t.Fatalf("different exact bytes shared a submission: %+v %v", got, err)
	}
	var otherProfile int64
	if err := f.Pool.QueryRow(ctx, `insert into execution_profiles(language,image_digest,compile_args,runner_version)
		values ('cpp','other-image', array['-std=c++23'], 'test') returning id`).Scan(&otherProfile); err != nil {
		t.Fatal(err)
	}
	if got, err := submit(f.UserID, otherProfile, "other-profile", source); err != nil || got.ID == first.ID {
		t.Fatalf("different execution profile shared a submission: %+v %v", got, err)
	}

	if err := postgres.FinishAttempt(ctx, f.Pool, attempt, postgres.AttemptResult{Verdict: "accepted"}); err != nil {
		t.Fatal(err)
	}
	if got, err := submit(f.UserID, f.ProfileID, "during-run", source); err != nil || got != first {
		t.Fatalf("the same request key lost its durable receipt: %+v %v", got, err)
	}
	if got, err := submit(f.UserID, f.ProfileID, "after-run", source); err != nil || got.ID == first.ID {
		t.Fatalf("new request after completion did not create a new submission: %+v %v", got, err)
	}
}
