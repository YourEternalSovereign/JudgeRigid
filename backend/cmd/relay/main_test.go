package main

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/dispatch"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestRelayStartup(t *testing.T) {
	t.Setenv("KAFKA_BROKERS", "")
	if err := run(t.Context()); err == nil {
		t.Fatal("missing brokers accepted")
	}
	t.Setenv("KAFKA_BROKERS", "localhost:9092")
	t.Setenv("KAFKA_SUBMISSIONS_TOPIC", "test")
	t.Setenv("DATABASE_URL", "")
	if err := run(t.Context()); err == nil {
		t.Fatal("missing database URL accepted")
	}
}

func TestRelayDeliversPendingEvent(t *testing.T) {
	brokers := os.Getenv("JUDGE_TEST_KAFKA_BROKERS")
	if brokers == "" {
		t.Skip("Kafka integration is disabled")
	}
	f := testsupport.Database(t)
	topic := testsupport.KafkaTopic(t, brokers)
	t.Setenv("KAFKA_BROKERS", brokers)
	t.Setenv("KAFKA_SUBMISSIONS_TOPIC", topic)
	t.Setenv("DATABASE_URL", f.DSN)
	if _, err := postgres.CreateSubmission(t.Context(), f.Pool, postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "relay",
	}); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(t.Context(), 6*time.Second)
	done := make(chan error, 1)
	go func() { done <- run(ctx) }()
	defer func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	for {
		var sent bool
		if err := f.Pool.QueryRow(ctx, "select published_at is not null from outbox_events").Scan(&sent); err != nil {
			t.Fatal(err)
		}
		if sent {
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func TestRelayReplaysPublishedSubmissionIntoEmptyTopic(t *testing.T) {
	brokers := os.Getenv("JUDGE_TEST_KAFKA_BROKERS")
	if brokers == "" {
		t.Skip("Kafka integration is disabled")
	}
	f := testsupport.Database(t)
	topic := testsupport.KafkaTopic(t, brokers)
	t.Setenv("KAFKA_BROKERS", brokers)
	t.Setenv("KAFKA_SUBMISSIONS_TOPIC", topic)
	t.Setenv("DATABASE_URL", f.DSN)
	receipt, err := postgres.CreateSubmission(t.Context(), f.Pool, postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "replay",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Pool.Exec(t.Context(), "update outbox_events set published_at=now()-interval '31 seconds'"); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithTimeout(t.Context(), 15*time.Second)
	client, err := dispatch.NewConsumer(strings.Fields(brokers), topic)
	if err != nil {
		stop()
		t.Fatal(err)
	}
	relayDone, consumerDone := make(chan error, 1), make(chan error, 1)
	go func() { relayDone <- run(ctx) }()
	go func() { consumerDone <- dispatch.Run(ctx, client, f.Pool) }()
	defer func() {
		stop()
		if err := <-relayDone; err != nil {
			t.Error(err)
		}
		if err := <-consumerDone; err != nil {
			t.Error(err)
		}
		client.CloseAllowingRebalance()
	}()
	for ctx.Err() == nil {
		attempt, err := postgres.ClaimSubmission(ctx, f.Pool, "restored", f.ProfileID)
		if err != nil {
			t.Fatal(err)
		}
		if attempt.ID != 0 {
			if attempt.SubmissionID.String() != receipt.ID || attempt.Number != 1 {
				t.Fatalf("unexpected replay: %+v", attempt)
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("published submission never reached the empty topic")
}

func TestRelayFailsIfRequiredServiceIsDown(t *testing.T) {
	t.Setenv("KAFKA_BROKERS", "127.0.0.1:1")
	t.Setenv("KAFKA_SUBMISSIONS_TOPIC", "unavailable")
	t.Setenv("DATABASE_URL", "postgresql://user@127.0.0.1:1/db?sslmode=disable")
	if err := run(t.Context()); err == nil || !strings.Contains(err.Error(), "connect relay to PostgreSQL") {
		t.Fatalf("expected PostgreSQL readiness failure: %v", err)
	}

	f := testsupport.Database(t)
	t.Setenv("DATABASE_URL", f.DSN)
	ctx, stop := context.WithTimeout(t.Context(), time.Second)
	defer stop()
	if err := run(ctx); err == nil || !strings.Contains(err.Error(), "connect relay to Kafka") {
		t.Fatalf("expected Kafka readiness failure: %v", err)
	}
}
