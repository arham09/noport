package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORTLESS_PORT", "")
	t.Setenv("PORTLESS_TLD", "")
	t.Setenv("PORTLESS_HTTPS", "")
	t.Setenv("PORTLESS_DATA_DIR", t.TempDir())
	t.Setenv("PORTLESS_LOG_LEVEL", "")

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, 80, cfg.Port)
	assert.Equal(t, "localhost", cfg.TLD)
	assert.False(t, cfg.HTTPS)
	assert.Equal(t, "info", cfg.LogLevel)
}

func TestLoadOverrides(t *testing.T) {
	dataDir := t.TempDir()

	tests := []struct {
		name    string
		envs    map[string]string
		check   func(t *testing.T, cfg *Config)
		wantErr bool
	}{
		{
			name: "custom port",
			envs: map[string]string{
				"PORTLESS_PORT":     "8080",
				"PORTLESS_DATA_DIR": dataDir,
			},
			check: func(t *testing.T, cfg *Config) {
				assert.Equal(t, 8080, cfg.Port)
			},
		},
		{
			name: "custom TLD",
			envs: map[string]string{
				"PORTLESS_TLD":      "test",
				"PORTLESS_DATA_DIR": dataDir,
			},
			check: func(t *testing.T, cfg *Config) {
				assert.Equal(t, "test", cfg.TLD)
			},
		},
		{
			name: "HTTPS enabled",
			envs: map[string]string{
				"PORTLESS_HTTPS":    "true",
				"PORTLESS_DATA_DIR": dataDir,
			},
			check: func(t *testing.T, cfg *Config) {
				assert.True(t, cfg.HTTPS)
			},
		},
		{
			name: "custom data dir",
			envs: map[string]string{
				"PORTLESS_DATA_DIR": dataDir,
			},
			check: func(t *testing.T, cfg *Config) {
				assert.Equal(t, dataDir, cfg.DataDir)
			},
		},
		{
			name: "custom log level",
			envs: map[string]string{
				"PORTLESS_LOG_LEVEL": "debug",
				"PORTLESS_DATA_DIR":  dataDir,
			},
			check: func(t *testing.T, cfg *Config) {
				assert.Equal(t, "debug", cfg.LogLevel)
			},
		},
		{
			name: "invalid port - not a number",
			envs: map[string]string{
				"PORTLESS_PORT":     "abc",
				"PORTLESS_DATA_DIR": dataDir,
			},
			wantErr: true,
		},
		{
			name: "invalid port - out of range",
			envs: map[string]string{
				"PORTLESS_PORT":     "70000",
				"PORTLESS_DATA_DIR": dataDir,
			},
			wantErr: true,
		},
		{
			name: "invalid HTTPS",
			envs: map[string]string{
				"PORTLESS_HTTPS":    "notabool",
				"PORTLESS_DATA_DIR": dataDir,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear all PORTLESS_ env vars
			t.Setenv("PORTLESS_PORT", "")
			t.Setenv("PORTLESS_TLD", "")
			t.Setenv("PORTLESS_HTTPS", "")
			t.Setenv("PORTLESS_DATA_DIR", "")
			t.Setenv("PORTLESS_LOG_LEVEL", "")

			for k, v := range tt.envs {
				t.Setenv(k, v)
			}

			cfg, err := Load()
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

func TestConfigPaths(t *testing.T) {
	cfg := &Config{DataDir: "/tmp/portless-test"}

	assert.Equal(t, "/tmp/portless-test/routes.json", cfg.RoutesFile())
	assert.Equal(t, "/tmp/portless-test/ca", cfg.CADir())
	assert.Equal(t, "/tmp/portless-test/noport.pid", cfg.PIDFile())
	assert.Equal(t, "/tmp/portless-test/noport.log", cfg.LogFile())
}

func TestLoadCreatesDataDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "dir")
	t.Setenv("PORTLESS_DATA_DIR", dir)
	t.Setenv("PORTLESS_PORT", "")
	t.Setenv("PORTLESS_TLD", "")
	t.Setenv("PORTLESS_HTTPS", "")
	t.Setenv("PORTLESS_LOG_LEVEL", "")

	_, err := Load()
	require.NoError(t, err)

	info, err := os.Stat(dir)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}
