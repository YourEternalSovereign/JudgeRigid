package dispatch

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
)

const id = "0192ff25-aabc-744a-b807-63df5a755278"

func validEvent() *kgo.Record {
	return &kgo.Record{Key: []byte(id), Value: fmt.Appendf(nil, `{"submission_id":%q}`, id), Headers: []kgo.RecordHeader{
		{Key: "event_id", Value: []byte(id)},
		{Key: "event_type", Value: []byte("submission.created")},
		{Key: "schema_version", Value: []byte("1")},
	}}
}

func TestDecodeKafkaEvent(t *testing.T) {
	e, err := decode(validEvent())
	if err != nil || e.eventID.String() != id || e.submissionID.String() != id {
		t.Fatalf("decode: %+v %v", e, err)
	}
	cases := map[string]func(*kgo.Record){
		"duplicate header": func(r *kgo.Record) { r.Headers = append(r.Headers, r.Headers[0]) },
		"unknown schema":   func(r *kgo.Record) { r.Headers[2].Value = []byte("2") },
		"event UUID":       func(r *kgo.Record) { r.Headers[0].Value = []byte("bad") },
		"malformed JSON":   func(r *kgo.Record) { r.Value = []byte("{") },
		"key mismatch":     func(r *kgo.Record) { r.Key = []byte("another") },
		"submission UUID":  func(r *kgo.Record) { r.Key, r.Value = []byte("bad"), []byte(`{"submission_id":"bad"}`) },
	}
	for name, edit := range cases {
		t.Run(name, func(t *testing.T) {
			record := validEvent()
			edit(record)
			if _, err := decode(record); err == nil {
				t.Fatal("invalid event was accepted")
			}
		})
	}
}

type stubConsumer struct {
	fetches kgo.Fetches
	steps   []string
	fail    error
}

func (s *stubConsumer) PollRecords(_ context.Context, max int) kgo.Fetches {
	s.steps = append(s.steps, fmt.Sprintf("poll %d", max))
	return s.fetches
}
func (s *stubConsumer) CommitRecords(_ context.Context, records ...*kgo.Record) error {
	for _, record := range records {
		s.steps = append(s.steps, fmt.Sprintf("commit %d/%d", record.Partition, record.Offset))
	}
	return s.fail
}
func (s *stubConsumer) AllowRebalance() { s.steps = append(s.steps, "rebalance") }

func TestOffsetCommitAfterDurableBatch(t *testing.T) {
	failed := errors.New("injected failure")
	for _, tc := range []struct {
		name      string
		db, kafka error
		want      []string
	}{
		{"success", nil, nil, []string{"persist 0/5", "persist 0/6", "persist 1/1", "commit 0/5", "commit 0/6", "commit 1/1"}},
		{"database failure", failed, nil, []string{"persist 0/5", "persist 0/6"}},
		{"commit failure", nil, failed, []string{"persist 0/5", "persist 0/6", "persist 1/1", "commit 0/5", "commit 0/6", "commit 1/1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := &stubConsumer{fail: tc.kafka}
			fetches := kgo.Fetches{{Topics: []kgo.FetchTopic{{Topic: "submissions", Partitions: []kgo.FetchPartition{
				{Partition: 0, Records: []*kgo.Record{{Partition: 0, Offset: 5}, {Partition: 0, Offset: 6}}},
				{Partition: 1, Records: []*kgo.Record{{Partition: 1, Offset: 1}}},
			}}}}}
			err := persistBatch(t.Context(), client, fetches, func(_ context.Context, record *kgo.Record) error {
				client.steps = append(client.steps, fmt.Sprintf("persist %d/%d", record.Partition, record.Offset))
				if record.Offset == 6 {
					return tc.db
				}
				return nil
			})
			wantErr := tc.db
			if wantErr == nil {
				wantErr = tc.kafka
			}
			if !errors.Is(err, wantErr) {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(client.steps, tc.want) {
				t.Fatalf("steps: %v, want %v", client.steps, tc.want)
			}
		})
	}
}

func TestConsumerReleasesRebalanceOnErrorsAndShutdown(t *testing.T) {
	failed := errors.New("Kafka poll failed")
	client := &stubConsumer{fetches: kgo.Fetches{{Topics: []kgo.FetchTopic{{Partitions: []kgo.FetchPartition{{Err: failed}}}}}}}
	if err := consume(t.Context(), client, nil); !errors.Is(err, failed) {
		t.Fatalf("poll error: %v", err)
	}
	if !reflect.DeepEqual(client.steps, []string{"poll 32", "rebalance"}) {
		t.Fatalf("steps: %v", client.steps)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := consume(ctx, client, nil); err != nil {
		t.Fatal(err)
	}
	if err := persistBatch(t.Context(), client, nil, nil); err != nil {
		t.Fatal(err)
	}
}
