package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	idleInterval = 100 * time.Millisecond
	retryDelay   = time.Second
)

func run(ctx context.Context) error {

	brokers := strings.FieldsFunc(os.Getenv("KAFKA_BROKERS"), func(r rune) bool {
		return r == ',' || r == ' '
	})
	topic := strings.TrimSpace(os.Getenv("KAFKA_SUBMISSIONS_TOPIC"))
	if len(brokers) == 0 || topic == "" {
		return errors.New("KAFKA_BROKERS and KAFKA_SUBMISSIONS_TOPIC are required")
	}
	pool, err := postgres.OpenPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return fmt.Errorf("open PostgreSQL pool: %w", err)
	}
	defer pool.Close()

	producer, err := kgo.NewClient(
		kgo.SeedBrokers(brokers...),
		kgo.RequiredAcks(kgo.AllISRAcks()),
		kgo.RecordDeliveryTimeout(5*time.Second),
	)
	if err != nil {
		return fmt.Errorf("create Kafka producer: %w", err)
	}
	defer producer.Close()

	readyCtx, cancelReady := context.WithTimeout(ctx, 5*time.Second)
	defer cancelReady()
	if err := pool.Ping(readyCtx); err != nil {
		return fmt.Errorf("connect relay to PostgreSQL: %w", err)
	}
	if err := producer.Ping(readyCtx); err != nil {
		return fmt.Errorf("connect relay to Kafka: %w", err)
	}
	cancelReady()
	slog.Info("submission relay ready", "topic", topic)

	publish := func(ctx context.Context, event postgres.SubmissionEvent) error {
		record := &kgo.Record{
			Topic: topic, Key: []byte(event.SubmissionID), Value: event.Payload,
			Headers: []kgo.RecordHeader{
				{Key: "event_id", Value: []byte(event.ID)},
				{Key: "event_type", Value: []byte(event.Type)},
				{Key: "schema_version", Value: []byte(strconv.Itoa(int(event.SchemaVersion)))},
			},
		}
		return producer.ProduceSync(ctx, record).FirstErr()
	}

	for ctx.Err() == nil {
		sendCtx, cancelSend := context.WithTimeout(ctx, 8*time.Second)
		event, sent, err := postgres.PublishNextSubmissionEvent(sendCtx, pool, publish)
		cancelSend()
		if ctx.Err() != nil {
			return nil
		}
		delay := idleInterval
		if err != nil {
			slog.Error("outbox publish failed", "error", err)
			delay = retryDelay
		} else if sent {
			slog.Debug("submission event delivered", "event_id", event.ID, "submission_id", event.SubmissionID)
			continue
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
	}
	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		slog.Error("submission relay stopped", "error", err)
		os.Exit(1)
	}
}
