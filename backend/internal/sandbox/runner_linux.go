// Package sandbox runs untrusted programs under NsJail.
// Even the safe word goes through stdin.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

var (
	ErrMemoryLimit = errors.New("sandbox memory limit exceeded")
	ErrProcessExit = errors.New("jailed program exited unsuccessfully")
)

type Runner struct {
	root string
}

// Open checks the dedicated, delegated cgroup root before accepting submissions.
func Open(root string) (*Runner, error) {
	if !filepath.IsAbs(root) {
		return nil, errors.New("cgroup root must be absolute")
	}
	var filesystem unix.Statfs_t
	if err := unix.Statfs(root, &filesystem); err != nil {
		return nil, err
	}
	if filesystem.Type != unix.CGROUP2_SUPER_MAGIC {
		return nil, errors.New("worker requires a cgroup v2 subtree")
	}
	if err := writeControl(root, "cgroup.subtree_control", "+cpu +memory +pids"); err != nil {
		return nil, fmt.Errorf("enable delegated cgroup controllers: %w", err)
	}
	dirs, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		if dir.IsDir() && strings.HasPrefix(dir.Name(), "judgerigid-") {
			if err := closeScope(filepath.Join(root, dir.Name())); err != nil {
				return nil, fmt.Errorf("remove orphan sandbox: %w", err)
			}
		}
	}
	probe, err := makeScope(root, 32<<20, 8)
	if err != nil {
		return nil, err
	}
	if err := closeScope(probe); err != nil {
		return nil, err
	}
	return &Runner{root: root}, nil
}

func makeScope(root string, memoryBytes int64, pids int) (string, error) {
	dir, err := os.MkdirTemp(root, "judgerigid-")
	if err != nil {
		return "", err
	}
	limits := []struct{ file, value string }{
		{"memory.max", strconv.FormatInt(memoryBytes, 10)},
		{"memory.swap.max", "0"},
		{"memory.oom.group", "1"},
		{"pids.max", strconv.Itoa(pids)},
		{"cpu.max", "100000 100000"},
	}
	for _, limit := range limits {
		if err := writeControl(dir, limit.file, limit.value); err != nil {
			return "", errors.Join(err, os.Remove(dir))
		}
	}
	return dir, nil
}

func writeControl(dir, file, value string) error {
	control, err := os.OpenFile(filepath.Join(dir, file), os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = control.WriteString(value)
	return errors.Join(err, control.Close())
}

func closeScope(dir string) error {
	if err := writeControl(dir, "cgroup.kill", "1"); err != nil {
		return err
	}
	deadline := time.Now().Add(time.Second)
	for {
		err := os.Remove(dir)
		if err == nil || !errors.Is(err, syscall.EBUSY) || time.Now().After(deadline) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func readCounter(dir, file, key string) (int64, error) {
	value, err := os.ReadFile(filepath.Join(dir, file))
	if err != nil {
		return 0, err
	}
	if key == "" {
		return strconv.ParseInt(strings.TrimSpace(string(value)), 10, 64)
	}
	for line := range strings.Lines(string(value)) {
		name, count, _ := strings.Cut(strings.TrimSpace(line), " ")
		if name == key {
			return strconv.ParseInt(count, 10, 64)
		}
	}
	return 0, fmt.Errorf("%s has no %s counter", file, key)
}

// Execute puts NsJail and its descendants in a fresh cgroup before the command starts.
func (r *Runner) Execute(ctx context.Context, cmd *exec.Cmd, memoryBytes int64, pids int) (peak int64, err error) {
	dir, err := makeScope(r.root, memoryBytes, pids)
	if err != nil {
		return 0, fmt.Errorf("create sandbox cgroup: %w", err)
	}
	defer func() {
		if cleanupErr := closeScope(dir); cleanupErr != nil {
			err = fmt.Errorf("clean sandbox cgroup: %w", cleanupErr)
		}
	}()
	fd, err := os.Open(dir)
	if err != nil {
		return 0, err
	}
	defer fd.Close()

	// NsJail's own diagnostics go to a separate file descriptor. The solution
	// receives only its standard streams, so it cannot forge a jail setup error.
	logFD, err := unix.MemfdCreate("judgerigid-nsjail-log", unix.MFD_CLOEXEC)
	if err != nil {
		return 0, err
	}
	log := os.NewFile(uintptr(logFD), "nsjail log")
	defer log.Close()
	cmd.Args = append([]string{cmd.Args[0], "--log_fd", "3", "--quiet", "--time_limit", "0"}, cmd.Args[1:]...)
	cmd.ExtraFiles = []*os.File{log}
	cmd.SysProcAttr = &syscall.SysProcAttr{UseCgroupFD: true, CgroupFD: int(fd.Fd()), Pdeathsig: syscall.SIGKILL}
	cmd.Cancel = func() error { return writeControl(dir, "cgroup.kill", "1") }
	cmd.WaitDelay = time.Second
	runErr := cmd.Run()

	peak, peakErr := readCounter(dir, "memory.peak", "")
	oom, oomErr := readCounter(dir, "memory.events", "oom_kill")
	if err := errors.Join(peakErr, oomErr); err != nil {
		return 0, fmt.Errorf("read sandbox memory counters: %w", err)
	}
	if cause := context.Cause(ctx); cause != nil {
		return peak, cause
	}
	if oom > 0 {
		return peak, ErrMemoryLimit
	}
	diagnostics := make([]byte, 4096)
	n, _ := log.ReadAt(diagnostics, 0)
	if runErr != nil {
		for line := range strings.Lines(string(diagnostics[:n])) {
			if strings.HasPrefix(line, "[E]") || strings.HasPrefix(line, "[F]") {
				return peak, fmt.Errorf("nsjail: %s", strings.TrimSpace(line))
			}
		}
	}
	if runErr == nil {
		return peak, nil
	}
	var exitErr *exec.ExitError
	if errors.As(runErr, &exitErr) {
		return peak, fmt.Errorf("%w: %s", ErrProcessExit, exitErr)
	}
	return peak, fmt.Errorf("start nsjail: %w", runErr)
}
