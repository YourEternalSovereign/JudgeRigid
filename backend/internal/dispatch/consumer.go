// Package dispatch connects Kafka delivery to the durable submission queue in PostgreSQL.
package dispatch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/twmb/franz-go/pkg/kgo"
)

const Group = "judgerigid-dispatch-v1"

type event struct {
	eventID, submissionID pgtype.UUID
}

type consumer interface {
	PollRecords(context.Context, int) kgo.Fetches
	CommitRecords(context.Context, ...*kgo.Record) error
	AllowRebalance()
}

func NewConsumer(brokers []string, topic string) (*kgo.Client, error) {
	return kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.ConsumeTopics(topic),
		kgo.ConsumerGroup(Group),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.DisableAutoCommit(),
		kgo.BlockRebalanceOnPoll(),
	)
}

func Run(ctx context.Context, client *kgo.Client, pool *pgxpool.Pool) error {
	return consume(ctx, client, func(ctx context.Context, record *kgo.Record) error {
		e, err := decode(record)
		if err == nil {
			err = postgres.DispatchSubmission(ctx, pool, Group, e.eventID, e.submissionID)
			if !errors.Is(err, postgres.ErrUnknownDispatch) {
				return err
			}
		}
		slog.WarnContext(ctx, "rejecting submission event", "error", err, "partition", record.Partition, "offset", record.Offset)
		return postgres.RejectSubmissionEvent(ctx, pool, record.Topic, record.Partition, record.Offset, err.Error())
	})
}

func decode(record *kgo.Record) (event, error) {
	var e event
	var payload struct {
		SubmissionID string `json:"submission_id"`
	}
	headers := make(map[string]string, len(record.Headers))
	for _, header := range record.Headers {
		if _, duplicate := headers[header.Key]; duplicate {
			return e, errors.New("duplicate Kafka header")
		}
		headers[header.Key] = string(header.Value)
	}
	if headers["event_type"] != "submission.created" || headers["schema_version"] != "1" {
		return e, errors.New("unsupported Kafka submission event")
	}
	if err := e.eventID.Scan(headers["event_id"]); err != nil {
		return e, errors.New("invalid event ID")
	}
	if err := json.Unmarshal(record.Value, &payload); err != nil {
		return e, errors.New("invalid submission event JSON")
	}
	if payload.SubmissionID != string(record.Key) {
		return e, errors.New("submission ID does not match Kafka key")
	}
	if err := e.submissionID.Scan(payload.SubmissionID); err != nil {
		return e, errors.New("invalid submission ID")
	}
	return e, nil
}

func consume(ctx context.Context, client consumer, persist func(context.Context, *kgo.Record) error) error {
	for ctx.Err() == nil {
		fetches := client.PollRecords(ctx, 32)
		err := persistBatch(ctx, client, fetches, persist)
		client.AllowRebalance()
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func persistBatch(ctx context.Context, client consumer, fetches kgo.Fetches, persist func(context.Context, *kgo.Record) error) error {
	if err := fetches.Err(); err != nil {
		return fmt.Errorf("poll submission events: %w", err)
	}
	records := fetches.Records()
	if len(records) == 0 {
		return nil
	}
	batchCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	for _, record := range records {
		if err := persist(batchCtx, record); err != nil {
			return fmt.Errorf("persist submission event: %w", err)
		}
	}
	// Every preceding record in each partition is now durable.
	if err := client.CommitRecords(batchCtx, records...); err != nil {
		return fmt.Errorf("commit submission offsets: %w", err)
	}
	return nil
}
