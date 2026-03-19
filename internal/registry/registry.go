package registry

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"
)

// Source indicates how a route was registered.
type Source string

const (
	SourceAlias  Source = "alias"
	SourceRunner Source = "runner"
	SourceAuto   Source = "auto"
)

// Route represents a mapping from a subdomain name to a local port.
type Route struct {
	Name       string    `json:"name"`
	TargetPort int       `json:"target_port"`
	CreatedAt  time.Time `json:"created_at"`
	Source     Source    `json:"source"`
}

// Router is the read-only interface used by the proxy for route lookups.
type Router interface {
	Lookup(name string) (*Route, bool)
	List() []*Route
}

// Registry manages route registrations with thread-safe access and file persistence.
type Registry struct {
	mu       sync.RWMutex
	routes   map[string]*Route
	filePath string
}

var nameRegex = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

// ValidateName checks that a route name is valid:
// lowercase alphanumeric and hyphens, no leading/trailing hyphens, 1-63 chars.
func ValidateName(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("name cannot be empty")
	}
	if len(name) > 63 {
		return fmt.Errorf("name must be 63 characters or fewer, got %d", len(name))
	}
	if !nameRegex.MatchString(name) {
		return fmt.Errorf("name must contain only lowercase letters, numbers, and hyphens, and cannot start or end with a hyphen")
	}
	return nil
}

// New creates a new Registry that persists routes to the given file path.
// It loads any existing routes from the file.
func New(filePath string) (*Registry, error) {
	r := &Registry{
		routes:   make(map[string]*Route),
		filePath: filePath,
	}

	if err := r.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("loading routes: %w", err)
	}

	return r, nil
}

// Register adds or updates a route. If force is false and the name is already
// registered, an error is returned.
func (r *Registry) Register(route *Route, force bool) error {
	if err := ValidateName(route.Name); err != nil {
		return err
	}
	if route.TargetPort < 1 || route.TargetPort > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", route.TargetPort)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	if existing, ok := r.routes[route.Name]; ok && !force {
		return fmt.Errorf("route %q already exists (port %d, source %s); use --force to overwrite",
			existing.Name, existing.TargetPort, existing.Source)
	}

	if route.CreatedAt.IsZero() {
		route.CreatedAt = time.Now()
	}

	r.routes[route.Name] = route
	return r.save()
}

// Remove deletes a route by name. Returns an error if not found.
func (r *Registry) Remove(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.routes[name]; !ok {
		return fmt.Errorf("route %q not found", name)
	}

	delete(r.routes, name)
	return r.save()
}

// Lookup returns a route by name.
func (r *Registry) Lookup(name string) (*Route, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	route, ok := r.routes[name]
	if !ok {
		return nil, false
	}
	// Return a copy to avoid data races.
	cp := *route
	return &cp, true
}

// List returns all routes sorted by name.
func (r *Registry) List() []*Route {
	r.mu.RLock()
	defer r.mu.RUnlock()

	routes := make([]*Route, 0, len(r.routes))
	for _, route := range r.routes {
		cp := *route
		routes = append(routes, &cp)
	}
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].Name < routes[j].Name
	})
	return routes
}

func (r *Registry) load() error {
	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return err
	}

	var routes []*Route
	if err := json.Unmarshal(data, &routes); err != nil {
		return fmt.Errorf("parsing routes file: %w", err)
	}

	for _, route := range routes {
		r.routes[route.Name] = route
	}
	return nil
}

func (r *Registry) save() error {
	routes := make([]*Route, 0, len(r.routes))
	for _, route := range r.routes {
		routes = append(routes, route)
	}
	sort.Slice(routes, func(i, j int) bool {
		return routes[i].Name < routes[j].Name
	})

	data, err := json.MarshalIndent(routes, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling routes: %w", err)
	}

	dir := filepath.Dir(r.filePath)
	tmp, err := os.CreateTemp(dir, "routes-*.json")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("writing temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("closing temp file: %w", err)
	}

	if err := os.Rename(tmpName, r.filePath); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}
