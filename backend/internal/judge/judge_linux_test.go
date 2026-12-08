package judge

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/sandbox"
)

type executeFunc func(context.Context, *exec.Cmd, int64, int) (int64, error)

func (f executeFunc) Execute(ctx context.Context, cmd *exec.Cmd, mem int64, pids int) (int64, error) {
	return f(ctx, cmd, mem, pids)
}

func fakeCompile(cmd *exec.Cmd) (bool, error) {
	for _, arg := range cmd.Args {
		if work, ok := strings.CutSuffix(arg, ":/work"); ok {
			return true, os.WriteFile(filepath.Join(work, "solution"), []byte("test binary"), 0o600)
		}
	}
	return false, nil
}

func buildTestChecker(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "checker")
	cmd := exec.Command("c++", "-std=c++23", "../../checkers/alic_iotest_v1/main.cpp", "-o", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build checker: %v %s", err, out)
	}
	return path
}

func testTask() postgres.JudgeTask {
	return postgres.JudgeTask{
		SubmissionKind: "program", TimeLimitMS: 800, MemoryLimitBytes: 64 << 20, OutputLimitBytes: 1024,
		CheckerKind: "alic_iotest_v1", TestCases: []postgres.JudgeTestCase{
			{ID: 1, Position: 1, Input: []byte("abc"), ExpectedOutputs: [][]byte{[]byte("abc")}, ComparisonKind: "exact"},
			{ID: 2, Position: 2, Input: []byte("abc"), ExpectedOutputs: [][]byte{[]byte("abc")}, ComparisonKind: "exact"},
		},
	}
}

func TestJudgeVerdictsAndWorkspace(t *testing.T) {
	checker := buildTestChecker(t)
	infrastructure := errors.New("infrastructure")
	for _, tc := range []struct {
		verdict    string
		compileErr error
		testErr    error
		output     string
		wantTests  int
	}{
		{"accepted", nil, nil, "abc", 2},
		{"wrong_answer", nil, nil, "mismatch", 2},
		{"compile_error", sandbox.ErrProcessExit, nil, "", 0},
		{"compile_error", context.DeadlineExceeded, nil, "", 0},
		{"runtime_error", nil, sandbox.ErrProcessExit, "", 2},
		{"memory_limit_exceeded", nil, sandbox.ErrMemoryLimit, "", 2},
		{"time_limit_exceeded", nil, context.DeadlineExceeded, "", 2},
		{"output_limit_exceeded", nil, nil, strings.Repeat("a", 1025), 2},
		{"", infrastructure, nil, "", 0},
		{"", nil, infrastructure, "", 0},
	} {
		t.Run(tc.verdict, func(t *testing.T) {
			r := Runner{NsJailPath: "/nsjail", CheckerPath: checker, ProfilePath: "/profile.cfg", Workspace: t.TempDir()}
			r.Executor = executeFunc(func(ctx context.Context, cmd *exec.Cmd, memory int64, pids int) (int64, error) {
				if compiled, err := fakeCompile(cmd); err != nil || compiled {
					if memory != 512<<20 || pids != 32 {
						t.Fatalf("compiler limits: %d %d", memory, pids)
					}
					return 0, errors.Join(err, tc.compileErr)
				}
				if memory != 64<<20 || pids != 32 {
					t.Fatalf("solution limits: %d %d", memory, pids)
				}
				if input, err := io.ReadAll(cmd.Stdin); err != nil || string(input) != "abc" {
					t.Fatalf("stdin: %q %v", input, err)
				}
				_, err := io.WriteString(cmd.Stdout, tc.output)
				return 32, errors.Join(tc.testErr, err)
			})
			result, err := r.Judge(t.Context(), testTask(), []byte("int main(){}"))
			if tc.verdict == "" {
				if !errors.Is(err, infrastructure) {
					t.Fatalf("infrastructure error: %v", err)
				}
			} else if err != nil || result.Verdict != tc.verdict || len(result.Tests) != tc.wantTests {
				t.Fatalf("judge: %+v %v", result, err)
			}
			if dirs, err := os.ReadDir(r.Workspace); err != nil || len(dirs) != 0 {
				t.Fatalf("workspace not empty: %v %v", dirs, err)
			}
		})
	}
}

func TestJudgeRunsTheFirstFiveBeforeStopping(t *testing.T) {
	checker := buildTestChecker(t)
	for _, tc := range []struct{ failAt, executed int }{{2, 5}, {5, 5}, {7, 7}, {0, 8}} {
		task := testTask()
		base := task.TestCases[0]
		task.TestCases = nil
		for i := 1; i <= 8; i++ {
			item := base
			item.ID, item.Position = int64(i), int32(i)
			if i == tc.failAt {
				item.ExpectedOutputs = [][]byte{[]byte("wrong")}
			}
			task.TestCases = append(task.TestCases, item)
		}
		r := Runner{NsJailPath: "/nsjail", CheckerPath: checker, ProfilePath: "/profile.cfg", Workspace: t.TempDir()}
		r.Executor = executeFunc(func(_ context.Context, cmd *exec.Cmd, _ int64, _ int) (int64, error) {
			if compiled, err := fakeCompile(cmd); err != nil || compiled {
				return 0, err
			}
			_, err := io.WriteString(cmd.Stdout, "abc")
			return 0, err
		})
		result, err := r.Judge(t.Context(), task, []byte("int main(){}"))
		want := "accepted"
		if tc.failAt != 0 {
			want = "wrong_answer"
		}
		if err != nil || len(result.Tests) != tc.executed || result.Verdict != want {
			t.Fatalf("failure at %d: %+v %v", tc.failAt, result, err)
		}
	}
}

func TestJudgeRejectsInvalidSetup(t *testing.T) {
	r := Runner{NsJailPath: "/nsjail", ProfilePath: "/profile", Workspace: t.TempDir(), CheckerPath: "/missing-checker"}
	r.Executor = executeFunc(func(_ context.Context, cmd *exec.Cmd, _ int64, _ int) (int64, error) {
		_, err := fakeCompile(cmd)
		return 0, err
	})
	if _, err := r.Judge(t.Context(), postgres.JudgeTask{}, nil); err == nil {
		t.Fatal("invalid task did not fail")
	}
	if _, err := r.Judge(t.Context(), testTask(), nil); err == nil {
		t.Fatal("missing checker did not fail")
	}
	r.Workspace = filepath.Join(r.Workspace, "absent")
	if _, err := r.Judge(t.Context(), testTask(), nil); err == nil {
		t.Fatal("missing workspace did not fail")
	}
}

func TestCompiledBinaryValidation(t *testing.T) {
	work, run := t.TempDir(), t.TempDir()
	path := filepath.Join(work, "solution")
	if err := publishCompiledSolution(work, run); err == nil {
		t.Fatal("missing compiler output accepted")
	}
	if err := os.Symlink("/etc/passwd", path); err != nil {
		t.Fatal(err)
	}
	if err := publishCompiledSolution(work, run); err == nil {
		t.Fatal("compiler symlink accepted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := publishCompiledSolution(work, run); err == nil {
		t.Fatal("empty compiler output accepted")
	}
	if err := os.WriteFile(path, []byte("compiled"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := publishCompiledSolution(work, filepath.Join(run, "missing")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("publish to a missing workspace: %v", err)
	}
	if _, err := compileCPP23(t.Context(), nil, "relative", "/profile", run, nil); err == nil {
		t.Fatal("relative command accepted")
	}
	if _, err := compileCPP23(t.Context(), nil, "/nsjail", "/profile", run+":", nil); err == nil {
		t.Fatal("ambiguous bind mount path accepted")
	}
}

func TestRealNsJailVerdicts(t *testing.T) {
	cgroup := os.Getenv("JUDGE_TEST_CGROUP_ROOT")
	path := os.Getenv("JUDGE_TEST_NSJAIL")
	if cgroup == "" || path == "" {
		t.Skip("JUDGE_TEST_CGROUP_ROOT and JUDGE_TEST_NSJAIL are required for real NsJail tests")
	}
	sandbox, err := sandbox.Open(cgroup)
	if err != nil {
		t.Fatal(err)
	}
	profile, err := filepath.Abs("../sandbox/profiles/cpp_compile.cfg")
	if err != nil {
		t.Fatal(err)
	}
	runner := Runner{Executor: sandbox, NsJailPath: path, ProfilePath: profile,
		CheckerPath: buildTestChecker(t), Workspace: t.TempDir()}
	for _, tc := range []struct{ verdict, source string }{
		{"accepted", "#include <cstdio>\nint main(){ std::printf(\"abc\"); }"},
		{"compile_error", "this C++ is invalid"},
		{"runtime_error", "int main(){ return 7; }"},
		{"time_limit_exceeded", "int main(){ for (;;) asm volatile(\"\"); }"},
		{"output_limit_exceeded", "#include <cstdio>\nint main(){ for (;;) std::puts(\"output\"); }"},
		{"memory_limit_exceeded", "#include <cstdlib>\nint main(){ auto* p=(volatile char*)std::malloc(128*1024*1024); for(int i=0;i<128*1024*1024;i+=4096) p[i]=1; }"},
	} {
		t.Run(tc.verdict, func(t *testing.T) {
			task := testTask()
			task.TestCases = task.TestCases[:1]
			result, err := runner.Judge(t.Context(), task, []byte(tc.source))
			if err != nil || result.Verdict != tc.verdict {
				t.Fatalf("expected %s, got %+v %v", tc.verdict, result, err)
			}
		})
	}
}

func TestCompileErrorsNeverPublishPartialSolutions(t *testing.T) {
	runRoot := filepath.Join(t.TempDir(), "run")
	if err := os.Mkdir(runRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	noOutput := executeFunc(func(context.Context, *exec.Cmd, int64, int) (int64, error) { return 0, nil })
	if _, err := compileCPP23(t.Context(), noOutput, "/nsjail", "/profile", runRoot, nil); err == nil ||
		!strings.Contains(err.Error(), "publish compiled solution") {
		t.Fatalf("missing output: %v", err)
	}
	if _, err := compileCPP23(t.Context(), noOutput, "/nsjail", "/profile", filepath.Join(runRoot, "missing", "subdir"), nil); err == nil {
		t.Fatal("missing workspace accepted")
	}
	cancelCtx, cancel := context.WithCancel(t.Context())
	cancel()
	failed := executeFunc(func(ctx context.Context, _ *exec.Cmd, _ int64, _ int) (int64, error) { return 0, ctx.Err() })
	if _, err := compileCPP23(cancelCtx, failed, "/nsjail", "/profile", runRoot, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled compilation: %v", err)
	}
	work := t.TempDir()
	if err := os.WriteFile(filepath.Join(work, "solution"), []byte("binary"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := publishCompiledSolution(work, filepath.Join(runRoot, "missing")); err == nil {
		t.Fatal("published into nonexistent workspace")
	}
}
