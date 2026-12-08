// Package judge runs isolated test cases and captures their output.
// Even the dirty talk has a byte limit.
package judge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/sandbox"
)

var ErrOutputLimit = errors.New("test output limit exceeded")

type executor interface {
	Execute(context.Context, *exec.Cmd, int64, int) (int64, error)
}

type Runner struct {
	Executor       executor
	NsJailPath     string
	ProfilePath    string
	CheckerPath    string
	Workspace      string
	OnTestsStart   func(context.Context, int64) error
	IsolateChecker bool
}

type outputBudget struct {
	mu        sync.Mutex
	remaining int64
	cancel    context.CancelCauseFunc
}

type limitedStream struct {
	buffer bytes.Buffer
	budget *outputBudget
}

func (r Runner) runTest(ctx context.Context, rootDir string, task postgres.JudgeTask,
	testCase postgres.JudgeTestCase) ([]byte, postgres.TestResult, error) {
	result := postgres.TestResult{TestCaseID: testCase.ID}
	timeoutCtx, stopTimeout := context.WithTimeout(ctx, time.Duration(task.TimeLimitMS)*time.Millisecond)
	defer stopTimeout()
	runCtx, cancel := context.WithCancelCause(timeoutCtx)
	defer cancel(nil)

	budget := &outputBudget{remaining: task.OutputLimitBytes, cancel: cancel}
	stdout := &limitedStream{budget: budget}
	stderr := &limitedStream{budget: budget}
	cmd := exec.CommandContext(runCtx, r.NsJailPath, "-Mo", "--chroot", rootDir, "--cwd", "/",
		"--disable_proc", "--iface_no_lo", "--rlimit_core", "0", "--rlimit_nofile", "32", "--", "/solution")
	cmd.Env = []string{"LANG=C"}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(testCase.Input), stdout, stderr
	start := time.Now()
	peak, runErr := r.Executor.Execute(runCtx, cmd, task.MemoryLimitBytes, 32)
	result.DurationMS, result.PeakMemoryBytes = time.Since(start).Milliseconds(), peak
	switch {
	case ctx.Err() != nil:
		return nil, result, context.Cause(ctx)
	case runErr == nil:
		return stdout.buffer.Bytes(), result, nil
	case errors.Is(runErr, context.DeadlineExceeded):
		result.Verdict = "time_limit_exceeded"
	case errors.Is(runErr, ErrOutputLimit):
		result.Verdict = "output_limit_exceeded"
	case errors.Is(runErr, sandbox.ErrMemoryLimit):
		result.Verdict = "memory_limit_exceeded"
	case errors.Is(runErr, sandbox.ErrProcessExit):
		result.Verdict = "runtime_error"
	default:
		return nil, result, runErr
	}
	return nil, result, nil
}

func (stream *limitedStream) Write(data []byte) (int, error) {
	budget := stream.budget
	budget.mu.Lock()
	defer budget.mu.Unlock()

	if int64(len(data)) > budget.remaining {
		n, _ := stream.buffer.Write(data[:budget.remaining])
		budget.remaining = 0
		budget.cancel(ErrOutputLimit)
		return n, ErrOutputLimit
	}
	n, err := stream.buffer.Write(data)
	budget.remaining -= int64(n)
	return n, err
}

// AttemptBudget reserves each test's execution and checker time. It is an
// infrastructure timeout, independent of the advertised per-test limit.
func AttemptBudget(task postgres.JudgeTask) time.Duration {
	perTest := time.Duration(task.TimeLimitMS)*time.Millisecond + checkerIOTimeout + time.Second
	return compileTimeout + checkerIOTimeout + 3*time.Second + time.Duration(len(task.TestCases))*perTest
}

// Judge compiles once, runs the first five tests, then stops at the first failure.
func (r Runner) Judge(ctx context.Context, task postgres.JudgeTask, source []byte) (result postgres.AttemptResult, err error) {
	if task.SubmissionKind != "program" || len(task.TestCases) == 0 ||
		task.TimeLimitMS <= 0 || task.OutputLimitBytes <= 0 || task.MemoryLimitBytes <= 0 {
		return result, errors.New("invalid program task or limits")
	}
	jobDir, err := os.MkdirTemp(r.Workspace, "submission-")
	if err != nil {
		return result, fmt.Errorf("create submission workspace: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(jobDir)) }()
	runRoot := filepath.Join(jobDir, "run")
	if err := os.Mkdir(runRoot, 0o700); err != nil {
		return result, fmt.Errorf("create solution root: %w", err)
	}
	start := time.Now()
	diagnostics, err := compileCPP23(ctx, r.Executor, r.NsJailPath, r.ProfilePath, runRoot, source)
	result.CompileTimeMS = time.Since(start).Milliseconds()
	if errors.Is(err, errCompilation) {
		result.Verdict = "compile_error"
		result.CompileOutput = strings.ReplaceAll(strings.ToValidUTF8(string(diagnostics), "�"), "\x00", "")
		return result, nil
	}
	if err != nil {
		return result, err
	}

	if r.OnTestsStart != nil {
		if err := r.OnTestsStart(ctx, result.CompileTimeMS); err != nil {
			return result, fmt.Errorf("record test execution start: %w", err)
		}
	}

	checker, err := r.openChecker(ctx, jobDir, task.CheckerKind)
	if err != nil {
		return result, err
	}
	defer func() {
		if err != nil {
			checker.cancel(err)
		}
		if closeErr := checker.close(); closeErr != nil && !errors.Is(closeErr, err) {
			err = errors.Join(err, closeErr)
		}
	}()
	result.Verdict = "accepted"
	for index, testCase := range task.TestCases {
		output, test, err := r.runTest(ctx, runRoot, task, testCase)
		if err != nil {
			return result, fmt.Errorf("run test %d: %w", testCase.Position, err)
		}
		if test.Verdict == "" {
			ok, err := checker.compare(testCase, output)
			if err != nil {
				return result, fmt.Errorf("check test %d: %w", testCase.Position, err)
			}
			test.Verdict = "accepted"
			if !ok {
				test.Verdict = "wrong_answer"
			}
		}
		result.Tests = append(result.Tests, test)
		if result.Verdict == "accepted" && test.Verdict != "accepted" {
			result.Verdict = test.Verdict
		}
		if index+1 >= postgres.VisibleTestLimit && result.Verdict != "accepted" {
			break
		}
	}
	return result, nil
}
