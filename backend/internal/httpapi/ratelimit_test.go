package httpapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/ratelimit"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

type limiterFunc func(context.Context, string, ratelimit.Policy) (time.Duration, error)

func (f limiterFunc) Allow(ctx context.Context, key string, policy ratelimit.Policy) (time.Duration, error) {
	return f(ctx, key, policy)
}

func TestTrustClientAddressOnlyAcceptsTheProxy(t *testing.T) {
	proxy := netip.MustParseAddr("172.31.189.14")
	for _, tc := range []struct {
		peer    string
		values  []string
		address string
	}{
		{"172.31.189.14:1234", []string{"192.0.2.20"}, "192.0.2.20"},
		{"172.31.189.14:1234", []string{"2001:db8:7:8::9"}, "2001:db8:7:8::/64"},
		{"172.31.189.14:1234", []string{"192.0.2.20", "192.0.2.21"}, "172.31.189.14"},
		{"172.31.189.14:1234", []string{"192.0.2.20, 192.0.2.21"}, "172.31.189.14"},
		{"172.31.189.13:1234", []string{"192.0.2.20"}, "172.31.189.13"},
	} {
		req := httptest.NewRequest("GET", "/topics", nil)
		req.RemoteAddr = tc.peer
		req.Header["X-Real-Ip"] = tc.values
		handler := TrustClientAddress(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if got := clientAddress(r); got != tc.address {
				t.Errorf("peer %q, headers %v: got %q, want %q", tc.peer, tc.values, got, tc.address)
			}
		}), proxy)
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
}

func TestLimitsUsePeerAndFailClosed(t *testing.T) {
	for _, tc := range []struct {
		name, peer, wantKey, retryAfter string
		ttl                             time.Duration
		err                             error
		code                            int
	}{
		{"IPv4", "192.0.2.10:1234", "login:192.0.2.10", "", 0, nil, 204},
		{"IPv6 subnet", "[2001:db8:7:8:12::1]:4567", "login:2001:db8:7:8::/64", "2", 1100 * time.Millisecond, nil, 429},
		{"Redis unavailable", "[::ffff:192.0.2.10]:1234", "login:192.0.2.10", "1", 0, errors.New("unavailable"), 503},
		{"missing peer", "invalid", "login:unknown", "", 0, nil, 204},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limiter := limiterFunc(func(ctx context.Context, key string, policy ratelimit.Policy) (time.Duration, error) {
				if key != tc.wantKey || policy != loginQuota {
					t.Fatalf("limit inputs: %q %+v", key, policy)
				}
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("Redis call has no deadline")
				}
				return tc.ttl, tc.err
			})
			h := limitByAddress(limiter, "login", loginQuota, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(204)
			})
			req := httptest.NewRequest("POST", "/sessions", nil)
			req.RemoteAddr = tc.peer
			req.Header.Set("X-Forwarded-For", "198.51.100.20")
			response := httptest.NewRecorder()
			h(response, req)
			if response.Code != tc.code || response.Header().Get("Retry-After") != tc.retryAfter {
				t.Fatalf("got %d, retry %q; want %d, %q", response.Code, response.Header().Get("Retry-After"), tc.code, tc.retryAfter)
			}
		})
	}
}

func TestSubmissionIsThrottledByAuthenticatedUser(t *testing.T) {
	f := testsupport.Database(t)
	limiter := limiterFunc(func(_ context.Context, key string, p ratelimit.Policy) (time.Duration, error) {
		if key != "submission:user:"+strconv.FormatInt(f.UserID, 10) || p != submissionQuota {
			t.Fatalf("wrong submission limit: %q %+v", key, p)
		}
		return time.Second, nil
	})
	h := CreateSubmissionHandler(f.Pool, f.ProfileID, limiter)
	req := httptest.NewRequest("POST", "/submissions", strings.NewReader(`{"task_slug":"sample","source_code":"int main(){}"}`))
	req.Header.Set("Authorization", "Bearer "+testsupport.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "throttled")
	response := httptest.NewRecorder()
	h(response, req)
	if response.Code != http.StatusTooManyRequests || response.Header().Get("Retry-After") != "1" {
		t.Fatalf("submission was admitted: %d %v", response.Code, response.Header())
	}
	var count int
	if err := f.Pool.QueryRow(t.Context(), "select count(*) from submissions").Scan(&count); err != nil || count != 0 {
		t.Fatalf("throttled request wrote to database: %d %v", count, err)
	}
	ready := ReadyHandler(f.Pool, func(context.Context) error { return fmt.Errorf("Redis offline") })
	response = httptest.NewRecorder()
	ready(response, httptest.NewRequest("GET", "/health/ready", nil))
	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("unavailable limiter left API ready: %d", response.Code)
	}
}

func TestLoginRateLimitIsSharedBetweenHTTPInstances(t *testing.T) {
	url := os.Getenv("JUDGE_TEST_REDIS_URL")
	if url == "" {
		t.Skip("JUDGE_TEST_REDIS_URL is required for Redis integration tests")
	}
	var router [2]*http.ServeMux
	for i := range router {
		limiter, err := ratelimit.Open(url)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = limiter.Close() })
		router[i] = http.NewServeMux()
		if err := RegisterAccountRoutes(router[i], nil, limiter, nil); err != nil {
			t.Fatal(err)
		}
	}
	// Invalid JSON lets the test exercise admission without using a real account.
	seed := uint64(time.Now().UnixNano())
	peer := fmt.Sprintf("[2001:db8:%x:%x::1]:12345", uint16(seed>>16), uint16(seed))
	for i := range loginQuota.Burst + 1 {
		req := httptest.NewRequest("POST", "/sessions", strings.NewReader("{"))
		req.RemoteAddr = peer
		req.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router[i%len(router)].ServeHTTP(response, req)
		want := http.StatusBadRequest
		if i == loginQuota.Burst {
			want = http.StatusTooManyRequests
		}
		if response.Code != want {
			t.Fatalf("request %d: got %d, want %d", i+1, response.Code, want)
		}
	}
}
