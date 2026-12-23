package env

// Commands run by a pi-env daemon (exec): daemonCommands, which
// RemoteExecutionEnv and DaemonCommandsExecutionEnv share, and
// DaemonCommandsExecutionEnv, this machine's files on the local environment
// with its commands in the daemon. The daemon starts each command in a
// process group (Unix) or a job object (Windows) of its own, so a timeout, an
// abort, Cleanup or a lost connection ends everything the command started.

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sky-valley/pi/coding"
	"github.com/sky-valley/pi/internal/jstext"
)

// DaemonCommandsExecutionEnvOptions configure a DaemonCommandsExecutionEnv:
// LocalExecutionEnv's options and how the daemon runs the commands.
type DaemonCommandsExecutionEnvOptions struct {
	LocalExecutionEnvOptions
	// ShellPath is the shell string commands run with; empty is the daemon's
	// default.
	ShellPath string
	// ShellEnv is added to the environment of every command that inherits
	// it, like NodeExecutionEnv's shellEnv.
	ShellEnv map[string]string
}

// DaemonCommandsExecutionEnv is LocalExecutionEnv with its commands in the
// daemon too: files stay the local environment's, Exec, RunShell,
// RunProgram and Cleanup are the daemon's, which ends everything a command
// started on a timeout, an abort or Cleanup, also on Windows (a job object
// per command). The connection belongs to the caller, as for
// LocalExecutionEnv.
type DaemonCommandsExecutionEnv struct {
	*LocalExecutionEnv
	commands *daemonCommands
}

var _ coding.ExecutionEnv = (*DaemonCommandsExecutionEnv)(nil)

// NewDaemonCommandsExecutionEnv returns a local environment running its
// commands through options.Connection.
func NewDaemonCommandsExecutionEnv(options DaemonCommandsExecutionEnvOptions) *DaemonCommandsExecutionEnv {
	e := &DaemonCommandsExecutionEnv{LocalExecutionEnv: NewLocalExecutionEnv(options.LocalExecutionEnvOptions)}
	// The local path rules: the daemon runs on this machine.
	e.commands = newDaemonCommands(options.Connection, options.ShellPath, options.ShellEnv, func(ctx context.Context, cwd string) (string, error) {
		if cwd == "" {
			cwd = e.Cwd()
		}
		return e.AbsolutePath(ctx, cwd)
	})
	return e
}

// RunShell runs command through the daemon's shell (Durable's exec of a
// string). Ending ctx or the timeout kills everything the command started.
func (e *DaemonCommandsExecutionEnv) RunShell(ctx context.Context, command string, options *RunOptions) (RunResult, error) {
	return e.commands.runShell(ctx, command, options)
}

// RunProgram runs argv[0] with the rest as its arguments, without a shell
// (Durable's exec of an array).
func (e *DaemonCommandsExecutionEnv) RunProgram(ctx context.Context, argv []string, options *RunOptions) (RunResult, error) {
	return e.commands.runProgram(ctx, argv, options)
}

// Exec implements coding.Shell through the daemon, as
// RemoteExecutionEnv.Exec does.
func (e *DaemonCommandsExecutionEnv) Exec(ctx context.Context, command string, options *coding.ShellExecOptions) (coding.ShellResult, error) {
	return e.commands.exec(ctx, command, options)
}

// Cleanup implements coding.Shell: it kills every command this environment
// still runs in the daemon, without aborting them, then cleans up the local
// environment.
func (e *DaemonCommandsExecutionEnv) Cleanup() error {
	e.commands.cleanup()
	return e.LocalExecutionEnv.Cleanup()
}

// commandCwd resolves a command's working directory, the requested one or
// "" for the environment's, by the environment's own path rules. ctx ends
// with the command's abort or timeout.
type commandCwd func(ctx context.Context, cwd string) (string, error)

// daemonCommands are the commands one environment runs through a daemon,
// with ExecutionEnv's exec and cleanup rules.
type daemonCommands struct {
	connection *Connection
	shellPath  string
	shellEnv   map[string]string
	cwd        commandCwd

	mu sync.Mutex
	// running are the started commands by request id, with their session,
	// for cleanup.
	running map[uint32]int
}

func newDaemonCommands(connection *Connection, shellPath string, shellEnv map[string]string, cwd commandCwd) *daemonCommands {
	return &daemonCommands{connection: connection, shellPath: shellPath, shellEnv: shellEnv, cwd: cwd, running: map[uint32]int{}}
}

func (d *daemonCommands) runShell(ctx context.Context, command string, options *RunOptions) (RunResult, error) {
	return d.run(ctx, object{}.with("command", command), options)
}

func (d *daemonCommands) runProgram(ctx context.Context, argv []string, options *RunOptions) (RunResult, error) {
	if argv == nil {
		argv = []string{}
	}
	return d.run(ctx, object{}.with("argv", argv), options)
}

// run is ExecutionEnv.exec in the daemon, in the folder d.cwd resolves
// (within the timeout).
func (d *daemonCommands) run(ctx context.Context, command object, options *RunOptions) (RunResult, error) {
	if options == nil {
		options = &RunOptions{}
	}
	if ctx.Err() != nil {
		return RunResult{}, &ExecutionError{Code: ExecAborted, Message: "aborted"}
	}
	timeout := options.Timeout
	if timeout != 0 {
		if math.IsNaN(timeout) || math.IsInf(timeout, 0) || timeout <= 0 {
			return RunResult{}, &ExecutionError{Code: ExecTimeout, Message: "Invalid timeout: must be a finite number of seconds"}
		}
		if timeout*1000 > maxTimeoutMS {
			return RunResult{}, &ExecutionError{Code: ExecTimeout, Message: "Invalid timeout: maximum is " + jstext.NumberToString(maxTimeoutMS/1000.0) + " seconds"}
		}
	}
	inheritEnv := options.InheritEnv == nil || *options.InheritEnv
	env := map[string]string{}
	if inheritEnv {
		for key, value := range d.shellEnv {
			env[key] = value
		}
	}
	for key, value := range options.Env {
		env[key] = value
	}

	// Aborting ctx, the timeout or a failing callback cancels the request; it
	// still settles with the daemon's answer, or as aborted after the grace.
	requestCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	// The daemon enforces the timeout once it runs the command. This timer
	// also covers starting the connection and a daemon that stopped
	// answering (a rebooting host), so the call ends on time whatever the
	// daemon does.
	var timedOut atomic.Bool
	if timeout != 0 {
		timer := time.AfterFunc(time.Duration(timeout*float64(time.Second)), func() {
			if requestCtx.Err() != nil {
				return
			}
			timedOut.Store(true)
			cancel()
		})
		defer timer.Stop()
	}
	stopped := func() *ExecutionError {
		if timedOut.Load() {
			return &ExecutionError{Code: ExecTimeout, Message: "timeout:" + jstext.NumberToString(timeout), timeout: timeout}
		}
		return &ExecutionError{Code: ExecAborted, Message: "aborted"}
	}
	cwd, err := d.cwd(requestCtx, options.Cwd)
	if err != nil {
		if requestCtx.Err() != nil {
			return RunResult{}, stopped()
		}
		return RunResult{}, &ExecutionError{Code: ExecUnknown, Message: err.Error(), Cause: err}
	}
	if requestCtx.Err() != nil {
		return RunResult{}, stopped()
	}
	fields := append(command, object{}.with("cwd", cwd).with("env", env).with("inheritEnv", inheritEnv)...)
	if d.shellPath != "" {
		fields = fields.with("shellPath", d.shellPath)
	}
	if timeout != 0 {
		fields = fields.with("timeoutMs", timeout*1000)
	}
	if options.Spill != nil {
		fields = fields.with("spill", options.Spill)
	}
	if options.Window != nil {
		fields = fields.with("window", options.Window)
	}

	var callbackErr *ExecutionError
	var running uint32
	started := false
	reply, err := d.connection.Request(requestCtx, "exec", fields, &RequestOptions{
		OnStart: func(id uint32, session int) {
			running, started = id, true
			d.mu.Lock()
			d.running[id] = session
			d.mu.Unlock()
		},
		OnEvent: func(event json.RawMessage, payload []byte) {
			// OnEvent runs on this goroutine, inside Request (Connection's
			// RequestOptions), so no event arrives once it returns: upstream's
			// settled flag has nothing to guard here.
			if callbackErr != nil {
				return
			}
			var output struct {
				Kind    string      `json:"kind"`
				Stream  string      `json:"stream"`
				Skipped *OutputSkip `json:"skipped"`
			}
			if json.Unmarshal(event, &output) != nil || output.Kind != "output" {
				return
			}
			text := jstext.DecodeUTF8(payload)
			if text == "" || options.OnOutput == nil {
				return
			}
			info := OutputInfo{Stream: "stdout", Skipped: output.Skipped}
			if output.Stream == "stderr" {
				info.Stream = "stderr"
			}
			if err := options.OnOutput(text, info); err != nil {
				callbackErr = &ExecutionError{Code: ExecCallbackError, Message: err.Error(), Cause: err}
				cancel()
			}
		},
	})
	if started {
		d.mu.Lock()
		delete(d.running, running)
		d.mu.Unlock()
	}
	if callbackErr != nil {
		return RunResult{}, callbackErr
	}
	if err != nil {
		var remote *RemoteError
		if !errors.As(err, &remote) {
			return RunResult{}, &ExecutionError{Code: ExecUnknown, Message: err.Error(), Cause: err}
		}
		failure := &ExecutionError{Code: ExecUnknown, Message: remote.Message, timeout: timeout}
		switch remote.Code {
		case "timeout":
			failure.Code, failure.Message = ExecTimeout, "timeout:"+jstext.NumberToString(timeout)
		case "aborted":
			failure = stopped()
		case "shell_unavailable", "spawn_error":
			failure.Code = ExecutionErrorCode(remote.Code)
		}
		if spillPath, ok := remote.Fields["spillPath"].(string); ok {
			failure.SpillPath = spillPath
		}
		// This call's own timer may have cancelled the command first, which
		// the daemon then reports as `aborted`.
		exitCode, hasExitCode := remote.Fields["exitCode"].(float64)
		exitedAfterMs, hasExitedAfter := remote.Fields["exitedAfterMs"].(float64)
		if failure.Code == ExecTimeout && hasExitCode && hasExitedAfter {
			failure.Exited = &ExecutionExit{ExitCode: int(exitCode), AfterMs: exitedAfterMs}
		}
		return RunResult{}, failure
	}
	var result struct {
		ExitCode  int     `json:"exitCode"`
		SpillPath *string `json:"spillPath"`
	}
	if err := json.Unmarshal(reply.JSON, &result); err != nil {
		return RunResult{}, &ExecutionError{Code: ExecUnknown, Message: err.Error(), Cause: err}
	}
	run := RunResult{ExitCode: result.ExitCode}
	if result.SpillPath != nil {
		run.SpillPath = *result.SpillPath
	}
	return run, nil
}

// exec is coding.Shell's Exec over runShell: the output streams to OnStdout
// and OnStderr and is collected per stream, and a non-zero exit is a result.
// Failures are *ExecutionError.
func (d *daemonCommands) exec(ctx context.Context, command string, options *coding.ShellExecOptions) (coding.ShellResult, error) {
	if options == nil {
		options = &coding.ShellExecOptions{}
	}
	var stdout, stderr strings.Builder
	run := &RunOptions{
		Cwd:        options.Cwd,
		Env:        options.Env,
		InheritEnv: options.InheritEnv,
		OnOutput: func(text string, info OutputInfo) error {
			if info.Stream == "stderr" {
				stderr.WriteString(text)
				if options.OnStderr != nil {
					options.OnStderr(text)
				}
			} else {
				stdout.WriteString(text)
				if options.OnStdout != nil {
					options.OnStdout(text)
				}
			}
			return nil
		},
	}
	if options.TimeoutSeconds > 0 {
		run.Timeout = float64(options.TimeoutSeconds)
	}
	result, err := d.runShell(ctx, command, run)
	return coding.ShellResult{Stdout: stdout.String(), Stderr: stderr.String(), ExitCode: result.ExitCode}, err
}

// cleanup kills the running commands without aborting them, so they settle
// with their killed status, as NodeExecutionEnv's do.
func (d *daemonCommands) cleanup() {
	d.mu.Lock()
	running := d.running
	d.running = map[uint32]int{}
	d.mu.Unlock()
	for id, session := range running {
		d.connection.Kill(id, session)
	}
}
