package httpapi

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/jackc/pgx/v5/pgxpool"
)

func MetricsHandler(pool *pgxpool.Pool, profileID int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		m, err := postgres.ReadJudgeMetrics(ctx, pool, profileID)
		if err != nil {
			slog.ErrorContext(ctx, "read judge metrics", "error", err)
			http.Error(w, "judge metrics unavailable", http.StatusServiceUnavailable)
			return
		}
		var body bytes.Buffer
		fmt.Fprintf(&body, `# HELP judgerigid_queue_length Submissions waiting for dispatch, a slot or recovery.
# TYPE judgerigid_queue_length gauge
judgerigid_queue_length %d
# HELP judgerigid_queue_oldest_seconds Age of the oldest waiting submission.
# TYPE judgerigid_queue_oldest_seconds gauge
judgerigid_queue_oldest_seconds %g
# HELP judgerigid_active_submissions Current submissions by judging phase.
# TYPE judgerigid_active_submissions gauge
judgerigid_active_submissions{phase="compiling"} %d
judgerigid_active_submissions{phase="testing"} %d
# HELP judgerigid_workers_available Workers with a recent database heartbeat.
# TYPE judgerigid_workers_available gauge
judgerigid_workers_available %d
# HELP judgerigid_infrastructure_errors_15m Failed and expired attempts in the last 15 minutes.
# TYPE judgerigid_infrastructure_errors_15m gauge
judgerigid_infrastructure_errors_15m %d
# HELP judgerigid_attempts_started_1m Attempts started in the last minute.
# TYPE judgerigid_attempts_started_1m gauge
judgerigid_attempts_started_1m %d
# HELP judgerigid_phase_p95_seconds P95 of observed durations in the last 15 minutes.
# TYPE judgerigid_phase_p95_seconds gauge
`, m.Queue, m.OldestSeconds, m.Compiling, m.Testing, m.Workers, m.InfrastructureErrors, m.RecentStarts)
		for _, phase := range []struct {
			name    string
			seconds *float64
		}{
			{"waiting", m.QueueP95}, {"compiling", m.CompileP95},
			{"testing", m.TestsP95}, {"judging", m.JudgeP95},
		} {
			if phase.seconds != nil {
				fmt.Fprintf(&body, "judgerigid_phase_p95_seconds{phase=%q} %g\n", phase.name, *phase.seconds)
			}
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write(body.Bytes())
	}
}
