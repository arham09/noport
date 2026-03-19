package registry

import (
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid simple", "myapp", false},
		{"valid with numbers", "app123", false},
		{"valid with hyphens", "my-app", false},
		{"valid single char", "a", false},
		{"valid max length", strings.Repeat("a", 63), false},
		{"empty", "", true},
		{"too long", strings.Repeat("a", 64), true},
		{"leading hyphen", "-app", true},
		{"trailing hyphen", "app-", true},
		{"uppercase", "MyApp", true},
		{"spaces", "my app", true},
		{"underscores", "my_app", true},
		{"dots", "my.app", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateName(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func newTestRegistry(t *testing.T) *Registry {
	t.Helper()
	fp := filepath.Join(t.TempDir(), "routes.json")
	reg, err := New(fp)
	require.NoError(t, err)
	return reg
}

func TestRegisterAndLookup(t *testing.T) {
	reg := newTestRegistry(t)

	route := &Route{Name: "myapp", TargetPort: 3000, Source: SourceAlias}
	require.NoError(t, reg.Register(route, false))

	found, ok := reg.Lookup("myapp")
	require.True(t, ok)
	assert.Equal(t, "myapp", found.Name)
	assert.Equal(t, 3000, found.TargetPort)
	assert.Equal(t, SourceAlias, found.Source)
	assert.False(t, found.CreatedAt.IsZero())
}

func TestLookupNotFound(t *testing.T) {
	reg := newTestRegistry(t)

	_, ok := reg.Lookup("nonexistent")
	assert.False(t, ok)
}

func TestRegisterConflict(t *testing.T) {
	reg := newTestRegistry(t)

	route := &Route{Name: "myapp", TargetPort: 3000, Source: SourceAlias}
	require.NoError(t, reg.Register(route, false))

	route2 := &Route{Name: "myapp", TargetPort: 4000, Source: SourceAlias}
	err := reg.Register(route2, false)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestRegisterForce(t *testing.T) {
	reg := newTestRegistry(t)

	route := &Route{Name: "myapp", TargetPort: 3000, Source: SourceAlias}
	require.NoError(t, reg.Register(route, false))

	route2 := &Route{Name: "myapp", TargetPort: 4000, Source: SourceRunner}
	require.NoError(t, reg.Register(route2, true))

	found, ok := reg.Lookup("myapp")
	require.True(t, ok)
	assert.Equal(t, 4000, found.TargetPort)
	assert.Equal(t, SourceRunner, found.Source)
}

func TestRemove(t *testing.T) {
	reg := newTestRegistry(t)

	route := &Route{Name: "myapp", TargetPort: 3000, Source: SourceAlias}
	require.NoError(t, reg.Register(route, false))
	require.NoError(t, reg.Remove("myapp"))

	_, ok := reg.Lookup("myapp")
	assert.False(t, ok)
}

func TestRemoveNotFound(t *testing.T) {
	reg := newTestRegistry(t)
	err := reg.Remove("nonexistent")
	assert.Error(t, err)
}

func TestList(t *testing.T) {
	reg := newTestRegistry(t)

	require.NoError(t, reg.Register(&Route{Name: "beta", TargetPort: 3001, Source: SourceAlias}, false))
	require.NoError(t, reg.Register(&Route{Name: "alpha", TargetPort: 3000, Source: SourceAlias}, false))
	require.NoError(t, reg.Register(&Route{Name: "gamma", TargetPort: 3002, Source: SourceRunner}, false))

	routes := reg.List()
	require.Len(t, routes, 3)
	assert.Equal(t, "alpha", routes[0].Name)
	assert.Equal(t, "beta", routes[1].Name)
	assert.Equal(t, "gamma", routes[2].Name)
}

func TestPersistence(t *testing.T) {
	fp := filepath.Join(t.TempDir(), "routes.json")

	reg1, err := New(fp)
	require.NoError(t, err)

	now := time.Now().Truncate(time.Second)
	require.NoError(t, reg1.Register(&Route{
		Name: "myapp", TargetPort: 3000, Source: SourceAlias, CreatedAt: now,
	}, false))

	// Load from same file
	reg2, err := New(fp)
	require.NoError(t, err)

	found, ok := reg2.Lookup("myapp")
	require.True(t, ok)
	assert.Equal(t, "myapp", found.Name)
	assert.Equal(t, 3000, found.TargetPort)
	assert.Equal(t, SourceAlias, found.Source)
}

func TestConcurrentAccess(t *testing.T) {
	reg := newTestRegistry(t)

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			name := "app" + strings.Repeat("a", i%10)
			_ = reg.Register(&Route{Name: name, TargetPort: 3000 + i, Source: SourceAlias}, true)
			reg.Lookup(name)
			reg.List()
		}(i)
	}
	wg.Wait()
}

func TestRegisterInvalidPort(t *testing.T) {
	reg := newTestRegistry(t)

	err := reg.Register(&Route{Name: "myapp", TargetPort: 0, Source: SourceAlias}, false)
	assert.Error(t, err)

	err = reg.Register(&Route{Name: "myapp", TargetPort: 70000, Source: SourceAlias}, false)
	assert.Error(t, err)
}

func TestRegisterInvalidName(t *testing.T) {
	reg := newTestRegistry(t)

	err := reg.Register(&Route{Name: "INVALID", TargetPort: 3000, Source: SourceAlias}, false)
	assert.Error(t, err)
}

