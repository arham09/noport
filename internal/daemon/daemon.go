package daemon

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// WritePID writes the given PID to the file at pidPath.
func WritePID(pidPath string, pid int) error {
	return os.WriteFile(pidPath, []byte(strconv.Itoa(pid)), 0o644)
}

// ReadPID reads the PID from the file at pidPath.
func ReadPID(pidPath string) (int, error) {
	data, err := os.ReadFile(pidPath)
	if err != nil {
		return 0, fmt.Errorf("reading PID file: %w", err)
	}

	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, fmt.Errorf("parsing PID file: %w", err)
	}

	return pid, nil
}

// RemovePID removes the PID file.
func RemovePID(pidPath string) error {
	if err := os.Remove(pidPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("removing PID file: %w", err)
	}
	return nil
}

// IsRunning checks if a process with the given PID is running.
func IsRunning(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// Signal 0 checks if the process exists without sending a signal.
	err = process.Signal(syscall.Signal(0))
	return err == nil
}

// StartBackground starts the portless binary in the background with the given args.
// It returns the PID of the started process.
func StartBackground(binary string, args []string, logFile string) (int, error) {
	lf, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return 0, fmt.Errorf("opening log file: %w", err)
	}

	cmd := exec.Command(binary, args...)
	cmd.Stdout = lf
	cmd.Stderr = lf
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}

	if err := cmd.Start(); err != nil {
		lf.Close()
		return 0, fmt.Errorf("starting background process: %w", err)
	}

	// Don't wait for the process, let it run in background
	go func() {
		cmd.Wait()
		lf.Close()
	}()

	return cmd.Process.Pid, nil
}

// StopDaemon sends SIGTERM to the process with the given PID and waits for it to exit.
func StopDaemon(pidPath string) error {
	pid, err := ReadPID(pidPath)
	if err != nil {
		return fmt.Errorf("reading PID: %w", err)
	}

	if !IsRunning(pid) {
		RemovePID(pidPath)
		return fmt.Errorf("process %d is not running (stale PID file removed)", pid)
	}

	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("finding process: %w", err)
	}

	if err := process.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("sending SIGTERM: %w", err)
	}

	// Wait for process to exit (up to 5 seconds)
	for i := 0; i < 50; i++ {
		if !IsRunning(pid) {
			RemovePID(pidPath)
			return nil
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Force kill if still running
	process.Signal(syscall.SIGKILL)
	RemovePID(pidPath)
	return nil
}
