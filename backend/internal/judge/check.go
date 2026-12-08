package judge

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/YourEternalSovereign/JudgeRigid/backend/internal/postgres"
)

const checkerIOTimeout = 5 * time.Second

var errCheckerTimeout = errors.New("checker I/O timed out")

type outputChecker struct {
	ctx    context.Context
	cancel context.CancelCauseFunc
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	writer *bufio.Writer
}

func startOutputChecker(ctx context.Context, checkerPath, checkerKind string) (*outputChecker, error) {
	return startCheckerCommand(ctx, checkerKind, checkerPath, "--stream")
}

func startCheckerCommand(ctx context.Context, checkerKind, path string, args ...string) (*outputChecker, error) {
	if checkerKind != "alic_iotest_v1" {
		return nil, fmt.Errorf("unsupported checker kind %q", checkerKind)
	}
	if !filepath.IsAbs(path) {
		return nil, errors.New("checker path must be absolute")
	}

	checkerCtx, cancel := context.WithCancelCause(ctx)
	cmd := exec.CommandContext(checkerCtx, path, args...)
	cmd.Env = []string{"LANG=C"}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		cancel(nil)
		return nil, fmt.Errorf("open checker stdin: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		cancel(nil)
		return nil, fmt.Errorf("open checker stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdout.Close()
		cancel(nil)
		if cause := context.Cause(ctx); cause != nil {
			return nil, cause
		}
		return nil, fmt.Errorf("start checker %s: %w", checkerKind, err)
	}
	return &outputChecker{
		ctx: checkerCtx, cancel: cancel, cmd: cmd,
		stdin: stdin, stdout: stdout, writer: bufio.NewWriter(stdin),
	}, nil
}

func (c *outputChecker) compare(testCase postgres.JudgeTestCase, actual []byte) (bool, error) {
	if len(testCase.ExpectedOutputs) == 0 {
		return false, errors.New("test case has no expected outputs")
	}
	timer := time.AfterFunc(checkerIOTimeout, func() { c.cancel(errCheckerTimeout) })
	defer timer.Stop()

	// Flush reports write failures from any of these buffered writes.
	c.writeBlock([]byte(testCase.ComparisonKind))
	c.writeSize(len(testCase.ExpectedOutputs))
	c.writeBlock(actual)
	for _, expected := range testCase.ExpectedOutputs {
		c.writeBlock(expected)
	}
	if err := c.writer.Flush(); err != nil {
		return false, c.operationError("write checker request", err)
	}

	var reply [1]byte
	if _, err := io.ReadFull(c.stdout, reply[:]); err != nil {
		return false, c.operationError("read checker response", err)
	}
	switch reply[0] {
	case '0':
		return true, nil
	case '1':
		return false, nil
	default:
		return false, fmt.Errorf("invalid checker response %q", reply[0])
	}
}

func (c *outputChecker) writeBlock(data []byte) {
	c.writeSize(len(data))
	_, _ = c.writer.Write(data)
}

func (c *outputChecker) writeSize(size int) {
	var header [32]byte
	line := strconv.AppendInt(header[:0], int64(size), 10)
	_, _ = c.writer.Write(append(line, '\n'))
}

func (c *outputChecker) close() error {
	defer c.cancel(nil)
	timer := time.AfterFunc(checkerIOTimeout, func() { c.cancel(errCheckerTimeout) })
	defer timer.Stop()

	inputErr := c.stdin.Close()
	waitErr := c.cmd.Wait()
	if err := errors.Join(inputErr, waitErr); err != nil {
		return c.operationError("close checker", err)
	}
	return context.Cause(c.ctx)
}

func (c *outputChecker) operationError(operation string, err error) error {
	if cause := context.Cause(c.ctx); cause != nil {
		return cause
	}
	return fmt.Errorf("%s: %w", operation, err)
}
