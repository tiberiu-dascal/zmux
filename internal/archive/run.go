package archive

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

const killGrace = 2 * time.Second

// cappedBuffer keeps only the first n bytes written to it.
type cappedBuffer struct {
	buf bytes.Buffer
	n   int
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if room := c.n - c.buf.Len(); room > 0 {
		if len(p) > room {
			c.buf.Write(p[:room])
		} else {
			c.buf.Write(p)
		}
	}
	return len(p), nil
}

// maxLine bounds how much of one line a lineWriter keeps.
const maxLine = 8192

// lineWriter splits what is written to it into lines and passes each to fn
// without keeping any of the output. An overlong line is cut to maxLine bytes.
type lineWriter struct {
	fn  func(string)
	buf []byte
}

func (w *lineWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		i := bytes.IndexByte(p, '\n')
		if i < 0 {
			if room := maxLine - len(w.buf); room > 0 {
				w.buf = append(w.buf, p[:min(room, len(p))]...)
			}
			break
		}
		if room := maxLine - len(w.buf); room > 0 {
			w.buf = append(w.buf, p[:min(room, i)]...)
		}
		w.flush()
		p = p[i+1:]
	}
	return n, nil
}

// flush passes a pending partial line on, if there is one.
func (w *lineWriter) flush() {
	if len(w.buf) > 0 {
		w.fn(strings.TrimSuffix(string(w.buf), "\r"))
		w.buf = w.buf[:0]
	}
}

// newCmd builds a command in its own process group so that cancellation
// terminates the tool and everything it spawned.
func newCmd(ctx context.Context, dir, name string, args ...string) (*exec.Cmd, *cappedBuffer) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LC_ALL=C", "LANG=C")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		pgid := cmd.Process.Pid
		err := syscall.Kill(-pgid, syscall.SIGTERM)
		go killIfStillRunning(pgid, killGrace)
		return err
	}
	stderr := &cappedBuffer{n: 4096}
	cmd.Stderr = stderr
	return cmd, stderr
}

// killIfStillRunning sends SIGKILL to process group pgid if any member is
// still alive after grace. It stops as soon as the group is gone, so it does
// not signal a group id after its members have all exited.
func killIfStillRunning(pgid int, grace time.Duration) {
	deadline := time.Now().Add(grace)
	for time.Now().Before(deadline) {
		if err := syscall.Kill(-pgid, 0); err == syscall.ESRCH {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
}

// runGroup runs a tool to completion, optionally redirecting stdout.
func runGroup(ctx context.Context, dir string, stdout io.Writer, name string, args ...string) error {
	return runGroupIn(ctx, dir, "", stdout, name, args...)
}

// runGroupIn is runGroup with text fed to the tool's stdin. Without stdin the
// tool's stdin is closed, so it can never wait for input. When stdout is not
// redirected it is captured alongside stderr for error classification.
func runGroupIn(ctx context.Context, dir, stdin string, stdout io.Writer, name string, args ...string) error {
	return runTool(ctx, dir, stdin, stdout, nil, name, args...)
}

// runGroupLines is runGroupIn that also hands every line the tool writes, on
// stdout or stderr, to onLine (when not nil). The lines are still captured for
// error messages.
func runGroupLines(ctx context.Context, dir, stdin string, onLine func(string), name string, args ...string) error {
	return runTool(ctx, dir, stdin, nil, onLine, name, args...)
}

func runTool(ctx context.Context, dir, stdin string, stdout io.Writer, onLine func(string), name string, args ...string) error {
	cmd, stderr := newCmd(ctx, dir, name, args...)
	cmd.Stdout = stdout
	var out *cappedBuffer
	if stdout == nil {
		out = &cappedBuffer{n: 4096}
		cmd.Stdout = out
	}
	if onLine != nil {
		// Stdout and stderr are copied by separate goroutines.
		var mu sync.Mutex
		locked := func(l string) {
			mu.Lock()
			defer mu.Unlock()
			onLine(l)
		}
		so, se := &lineWriter{fn: locked}, &lineWriter{fn: locked}
		defer so.flush()
		defer se.flush()
		cmd.Stdout = io.MultiWriter(cmd.Stdout, so)
		cmd.Stderr = io.MultiWriter(cmd.Stderr, se)
	}
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		terr := toolError(name, err, stderr)
		if te, ok := terr.(*ToolError); ok && out != nil {
			te.Output = out.buf.String()
		}
		return terr
	}
	return nil
}

type ToolError struct {
	Tool   string
	Err    error
	Stderr string
	Output string // captured stdout, used only to recognise failures
}

func (e *ToolError) Error() string {
	if e.Stderr != "" {
		return e.Tool + ": " + e.Stderr
	}
	return e.Tool + ": " + e.Err.Error()
}

func toolError(name string, err error, stderr *cappedBuffer) error {
	msg := strings.TrimSpace(stderr.buf.String())
	if i := strings.IndexByte(msg, '\n'); i >= 0 && len(msg) > 300 {
		msg = msg[:i]
	}
	return &ToolError{Tool: name, Err: err, Stderr: msg}
}

func (e *ToolError) Unwrap() error { return e.Err }
