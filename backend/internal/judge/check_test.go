package judge

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
)

func TestOutputCheckerStreamsMultipleResults(t *testing.T) {
	compiler, err := exec.LookPath("c++")
	if err != nil {
		t.Skip("C++ compiler unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	checkerPath := filepath.Join(t.TempDir(), "alic_iotest_v1")
	cmd := exec.CommandContext(ctx, compiler, "-std=c++23", "-O2",
		"../../checkers/alic_iotest_v1/main.cpp", "-o", checkerPath)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build checker: %v\n%s", err, output)
	}

	checker, err := startOutputChecker(ctx, checkerPath, "alic_iotest_v1")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if checker.cmd.ProcessState == nil {
			checker.cancel(context.Canceled)
			_ = checker.close()
		}
	})

	for _, tt := range []struct {
		rule     string
		actual   string
		expected [][]byte
		matched  bool
	}{
		{"exact", "wrong", [][]byte{[]byte("right")}, false},
		{"text_equals_folded", "ГОД ЗЕЛЁНОЙ КРЫСЫ\n", [][]byte{
			[]byte("Год зеленой крысы"), []byte("Год зелёной крысы"),
		}, true},
		{"exact", "line\n\x00", [][]byte{[]byte("line\n\x00")}, true},
		{"text_contains_folded", "Ответ: ОШИБКА\n", [][]byte{[]byte("Ошибка")}, true},
		{"numeric_sequence", "x=-1; y=2.5e0", [][]byte{[]byte("-1 2.5")}, true},
		{"numeric_sequence", "2 1", [][]byte{[]byte("1 2")}, false},
		{"numeric_multiset", "2 1 2", [][]byte{[]byte("1 2 2")}, true},
		{"numeric_multiset", "2 1", [][]byte{[]byte("1 2 2")}, false},
		{"numeric_multiset", "1e999", [][]byte{[]byte("1")}, false},
		{"alic_nonconsecutive_digits", "1 3 5 7 2", [][]byte{[]byte("")}, true},
		{"alic_nonconsecutive_digits", "1 2 5 7 3", [][]byte{[]byte("")}, false},
		{"alic_four_squares", "1 1 2 3", [][]byte{[]byte("15")}, true},
		{"alic_four_squares", "1 1 2", [][]byte{[]byte("6")}, false},
		{"alic_rotating_lattice", strings.Repeat("0 0 0 0 0 1 1 1 1 1 ", 5) + strings.Repeat("1 ", 50), [][]byte{[]byte("")}, true},
		{"alic_rotating_lattice", strings.Repeat("0 ", 100), [][]byte{[]byte("")}, false},
	} {
		tc := postgres.JudgeTestCase{ComparisonKind: tt.rule, ExpectedOutputs: tt.expected}
		matched, err := checker.compare(tc, []byte(tt.actual))
		if err != nil || matched != tt.matched {
			t.Fatalf("%s: got (%v, %v), want (%v, nil)", tt.rule, matched, err, tt.matched)
		}
	}
	if err := checker.close(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckerRejectsBrokenProtocol(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct{ path, kind string }{
		{"/checker", "unknown"},
		{"relative", "alic_iotest_v1"},
		{"/missing-checker", "alic_iotest_v1"},
	} {
		if _, err := startOutputChecker(ctx, tc.path, tc.kind); err == nil {
			t.Fatalf("checker setup accepted: %+v", tc)
		}
	}
	cause := errors.New("request stopped")
	cancelled, cancel := context.WithCancelCause(ctx)
	cancel(cause)
	if _, err := startOutputChecker(cancelled, "/missing", "alic_iotest_v1"); !errors.Is(err, cause) {
		t.Fatalf("start after cancellation: %v", err)
	}

	testCase := postgres.JudgeTestCase{ComparisonKind: "exact", ExpectedOutputs: [][]byte{[]byte("abc")}}
	for _, tc := range []struct{ name, shell, want string }{
		{"invalid reply", "printf x; cat >/dev/null", "invalid checker response"},
		{"end of stream", "dd bs=1 count=18 of=/dev/null 2>/dev/null", "read checker response"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "broken-checker")
			if err := os.WriteFile(path, []byte("#!/bin/sh\n"+tc.shell+"\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			checker, err := startOutputChecker(ctx, path, "alic_iotest_v1")
			if err != nil {
				t.Fatal(err)
			}
			defer checker.close()
			if _, err := checker.compare(postgres.JudgeTestCase{}, nil); err == nil {
				t.Fatal("checker accepted test without expected outputs")
			}
			if _, err := checker.compare(testCase, []byte("abc")); err == nil ||
				(!strings.Contains(err.Error(), tc.want) && !strings.Contains(err.Error(), "write checker request")) {
				t.Fatalf("broken checker response: %v", err)
			}
		})
	}
}
