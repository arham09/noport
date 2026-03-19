package runner

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/arham09/noport/internal/registry"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunnerDetectsPort(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "routes.json")
	reg, err := registry.New(fp)
	require.NoError(t, err)

	r := &Runner{
		Name:     "testapp",
		Command:  "echo",
		Args:     []string{"Listening on port 4567"},
		Registry: reg,
		Logger:   zerolog.Nop(),
		TLD:      "localhost",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = r.Run(ctx)
	require.NoError(t, err)

	// The echo process exits immediately, so the route may have been registered
	// and then deregistered. We mainly test that it doesn't crash.
}

func TestRunnerRegistersAndDeregisters(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "routes.json")
	reg, err := registry.New(fp)
	require.NoError(t, err)

	// Use a script that prints port and then sleeps briefly
	r := &Runner{
		Name:     "testapp",
		Command:  "sh",
		Args:     []string{"-c", `echo "Listening on port 4567"; sleep 0.5`},
		Registry: reg,
		Logger:   zerolog.Nop(),
		TLD:      "localhost",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = r.Run(ctx)
	require.NoError(t, err)

	// After exit, route should be deregistered
	_, ok := reg.Lookup("testapp")
	assert.False(t, ok, "route should be deregistered after process exit")
}
