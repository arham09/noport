package runner

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/arham09/noport/internal/registry"
	"github.com/rs/zerolog"
)

// Runner manages a child process and auto-registers its port.
type Runner struct {
	Name     string
	Command  string
	Args     []string
	Registry *registry.Registry
	Logger   zerolog.Logger
	TLD      string
}

// Run starts the child process, detects its port, registers it, and waits for exit.
func (r *Runner) Run(ctx context.Context) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	cmd := exec.CommandContext(ctx, r.Command, r.Args...)
	cmd.Env = os.Environ()

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("creating stdout pipe: %w", err)
	}

	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("creating stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("starting command: %w", err)
	}

	r.Logger.Info().
		Str("name", r.Name).
		Str("command", r.Command).
		Strs("args", r.Args).
		Int("pid", cmd.Process.Pid).
		Msg("started child process")

	// Forward signals to child
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		for sig := range sigCh {
			if cmd.Process != nil {
				cmd.Process.Signal(sig)
			}
		}
	}()
	defer signal.Stop(sigCh)

	portDetected := make(chan int, 1)

	// Scan stdout and stderr for port
	scanOutput := func(reader io.Reader, prefix string) {
		scanner := bufio.NewScanner(reader)
		for scanner.Scan() {
			line := scanner.Text()
			fmt.Fprintf(os.Stdout, "[%s] %s\n", r.Name, line)

			if port, ok := DetectPort(line); ok {
				select {
				case portDetected <- port:
					r.Logger.Info().
						Str("name", r.Name).
						Int("port", port).
						Msg("detected port")
				default:
					// Already detected
				}
			}
		}
	}

	go scanOutput(stdoutPipe, "stdout")
	go scanOutput(stderrPipe, "stderr")

	// Wait for port detection or process exit
	go func() {
		select {
		case port := <-portDetected:
			route := &registry.Route{
				Name:       r.Name,
				TargetPort: port,
				Source:     registry.SourceRunner,
				CreatedAt:  time.Now(),
			}
			if err := r.Registry.Register(route, true); err != nil {
				r.Logger.Error().Err(err).Msg("registering route")
			} else {
				r.Logger.Info().
					Str("name", r.Name).
					Int("port", port).
					Str("url", fmt.Sprintf("http://%s.%s", r.Name, r.TLD)).
					Msg("route registered")
				fmt.Fprintf(os.Stderr, "noport: %s.%s → localhost:%d\n", r.Name, r.TLD, port)
			}
		case <-ctx.Done():
		}
	}()

	err = cmd.Wait()

	// Deregister route on exit
	if rmErr := r.Registry.Remove(r.Name); rmErr != nil {
		r.Logger.Debug().Err(rmErr).Msg("deregistering route (may not have been registered)")
	} else {
		r.Logger.Info().Str("name", r.Name).Msg("route deregistered")
	}

	if err != nil {
		// If killed by signal, don't treat as error
		if ctx.Err() != nil {
			return nil
		}
		return fmt.Errorf("command exited: %w", err)
	}
	return nil
}
