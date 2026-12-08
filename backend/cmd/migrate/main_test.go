package main

import (
	"strings"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/testsupport"
)

func TestMigrationCommand(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	if err := run(t.Context(), "../../migrations"); err == nil {
		t.Fatal("missing database accepted")
	}
	f := testsupport.Database(t)
	t.Setenv("DATABASE_URL", f.DSN)
	if err := run(t.Context(), "../../migrations"); err != nil {
		t.Fatalf("reapplying migrations: %v", err)
	}
	if err := run(t.Context(), t.TempDir()); err == nil {
		t.Fatal("empty migration directory accepted")
	}
	t.Setenv("DATABASE_URL", "postgresql://user@127.0.0.1:1/db?sslmode=disable")
	if err := run(t.Context(), "../../migrations"); err == nil || !strings.Contains(err.Error(), "apply migrations") {
		t.Fatalf("migration did not report an unavailable database: %v", err)
	}
}
