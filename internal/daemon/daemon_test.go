package daemon

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteAndReadPID(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "test.pid")

	require.NoError(t, WritePID(pidPath, 12345))

	pid, err := ReadPID(pidPath)
	require.NoError(t, err)
	assert.Equal(t, 12345, pid)
}

func TestReadPIDNotFound(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "nonexistent.pid")

	_, err := ReadPID(pidPath)
	assert.Error(t, err)
}

func TestRemovePID(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "test.pid")
	require.NoError(t, WritePID(pidPath, 12345))

	require.NoError(t, RemovePID(pidPath))

	_, err := os.Stat(pidPath)
	assert.True(t, os.IsNotExist(err))
}

func TestRemovePIDNotFound(t *testing.T) {
	pidPath := filepath.Join(t.TempDir(), "nonexistent.pid")
	// Should not error on missing file
	assert.NoError(t, RemovePID(pidPath))
}

func TestIsRunning(t *testing.T) {
	// Current process should be running
	assert.True(t, IsRunning(os.Getpid()))

	// A very large PID should not be running
	assert.False(t, IsRunning(999999999))
}
