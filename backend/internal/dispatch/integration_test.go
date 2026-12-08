package dispatch

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
	"github.com/twmb/franz-go/pkg/kgo"
)

func TestKafkaRedeliveryAndPoisonRecord(t *testing.T) {
	brokers := strings.Fields(os.Getenv("JUDGE_TEST_KAFKA_BROKERS"))
	if len(brokers) == 0 {
		t.Skip("JUDGE_TEST_KAFKA_BROKERS is required for Kafka integration tests")
	}
	f := testsupport.Database(t)
	ctx, cancel := context.WithTimeout(t.Context(), 25*time.Second)
	defer cancel()
	broker, err := kgo.NewClient(kgo.SeedBrokers(brokers...))
	if err != nil {
		t.Fatal(err)
	}
	defer broker.Close()
	topic := testsupport.KafkaTopic(t, strings.Join(brokers, " "))
	receipt, err := postgres.CreateSubmission(ctx, f.Pool, postgres.CreateSubmissionParams{
		UserID: f.UserID, ExecutionProfileID: f.ProfileID, TaskSlug: "sample", SourceCode: "int main(){}", IdempotencyKey: "kafka",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, sent, err := postgres.PublishNextSubmissionEvent(ctx, f.Pool, func(ctx context.Context, e postgres.SubmissionEvent) error {
		for range 2 {
			if err := broker.ProduceSync(ctx, &kgo.Record{Topic: topic, Key: []byte(e.SubmissionID), Value: e.Payload, Headers: []kgo.RecordHeader{
				{Key: "event_id", Value: []byte(e.ID)},
				{Key: "event_type", Value: []byte(e.Type)},
				{Key: "schema_version", Value: []byte("1")},
			}}).FirstErr(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil || !sent {
		t.Fatalf("publish: %t %v", sent, err)
	}
	if err := broker.ProduceSync(ctx, &kgo.Record{Topic: topic, Key: []byte(receipt.ID)}).FirstErr(); err != nil {
		t.Fatal(err)
	}
	consumer, err := NewConsumer(brokers, topic)
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.CloseAllowingRebalance()
	runCtx, stop := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- Run(runCtx, consumer, f.Pool) }()
	defer func() {
		stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}()
	for {
		var processed, rejected int
		err := f.Pool.QueryRow(ctx, "select (select count(*) from processed_events), (select count(*) from rejected_submission_events)").Scan(&processed, &rejected)
		if err != nil {
			t.Fatal(err)
		}
		committed := false
		for _, offset := range consumer.CommittedOffsets()[topic] {
			committed = committed || offset.Offset == 3
		}
		if processed == 1 && rejected == 1 && committed {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("Kafka event not dispatched")
		case <-time.After(40 * time.Millisecond):
		}
	}
	a, err := postgres.ClaimSubmission(ctx, f.Pool, "test-worker", f.ProfileID)
	if err != nil || a.SubmissionID.String() != receipt.ID {
		t.Fatalf("claim Kafka submission: %+v %v", a, err)
	}
}
