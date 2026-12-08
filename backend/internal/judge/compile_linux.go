package judge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/sandbox"
)

const maxCompiledSize = 16 << 20
const compileTimeout = 12 * time.Second

var errCompilation = errors.New("compilation failed")

func compileCPP23(ctx context.Context, executor executor, nsjailPath, profilePath, runRoot string, source []byte) ([]byte, error) {
	for _, path := range []string{nsjailPath, profilePath, runRoot} {
		if !filepath.IsAbs(path) {
			return nil, fmt.Errorf("compile path must be absolute: %q", path)
		}
	}
	if strings.Contains(runRoot, ":") {
		return nil, errors.New("run root must not contain a colon")
	}
	scratch, err := os.MkdirTemp(filepath.Dir(filepath.Clean(runRoot)), ".compile-")
	if err != nil {
		return nil, fmt.Errorf("create compile workspace: %w", err)
	}
	defer os.RemoveAll(scratch)

	jail := filepath.Join(scratch, "jail")
	work := filepath.Join(scratch, "work")
	input := filepath.Join(scratch, "main.cpp")
	for _, dir := range []string{work, jail + "/usr", jail + "/work", jail + "/tmp"} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return nil, fmt.Errorf("prepare compile mount: %w", err)
		}
	}
	for _, name := range []string{"lib", "lib64"} {
		if err := os.Symlink("usr/"+name, filepath.Join(jail, name)); err != nil {
			return nil, fmt.Errorf("prepare library path: %w", err)
		}
	}
	if err := os.WriteFile(filepath.Join(jail, "main.cpp"), nil, 0o600); err != nil {
		return nil, fmt.Errorf("prepare source mount: %w", err)
	}
	if err := os.WriteFile(input, source, 0o600); err != nil {
		return nil, fmt.Errorf("write source: %w", err)
	}

	timeoutCtx, stop := context.WithTimeout(ctx, compileTimeout)
	defer stop()
	compileCtx, cancel := context.WithCancelCause(timeoutCtx)
	defer cancel(nil)

	diagnostics := &limitedStream{
		budget: &outputBudget{remaining: 64 << 10, cancel: cancel},
	}
	cmd := exec.CommandContext(compileCtx, nsjailPath,
		"--config", profilePath,
		"--chroot", jail,
		"--bindmount_ro", "/usr:/usr",
		"--bindmount_ro", input+":/main.cpp",
		"--bindmount", work+":/work",
		"--mount", "none:/tmp:tmpfs:size=64M",
		"--", "/usr/bin/g++", "-std=c++23", "-O2", "-static", "/main.cpp", "-o", "/work/solution",
	)
	cmd.Env = []string{"LANG=C"}
	cmd.Stdout, cmd.Stderr = diagnostics, diagnostics
	_, runErr := executor.Execute(compileCtx, cmd, 512<<20, 32)
	log := diagnostics.buffer.Bytes()
	if runErr != nil {
		switch {
		case ctx.Err() != nil:
			return log, context.Cause(ctx)
		case errors.Is(runErr, context.DeadlineExceeded), errors.Is(runErr, ErrOutputLimit),
			errors.Is(runErr, sandbox.ErrProcessExit), errors.Is(runErr, sandbox.ErrMemoryLimit):
			return log, fmt.Errorf("%w: %v", errCompilation, runErr)
		default:
			return log, fmt.Errorf("run compiler in nsjail: %w", runErr)
		}
	}
	if err := publishCompiledSolution(work, runRoot); err != nil {
		return log, fmt.Errorf("publish compiled solution: %w", err)
	}
	return log, nil
}

func publishCompiledSolution(work, runRoot string) error {
	path := filepath.Join(work, "solution")
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > maxCompiledSize {
		return errors.New("expected a nonempty regular solution file of at most 16 MiB")
	}

	binary, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer binary.Close()

	staged, err := os.CreateTemp(runRoot, ".solution-")
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	defer staged.Close()

	size, err := io.Copy(staged, io.LimitReader(binary, maxCompiledSize+1))
	if err != nil {
		return err
	}
	if size == 0 || size > maxCompiledSize {
		return errors.New("invalid compiled solution size")
	}
	if err := staged.Chmod(0o700); err != nil {
		return err
	}
	if err := staged.Close(); err != nil {
		return err
	}
	return os.Link(staged.Name(), filepath.Join(runRoot, "solution"))

}
