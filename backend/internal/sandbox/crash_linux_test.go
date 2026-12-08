package sandbox

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const crashProbeReady = "judgerigid-crash-probe-ready"

func TestRealNsJailSurvivesSupervisorSIGKILL(t *testing.T) {
	root, nsjail := os.Getenv("JUDGE_TEST_CGROUP_ROOT"), os.Getenv("JUDGE_TEST_NSJAIL")
	if root == "" || nsjail == "" {
		t.Skip("requires a dedicated Linux cgroup and NsJail")
	}
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := Open(root); err != nil {
			t.Error(err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	jobRoot := t.TempDir()
	probe := filepath.Join(jobRoot, "probe")
	if err := copyExecutable(self, probe); err != nil {
		t.Fatal(err)
	}
	supervisor := exec.CommandContext(ctx, self, "-test.run=^TestCrashProbeSupervisor$")
	supervisor.Env = append(os.Environ(), "JUDGE_CRASH_PROBE_ROOT="+jobRoot)
	stdout, err := supervisor.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	supervisor.Stderr = os.Stderr
	if err := supervisor.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if supervisor.ProcessState == nil {
			_ = supervisor.Process.Kill()
			_ = supervisor.Wait()
		}
	}()
	scanner := bufio.NewScanner(stdout)
	var output []string
	for scanner.Scan() {
		output = append(output, scanner.Text())
		if scanner.Text() == crashProbeReady {
			break
		}
	}
	if scanner.Text() != crashProbeReady {
		t.Fatalf("sandbox did not start before probe: %v: %s", scanner.Err(), strings.Join(output, "\n"))
	}
	scopes, err := filepath.Glob(filepath.Join(root, "judgerigid-*"))
	if err != nil || len(scopes) != 1 {
		t.Fatalf("expected one active sandbox, got %v, %v", scopes, err)
	}
	if err := supervisor.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	var exit *exec.ExitError
	if err := supervisor.Wait(); !errors.As(err, &exit) || !strings.Contains(err.Error(), "killed") {
		t.Fatalf("expected SIGKILL, got %v", err)
	}

	deadline := time.Now().Add(time.Second)
	for {
		n, err := readCounter(scopes[0], "cgroup.events", "populated")
		if errors.Is(err, os.ErrNotExist) || (err == nil && n == 0) {
			break
		}
		if err != nil || time.Now().After(deadline) {
			t.Fatalf("sandbox still populated after supervisor SIGKILL: %d, %v", n, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
	if _, err := Open(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(scopes[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stale cgroup still exists after restart: %v", err)
	}
}

func TestCrashProbeSupervisor(t *testing.T) {
	jobRoot := os.Getenv("JUDGE_CRASH_PROBE_ROOT")
	if jobRoot == "" {
		t.Skip("executed by the SIGKILL test")
	}
	runner, err := Open(os.Getenv("JUDGE_TEST_CGROUP_ROOT"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), os.Getenv("JUDGE_TEST_NSJAIL"),
		"-Mo", "--chroot", jobRoot, "--disable_proc", "--iface_no_lo",
		"--env", "JUDGE_CRASH_PROBE_CHILD=1", "--", "/probe", "-test.run=^TestCrashProbeChild$")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if _, err := runner.Execute(t.Context(), cmd, 64<<20, 32); err != nil {
		t.Fatal(err)
	}
}

func TestCrashProbeChild(t *testing.T) {
	if os.Getenv("JUDGE_CRASH_PROBE_CHILD") != "1" {
		t.Skip("executed in a disposable NsJail")
	}
	if os.Getenv("JUDGE_CRASH_PROBE_GRANDCHILD") == "1" {
		time.Sleep(10 * time.Second)
		return
	}
	child := exec.Command("/probe", "-test.run=^TestCrashProbeChild$")
	child.Env = append(os.Environ(), "JUDGE_CRASH_PROBE_GRANDCHILD=1")
	child.Stdin, child.Stdout, child.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = child.Process.Kill()
		_ = child.Wait()
	}()
	fmt.Println(crashProbeReady)
	time.Sleep(10 * time.Second)
}

func copyExecutable(from, to string) error {
	input, err := os.Open(from)
	if err != nil {
		return err
	}
	defer input.Close()
	output, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o700)
	if err != nil {
		return err
	}
	_, err = io.Copy(output, input)
	return errors.Join(err, output.Close())
}
