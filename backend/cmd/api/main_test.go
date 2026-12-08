package main

import (
	"context"
	"strings"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestRunValidatesConfiguration(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if err := run(t.Context()); err == nil {
		t.Fatal("missing database URL accepted")
	}
	t.Setenv("DATABASE_URL", "postgresql://user@localhost:5432/db")
	t.Setenv("JUDGE_EXECUTION_PROFILE_ID", "invalid")
	if err := run(t.Context()); err == nil {
		t.Fatal("invalid profile accepted")
	}
	t.Setenv("JUDGE_EXECUTION_PROFILE_ID", "1")
	t.Setenv("REDIS_URL", "http://127.0.0.1:6379")
	if err := run(t.Context()); err == nil || !strings.Contains(err.Error(), "configure request limiter") {
		t.Fatalf("expected invalid Redis configuration, got %v", err)
	}
	t.Setenv("REDIS_URL", "redis://127.0.0.1:6379/0")
	t.Setenv("JUDGE_TRUSTED_PROXY_ADDR", "127.0.0.0/8")
	if err := run(t.Context()); err == nil || !strings.Contains(err.Error(), "JUDGE_TRUSTED_PROXY_ADDR") {
		t.Fatalf("expected invalid proxy configuration, got %v", err)
	}
}

func TestAPICleanShutdown(t *testing.T) {
	f := testsupport.Database(t)
	t.Setenv("DATABASE_URL", f.DSN)
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")
	t.Setenv("JUDGE_EXECUTION_PROFILE_ID", "")
	t.Setenv("JUDGE_EXECUTION_PROFILE_KEY", "")
	t.Setenv("REDIS_URL", "redis://127.0.0.1:6379/0")
	t.Setenv("HTTP_ADDR", "invalid")
	if err := run(t.Context()); err == nil || !strings.Contains(err.Error(), "serve HTTP") {
		t.Fatalf("expected listen failure after resolving the default profile, got %v", err)
	}
	t.Setenv("HTTP_ADDR", "127.0.0.1:0")
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := run(ctx); err != nil {
		t.Fatal(err)
	}
}
