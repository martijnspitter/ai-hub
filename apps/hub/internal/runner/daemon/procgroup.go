package daemon

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"runtime/debug"
	"sync"
	"syscall"
	"time"
)

// stopGroupGrace is how long a stopped harness's process group has to exit after SIGTERM before it gets SIGKILL.
const stopGroupGrace = 10 * time.Second

// runInOwnGroup makes cmd the leader of a new process group and, when its context ends (the owner stopped the turn,
// the daemon is exiting), signals the whole group: SIGTERM, then SIGKILL after stopGroupGrace. The harness's own
// children (a make check, a dev server, a sleep) and an isolation wrapper's children share the group, so they stop
// with it and don't outlive the turn holding its session token in their environment. The returned func, to run once
// cmd.Run has returned, ends whatever of the group is left after the harness itself exited.
func runInOwnGroup(ctx context.Context, cmd *exec.Cmd) (done func()) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var (
		mu    sync.Mutex
		timer *time.Timer
		over  bool
	)
	cmd.Cancel = func() error {
		mu.Lock()
		defer mu.Unlock()
		if over || cmd.Process == nil {
			return nil
		}
		pid := cmd.Process.Pid
		timer = time.AfterFunc(stopGroupGrace, func() { _ = syscall.Kill(-pid, syscall.SIGKILL) })
		return syscall.Kill(-pid, syscall.SIGTERM)
	}
	// The harness may exit on SIGTERM while a child keeps the output pipes open: Wait gives up on them shortly after
	// the kill.
	cmd.WaitDelay = stopGroupGrace + 2*time.Second
	return func() {
		mu.Lock()
		defer mu.Unlock()
		over = true
		if cmd.Process != nil && ctx.Err() != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // a stopped turn leaves nothing behind
		}
		if timer != nil {
			timer.Stop()
		}
	}
}

// guard runs fn, the body of a daemon goroutine, and turns a panic in it into a log line with the stack (never the
// environment or a token), so one failing turn or loop doesn't take the whole daemon, and the harnesses it runs, down.
func (d *Daemon) guard(name string, fn func()) {
	defer func() {
		if p := recover(); p != nil {
			d.logPanic(context.Background(), name, p)
		}
	}()
	fn()
}

func (d *Daemon) logPanic(ctx context.Context, name string, p any) {
	d.log.ErrorContext(ctx, "a daemon goroutine panicked; the daemon keeps running", slog.String("goroutine", name),
		slog.String("panic", fmt.Sprint(p)), slog.String("stack", string(debug.Stack())))
}
