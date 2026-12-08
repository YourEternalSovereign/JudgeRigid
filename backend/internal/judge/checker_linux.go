package judge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

func (r Runner) openChecker(ctx context.Context, jobDir, kind string) (*outputChecker, error) {
	if !r.IsolateChecker {
		return startOutputChecker(ctx, r.CheckerPath, kind)
	}

	root := filepath.Join(jobDir, "checker")
	if err := os.Mkdir(root, 0o700); err != nil {
		return nil, fmt.Errorf("create checker root: %w", err)
	}
	if err := os.WriteFile(filepath.Join(root, "checker"), nil, 0o600); err != nil {
		return nil, fmt.Errorf("prepare checker mount: %w", err)
	}
	// The checker is static and has only its executable and the protocol streams.
	return startCheckerCommand(ctx, kind, r.NsJailPath,
		"-Mo", "--quiet", "--chroot", root, "--cwd", "/",
		"--disable_proc", "--iface_no_lo", "--time_limit", "0",
		"--rlimit_as", "128", "--rlimit_nofile", "16", "--rlimit_core", "0",
		"--bindmount_ro", r.CheckerPath+":/checker", "--", "/checker", "--stream")
}
