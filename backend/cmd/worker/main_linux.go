package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/dispatch"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/judge"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/sandbox"
	"github.com/jackc/pgx/v5/pgxpool"
)

type config struct {
	profile postgres.ExecutionProfile
	slots   int
	paths   judge.Runner
	cgroup  string
	brokers []string
	topic   string
}

func readConfig(getenv func(string) string) (config, error) {
	var c config
	var err error
	c.profile, err = postgres.ExecutionProfileFromEnv(getenv)
	if err != nil {
		return c, err
	}
	c.slots = 1
	if value := getenv("JUDGE_WORKER_SLOTS"); value != "" {
		c.slots, err = strconv.Atoi(value)
		if err != nil || c.slots < 1 || c.slots > 16 {
			return c, errors.New("JUDGE_WORKER_SLOTS must be between 1 and 16")
		}
	}
	c.paths.NsJailPath = getenv("JUDGE_NSJAIL_PATH")
	c.paths.ProfilePath = getenv("JUDGE_COMPILE_PROFILE")
	c.paths.CheckerPath = getenv("JUDGE_CHECKER_PATH")
	c.paths.Workspace = getenv("JUDGE_WORKSPACE")
	c.cgroup = getenv("JUDGE_CGROUP_ROOT")
	for _, path := range []string{c.paths.NsJailPath, c.paths.ProfilePath, c.paths.CheckerPath, c.paths.Workspace} {
		if !filepath.IsAbs(path) || strings.ContainsRune(path, ':') {
			return c, errors.New("worker paths must be absolute and contain no colon")
		}
	}
	if c.cgroup != "" && !filepath.IsAbs(c.cgroup) {
		return c, errors.New("JUDGE_CGROUP_ROOT must be absolute")
	}
	c.topic = strings.TrimSpace(getenv("KAFKA_SUBMISSIONS_TOPIC"))
	c.brokers = strings.Fields(strings.ReplaceAll(getenv("KAFKA_BROKERS"), ",", " "))
	if c.topic == "" || len(c.brokers) == 0 {
		return c, errors.New("KAFKA_BROKERS and KAFKA_SUBMISSIONS_TOPIC are required")
	}
	return c, nil
}

func run(ctx context.Context, cfg config, databaseURL string) error {
	if cfg.cgroup == "" {
		data, err := os.ReadFile("/proc/self/cgroup")
		if err != nil {
			return err
		}
		cfg.cgroup, err = delegatedRoot(string(data))
		if err != nil {
			return err
		}
	}
	for _, entry := range []struct {
		path string
		exec bool
	}{{cfg.paths.NsJailPath, true}, {cfg.paths.ProfilePath, false}, {cfg.paths.CheckerPath, true}} {
		info, err := os.Stat(entry.path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || (entry.exec && info.Mode().Perm()&0o111 == 0) {
			return fmt.Errorf("invalid runtime file %q", entry.path)
		}
	}
	executor, err := sandbox.Open(cfg.cgroup)
	if err != nil {
		return fmt.Errorf("initialize sandbox: %w", err)
	}
	cfg.paths.Executor = executor
	cfg.paths.IsolateChecker = true
	host, err := os.Hostname()
	if err != nil {
		return err
	}
	workerID := fmt.Sprintf("%s:%d", host, os.Getpid())
	pool, err := postgres.OpenPool(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	startup, stop := context.WithTimeout(ctx, 5*time.Second)
	profileID, err := cfg.profile.Resolve(startup, pool)
	stop()
	if err != nil {
		return err
	}

	workerCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var group sync.WaitGroup
	group.Go(func() { heartbeat(workerCtx, pool, profileID, workerID) })
	for range cfg.slots {
		group.Go(func() { work(workerCtx, pool, cfg.paths, workerID, profileID) })
	}
	slog.InfoContext(ctx, "submission worker started", "worker_id", workerID, "slots", cfg.slots, "execution_profile_id", profileID)
	err = runDispatch(workerCtx, pool, cfg)
	cancel()
	group.Wait()
	return err
}

// Rejoin Kafka without stopping slots that can still claim work from PostgreSQL.
func runDispatch(ctx context.Context, pool *pgxpool.Pool, cfg config) error {
	for ctx.Err() == nil {
		client, err := dispatch.NewConsumer(cfg.brokers, cfg.topic)
		if err != nil {
			return err
		}
		err = dispatch.Run(ctx, client, pool)
		client.CloseAllowingRebalance()
		if ctx.Err() != nil {
			return nil
		}
		slog.WarnContext(ctx, "Kafka dispatch interrupted, retrying", "error", err)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
	return nil
}

func heartbeat(ctx context.Context, pool *pgxpool.Pool, profileID int64, workerID string) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	defer func() {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		defer cancel()
		if err := postgres.RemoveWorkerHeartbeat(cleanup, pool, profileID, workerID); err != nil {
			slog.WarnContext(cleanup, "remove worker heartbeat", "worker_id", workerID, "error", err)
		}
	}()
	for ctx.Err() == nil {
		write, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := postgres.RecordWorkerHeartbeat(write, pool, profileID, workerID)
		cancel()
		if err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "record worker heartbeat", "worker_id", workerID, "error", err)
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}

func delegatedRoot(data string) (string, error) {
	for line := range strings.Lines(data) {
		if path, ok := strings.CutPrefix(strings.TrimSpace(line), "0::"); ok && filepath.Base(path) == "supervisor" {
			return filepath.Join("/sys/fs/cgroup", filepath.Dir(path)), nil
		}
	}
	return "", errors.New("configure a dedicated JUDGE_CGROUP_ROOT or run with DelegateSubgroup=supervisor")
}

func work(ctx context.Context, pool *pgxpool.Pool, runner judge.Runner, workerID string, profileID int64) {
	for ctx.Err() == nil {
		claimCtx, stop := context.WithTimeout(ctx, 3*time.Second)
		attempt, err := postgres.ClaimSubmission(claimCtx, pool, workerID, profileID)
		stop()
		if err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "claim submission", "error", err)
		}
		if err == nil && attempt.ID != 0 {
			runAttempt(ctx, pool, runner, attempt)
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func runAttempt(ctx context.Context, pool *pgxpool.Pool, runner judge.Runner, attempt postgres.Attempt) {
	load, stopLoad := context.WithTimeout(ctx, 3*time.Second)
	task, err := postgres.LoadJudgeTask(load, pool, attempt.TaskVersionID)
	stopLoad()
	var result postgres.AttemptResult
	if err == nil {
		job, stop := context.WithTimeout(ctx, judge.AttemptBudget(task))
		watchDone := make(chan struct{})
		go func() {
			defer close(watchDone)
			watchAttempt(job, stop, pool, attempt)
		}()
		runner.OnTestsStart = func(ctx context.Context, compileMS int64) error {
			write, cancel := context.WithTimeout(ctx, time.Second)
			defer cancel()
			return postgres.StartAttemptTests(write, pool, attempt, compileMS)
		}
		result, err = runner.Judge(job, task, attempt.Source)
		if errors.Is(job.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("judging infrastructure budget exhausted: %w", job.Err())
		}
		stop()
		<-watchDone
	}
	if errors.Is(err, postgres.ErrStaleAttempt) {
		return
	}
	if err != nil {
		slog.ErrorContext(ctx, "judge attempt failed", "submission_id", attempt.SubmissionID.String(), "attempt_id", attempt.ID, "error", err)
		result = postgres.AttemptResult{ErrorCode: "judge_infrastructure"}
		if ctx.Err() != nil {
			result.ErrorCode = "worker_shutdown"
		}
	}
	// A stopped worker still releases the lease after it has cleaned the sandbox.
	finish, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if err := postgres.FinishAttempt(finish, pool, attempt, result); err != nil && !errors.Is(err, postgres.ErrStaleAttempt) {
		slog.ErrorContext(finish, "save submission verdict", "submission_id", attempt.SubmissionID.String(), "attempt_id", attempt.ID, "error", err)
	}
}

func watchAttempt(ctx context.Context, cancel context.CancelFunc, pool *pgxpool.Pool, attempt postgres.Attempt) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			check, stop := context.WithTimeout(ctx, time.Second)
			current, err := postgres.RenewAttempt(check, pool, attempt)
			stop()
			if err != nil || !current {
				cancel()
				return
			}
		}
	}
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cfg, err := readConfig(os.Getenv)
	if err == nil {
		err = run(ctx, cfg, os.Getenv("DATABASE_URL"))
	}
	if err != nil {
		slog.Error("submission worker stopped", "error", err)
		os.Exit(1)
	}
}
