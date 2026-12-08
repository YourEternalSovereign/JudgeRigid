package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ReadyHandler checks PostgreSQL and the request limiter.
func ReadyHandler(pool *pgxpool.Pool, pingLimiter func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()

		if pool.Ping(ctx) != nil || (pingLimiter != nil && pingLimiter(ctx) != nil) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
