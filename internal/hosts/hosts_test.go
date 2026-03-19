package hosts

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/arham09/noport/internal/registry"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeHosts(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "hosts")
	require.NoError(t, os.WriteFile(p, []byte(content), 0o644))
	return p
}

func readHosts(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func TestSyncEmpty(t *testing.T) {
	path := writeHosts(t, "127.0.0.1 localhost\n")

	routes := []*registry.Route{
		{Name: "myapp", TargetPort: 3000, Source: registry.SourceAlias},
	}

	err := Sync(path, routes, "localhost")
	require.NoError(t, err)

	content := readHosts(t, path)
	assert.Contains(t, content, "127.0.0.1 localhost")
	assert.Contains(t, content, beginMarker)
	assert.Contains(t, content, "127.0.0.1 myapp.localhost")
	assert.Contains(t, content, endMarker)
}

func TestSyncPreservesExisting(t *testing.T) {
	initial := "127.0.0.1 localhost\n::1 localhost\n"
	path := writeHosts(t, initial)

	routes := []*registry.Route{
		{Name: "app1", TargetPort: 3000, Source: registry.SourceAlias},
		{Name: "app2", TargetPort: 4000, Source: registry.SourceRunner},
	}

	err := Sync(path, routes, "localhost")
	require.NoError(t, err)

	content := readHosts(t, path)
	assert.Contains(t, content, "127.0.0.1 localhost")
	assert.Contains(t, content, "::1 localhost")
	assert.Contains(t, content, "127.0.0.1 app1.localhost")
	assert.Contains(t, content, "127.0.0.1 app2.localhost")
}

func TestSyncReplacesExistingBlock(t *testing.T) {
	initial := "127.0.0.1 localhost\n" +
		beginMarker + "\n" +
		"127.0.0.1 oldapp.localhost\n" +
		endMarker + "\n"
	path := writeHosts(t, initial)

	routes := []*registry.Route{
		{Name: "newapp", TargetPort: 5000, Source: registry.SourceAlias},
	}

	err := Sync(path, routes, "localhost")
	require.NoError(t, err)

	content := readHosts(t, path)
	assert.NotContains(t, content, "oldapp")
	assert.Contains(t, content, "127.0.0.1 newapp.localhost")
}

func TestClean(t *testing.T) {
	initial := "127.0.0.1 localhost\n" +
		beginMarker + "\n" +
		"127.0.0.1 myapp.localhost\n" +
		endMarker + "\n"
	path := writeHosts(t, initial)

	err := Clean(path)
	require.NoError(t, err)

	content := readHosts(t, path)
	assert.Contains(t, content, "127.0.0.1 localhost")
	assert.NotContains(t, content, beginMarker)
	assert.NotContains(t, content, "myapp")
	assert.NotContains(t, content, endMarker)
}

func TestCleanNoBlock(t *testing.T) {
	initial := "127.0.0.1 localhost\n"
	path := writeHosts(t, initial)

	err := Clean(path)
	require.NoError(t, err)

	content := readHosts(t, path)
	assert.Contains(t, content, "127.0.0.1 localhost")
}

func TestSyncIdempotent(t *testing.T) {
	path := writeHosts(t, "127.0.0.1 localhost\n")
	routes := []*registry.Route{
		{Name: "myapp", TargetPort: 3000, Source: registry.SourceAlias},
	}

	require.NoError(t, Sync(path, routes, "localhost"))
	first := readHosts(t, path)

	require.NoError(t, Sync(path, routes, "localhost"))
	second := readHosts(t, path)

	assert.Equal(t, first, second)
}

func TestSyncNoRoutes(t *testing.T) {
	path := writeHosts(t, "127.0.0.1 localhost\n")

	err := Sync(path, nil, "localhost")
	require.NoError(t, err)

	content := readHosts(t, path)
	assert.NotContains(t, content, beginMarker)
}
