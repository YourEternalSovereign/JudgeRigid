package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRedisReturnsNoClientForInvalidURL(t *testing.T) {
	for _, url := range []string{"", "http://localhost:6379"} {
		if r, err := Open(url); r != nil || err == nil {
			t.Fatalf("accepted invalid Redis connection address %q", url)
		}
	}
	r, err := Open("redis://localhost/0")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := r.Allow(t.Context(), "test", Policy{}); err == nil {
		t.Fatal("accepted invalid rate limit policy")
	}
}

func TestRedisSharesTheBurstAcrossClients(t *testing.T) {
	a := openTestRedis(t)
	b := openTestRedis(t)
	key := fmt.Sprintf("test:shared:%d", time.Now().UnixNano())
	policy := Policy{Burst: 5, Interval: time.Minute}
	var accepted atomic.Int64
	var group sync.WaitGroup
	for i := range 20 {
		group.Go(func() {
			client := a
			if i%2 == 1 {
				client = b
			}
			retry, err := client.Allow(t.Context(), key, policy)
			if err != nil {
				t.Error(err)
				return
			}
			switch {
			case retry == 0:
				accepted.Add(1)
			case retry > policy.Interval:
				t.Errorf("unexpected retry interval: %s", retry)
			}
		})
	}
	group.Wait()
	if got := accepted.Load(); got != int64(policy.Burst) {
		t.Fatalf("admitted %d concurrent requests, want %d", got, policy.Burst)
	}
	if retry, err := b.Allow(t.Context(), key+":other", policy); err != nil || retry != 0 {
		t.Fatalf("unrelated bucket was limited: %v, %v", retry, err)
	}
}

func TestRedisExpiresIdleBucketsAndRefills(t *testing.T) {
	r := openTestRedis(t)
	key := fmt.Sprintf("test:refill:%d", time.Now().UnixNano())
	policy := Policy{Burst: 1, Interval: 300 * time.Millisecond}
	if retry, err := r.Allow(t.Context(), key, policy); err != nil || retry != 0 {
		t.Fatalf("first request should pass: %s %v", retry, err)
	}
	if retry, err := r.Allow(t.Context(), key, policy); err != nil || retry <= 0 || retry > policy.Interval {
		t.Fatalf("second request should be delayed: %s %v", retry, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	for {
		n, err := r.client.Exists(ctx, "judgerigid:limits:v1:"+key).Result()
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if retry, err := r.Allow(t.Context(), key, policy); err != nil || retry != 0 {
		t.Fatalf("request should pass after refill: %s %v", retry, err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Allow(t.Context(), key, policy); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("closed client did not report a Redis failure: %v", err)
	}
}

func openTestRedis(t *testing.T) *Redis {
	t.Helper()
	url := os.Getenv("JUDGE_TEST_REDIS_URL")
	if url == "" {
		t.Skip("JUDGE_TEST_REDIS_URL is required for Redis integration tests")
	}
	r, err := Open(url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Close() })
	if err := r.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	return r
}
