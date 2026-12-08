// Package ratelimit stores shared request limits in Redis.
package ratelimit

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

type Policy struct {
	Burst    int
	Interval time.Duration
}

type Redis struct {
	client *redis.Client
}

// The key holds the next theoretical arrival time. Each allowed request
// advances it by one interval. The burst is how far ahead it may advance.
var take = redis.NewScript(`
local clock = redis.call("TIME")
local now = tonumber(clock[1]) * 1000 + math.floor(tonumber(clock[2]) / 1000)
local previous = tonumber(redis.call("GET", KEYS[1])) or now
local interval = tonumber(ARGV[1])
local next = math.max(previous, now) + interval
local retry = next - interval * tonumber(ARGV[2]) - now
if retry > 0 then
    return retry
end
redis.call("SET", KEYS[1], next, "PX", next - now)
return 0
`)

func Open(url string) (*Redis, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, errors.New("REDIS_URL must be a valid redis:// or rediss:// URL")
	}
	opts.ContextTimeoutEnabled = true
	opts.DialTimeout = 500 * time.Millisecond
	opts.ReadTimeout = 250 * time.Millisecond
	opts.WriteTimeout = 250 * time.Millisecond
	opts.PoolTimeout = 250 * time.Millisecond
	opts.MaxRetries = -1
	opts.PoolSize = 16
	return &Redis{client: redis.NewClient(opts)}, nil
}

// Allow returns zero when the request was admitted, or how long it must wait.
func (r *Redis) Allow(ctx context.Context, key string, policy Policy) (time.Duration, error) {
	if key == "" || policy.Interval < time.Millisecond || policy.Burst < 1 {
		return 0, errors.New("invalid rate limit policy")
	}
	ms, err := take.Run(ctx, r.client, []string{"judgerigid:limits:v1:" + key},
		policy.Interval.Milliseconds(), policy.Burst).Int64()
	return time.Duration(ms) * time.Millisecond, err
}

func (r *Redis) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

func (r *Redis) Close() error {
	return r.client.Close()
}
