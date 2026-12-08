package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"net/netip"
	"strconv"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/ratelimit"
)

type RequestLimiter interface {
	Allow(context.Context, string, ratelimit.Policy) (time.Duration, error)
}

var (
	registrationQuota = ratelimit.Policy{Burst: 5, Interval: time.Minute}
	loginQuota        = ratelimit.Policy{Burst: 10, Interval: 6 * time.Second}
	submissionQuota   = ratelimit.Policy{Burst: 10, Interval: 6 * time.Second}
)

func clientAddress(request *http.Request) string {
	peer, err := netip.ParseAddrPort(request.RemoteAddr)
	if err != nil {
		return "unknown"
	}
	addr := peer.Addr().Unmap().WithZone("")
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

// TrustClientAddress accepts an address only from the configured reverse proxy.
func TrustClientAddress(next http.Handler, trustedProxy netip.Addr) http.Handler {
	if !trustedProxy.IsValid() {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if err == nil && peer.Addr().Unmap() == trustedProxy.Unmap() {
			values := r.Header.Values("X-Real-IP")
			if len(values) == 1 {
				if client, err := netip.ParseAddr(values[0]); err == nil && client.Zone() == "" {
					r = r.WithContext(r.Context())
					r.RemoteAddr = netip.AddrPortFrom(client.Unmap(), 0).String()
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func limitByAddress(limiter RequestLimiter, action string, policy ratelimit.Policy, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if admitRequest(r.Context(), w, limiter, action+":"+clientAddress(r), policy) {
			next(w, r)
		}
	}
}

func admitRequest(ctx context.Context, w http.ResponseWriter, limiter RequestLimiter, key string, policy ratelimit.Policy) bool {
	if limiter == nil {
		return true
	}
	deadline, cancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer cancel()
	retry, err := limiter.Allow(deadline, key, policy)
	if err != nil {
		slog.WarnContext(ctx, "request rate limiter unavailable", "error", err)
		w.Header().Set("Retry-After", "1")
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "request limiter unavailable", http.StatusServiceUnavailable)
		return false
	}
	if retry > 0 {
		seconds := (retry + time.Second - 1) / time.Second
		w.Header().Set("Retry-After", strconv.FormatInt(int64(seconds), 10))
		w.Header().Set("Cache-Control", "no-store")
		http.Error(w, "too many requests", http.StatusTooManyRequests)
		return false
	}
	return true
}
