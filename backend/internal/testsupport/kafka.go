package testsupport

import (
	"context"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/kmsg"
)

func KafkaTopic(t testing.TB, brokers string) string {
	t.Helper()
	client, err := kgo.NewClient(kgo.SeedBrokers(strings.Fields(brokers)...))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(client.Close)
	topic := "judge-integration-" + hex.EncodeToString(randBytes(8))
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request := kmsg.NewPtrCreateTopicsRequest()
	request.Topics = []kmsg.CreateTopicsRequestTopic{{Topic: topic, NumPartitions: 2, ReplicationFactor: 1}}
	response, err := request.RequestWith(ctx, client)
	if err != nil || len(response.Topics) != 1 || response.Topics[0].ErrorCode != 0 {
		t.Fatalf("create Kafka test topic: %v %v", response, err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		request := kmsg.NewPtrDeleteTopicsRequest()
		request.TopicNames = []string{topic}
		if _, err := request.RequestWith(ctx, client); err != nil {
			t.Error(err)
		}
	})
	return topic
}
