package proc

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const MaxOutput = 16 << 10

const TruncationMarker = "\n… output truncated"

type Command struct {
	Dir   string
	Env   []string
	Stdin []byte
	Limit int
	Path  string
	Args  []string
}

type Result struct {
	Output    []byte
	Truncated bool
	Err       error
	TimedOut  bool
}

// StartError reports a failure of the process itself, not a non-zero exit.
func (r Result) StartError() error {
	var exit *exec.ExitError
	if r.Err == nil || errors.As(r.Err, &exit) {
		return nil
	}
	return r.Err
}

func (r Result) Shown() string {
	s := Trim(r.Output)
	if r.Truncated && !strings.HasSuffix(s, TruncationMarker) {
		s += TruncationMarker
	}
	return s
}

func Run(ctx context.Context, c Command) Result {
	cmd := exec.CommandContext(ctx, c.Path, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = append(os.Environ(), c.Env...)
	if c.Stdin != nil {
		cmd.Stdin = bytes.NewReader(c.Stdin)
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	out := &cappedBuffer{limit: c.Limit}
	cmd.Stdout, cmd.Stderr = out, out
	err := cmd.Run()
	// ErrWaitDelay means the process succeeded but a child still holds its output.
	if errors.Is(err, exec.ErrWaitDelay) {
		err = nil
	}
	return Result{Output: out.buf.Bytes(), Truncated: out.truncated, Err: err, TimedOut: errors.Is(ctx.Err(), context.DeadlineExceeded)}
}

func Trim(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > MaxOutput {
		s = s[:MaxOutput] + TruncationMarker
	}
	return s
}

type cappedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	keep := min(c.limit-c.buf.Len(), len(p))
	c.buf.Write(p[:keep])
	if keep < len(p) {
		c.truncated = true
	}
	return len(p), nil
}
