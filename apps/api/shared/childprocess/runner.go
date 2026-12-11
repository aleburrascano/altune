package childprocess

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

const MaxCaptureBytes = 8 << 20

var ErrOutputTruncated = errors.New("execcmd: captured output exceeded the cap")

const orphanWaitDelay = 2 * time.Second

const DefaultTimeout = 15 * time.Minute

func WithDefaultTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	if _, bounded := ctx.Deadline(); bounded {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, DefaultTimeout)
}

func Run(ctx context.Context, name string, args ...string) (stdout, stderr string, err error) {
	stdout, stderr, _, err = RunCapture(ctx, name, args...)
	return stdout, stderr, err
}

func RunCapture(ctx context.Context, name string, args ...string) (stdout, stderr string, stdoutTruncated bool, err error) {
	return runCapture(ctx, nil, name, args...)
}

func RunWithEnv(ctx context.Context, env []string, name string, args ...string) (stdout, stderr string, err error) {
	stdout, stderr, _, err = runCapture(ctx, env, name, args...)
	return stdout, stderr, err
}

func runCapture(ctx context.Context, env []string, name string, args ...string) (stdout, stderr string, stdoutTruncated bool, err error) {
	boundedCtx, cancel := WithDefaultTimeout(ctx)
	defer cancel()
	cmd := exec.CommandContext(boundedCtx, name, args...)
	cmd.Env = env
	setProcessGroup(cmd)
	cmd.WaitDelay = orphanWaitDelay
	stdoutBuf := &capWriter{limit: MaxCaptureBytes}
	stderrBuf := &capWriter{limit: MaxCaptureBytes}
	cmd.Stdout = stdoutBuf
	cmd.Stderr = stderrBuf

	err = cmd.Run()
	killProcessGroup(cmd)
	return stdoutBuf.String(), stderrBuf.String(), stdoutBuf.dropped, err
}

func RunWithTimeout(ctx context.Context, timeout time.Duration, name string, args ...string) (stdout, stderr string, err error) {
	cmdCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	return Run(cmdCtx, name, args...)
}

type capWriter struct {
	buf     bytes.Buffer
	limit   int
	dropped bool
}

func (w *capWriter) Write(p []byte) (int, error) {
	room := w.limit - w.buf.Len()
	switch {
	case room > 0 && len(p) <= room:
		w.buf.Write(p)
	case room > 0:
		w.buf.Write(p[:room])
		w.dropped = true
	case len(p) > 0:
		w.dropped = true
	}
	return len(p), nil
}

func (w *capWriter) String() string { return w.buf.String() }
