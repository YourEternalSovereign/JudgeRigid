package sandbox

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestCgroupCountersAndRootValidation(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{"memory.peak": "123456\n", "memory.events": "low 0\noom 2\noom_kill 1\n"}
	for file, content := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if peak, err := readCounter(dir, "memory.peak", ""); err != nil || peak != 123456 {
		t.Fatalf("peak: %d %v", peak, err)
	}
	if oom, err := readCounter(dir, "memory.events", "oom_kill"); err != nil || oom != 1 {
		t.Fatalf("oom: %d %v", oom, err)
	}
	if _, err := readCounter(dir, "memory.events", "missing"); err == nil {
		t.Fatal("accepted absent memory counter")
	}
	if _, err := readCounter(dir, "absent", ""); err == nil {
		t.Fatal("accepted absent memory file")
	}
	for _, root := range []string{"relative", filepath.Join(dir, "missing"), dir} {
		if _, err := Open(root); err == nil {
			t.Fatalf("accepted invalid cgroup root %q", root)
		}
	}
	if _, err := makeScope(dir, 1, 1); err == nil {
		t.Fatal("created sandbox in non-cgroup directory")
	}
}

func TestKillsOrphanScopeOnRestart(t *testing.T) {
	root := os.Getenv("JUDGE_TEST_CGROUP_ROOT")
	if root == "" {
		t.Skip("JUDGE_TEST_CGROUP_ROOT is required to test cgroup cleanup")
	}
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	scope, err := makeScope(root, 32<<20, 8)
	if err != nil {
		t.Fatal(err)
	}
	fd, err := os.Open(scope)
	if err != nil {
		t.Fatal(err)
	}
	defer fd.Close()
	cmd := exec.Command("sleep", "60")
	cmd.SysProcAttr = &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: int(fd.Fd())}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = cmd.Process.Kill()
		if cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
	}()
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatal("orphan was not killed by worker restart")
	}
	if _, err := os.Stat(scope); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("orphan cgroup not removed: %v", err)
	}
}

func TestNsJailSetupFailuresAreInfrastructureErrors(t *testing.T) {
	root, binary := os.Getenv("JUDGE_TEST_CGROUP_ROOT"), os.Getenv("JUDGE_TEST_NSJAIL")
	if root == "" || binary == "" {
		t.Skip("requires the real Linux sandbox")
	}
	runner, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path    string
		args    []string
		message string
	}{
		{"/missing-nsjail", nil, "start nsjail"},
		{binary, []string{"-Mo", "--chroot", "/missing-jail-root", "--", "/solution"}, "nsjail:"},
	} {
		_, err := runner.Execute(t.Context(), exec.CommandContext(t.Context(), tc.path, tc.args...), 32<<20, 8)
		if err == nil || errors.Is(err, ErrProcessExit) || !strings.Contains(err.Error(), tc.message) {
			t.Fatalf("setup result: %v", err)
		}
	}
	if _, err := (&Runner{root: filepath.Join(t.TempDir(), "missing")}).Execute(t.Context(), nil, 1, 1); err == nil {
		t.Fatal("launched without a cgroup")
	}
}
