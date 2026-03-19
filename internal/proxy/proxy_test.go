package proxy

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/arham09/noport/internal/registry"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRouter implements registry.Router for testing.
type mockRouter struct {
	routes map[string]*registry.Route
}

func (m *mockRouter) Lookup(name string) (*registry.Route, bool) {
	r, ok := m.routes[name]
	return r, ok
}

func (m *mockRouter) List() []*registry.Route {
	var routes []*registry.Route
	for _, r := range m.routes {
		routes = append(routes, r)
	}
	return routes
}

func newTestServer(router registry.Router) *Server {
	logger := zerolog.Nop()
	return NewServer(router, "localhost", ":80", logger)
}

func TestExtractSubdomain(t *testing.T) {
	s := newTestServer(&mockRouter{})

	tests := []struct {
		name     string
		host     string
		expected string
	}{
		{"bare localhost", "localhost", ""},
		{"bare localhost with port", "localhost:80", ""},
		{"subdomain", "myapp.localhost", "myapp"},
		{"subdomain with port", "myapp.localhost:80", "myapp"},
		{"nested subdomain", "sub.myapp.localhost", "sub.myapp"},
		{"uppercase", "MyApp.Localhost", "myapp"},
		{"unknown host", "example.com", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := s.extractSubdomain(tt.host)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestDashboard(t *testing.T) {
	router := &mockRouter{routes: map[string]*registry.Route{
		"myapp": {Name: "myapp", TargetPort: 3000, Source: registry.SourceAlias},
	}}
	s := newTestServer(router)

	req := httptest.NewRequest("GET", "http://localhost/", nil)
	req.Host = "localhost"
	w := httptest.NewRecorder()

	s.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "noport Routes")
	assert.Contains(t, body, "myapp")
	assert.Contains(t, body, "3000")
}

func TestDashboardEmpty(t *testing.T) {
	router := &mockRouter{routes: map[string]*registry.Route{}}
	s := newTestServer(router)

	req := httptest.NewRequest("GET", "http://localhost/", nil)
	req.Host = "localhost"
	w := httptest.NewRecorder()

	s.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "No routes configured")
}

func TestNotFound(t *testing.T) {
	router := &mockRouter{routes: map[string]*registry.Route{
		"other": {Name: "other", TargetPort: 4000, Source: registry.SourceAlias},
	}}
	s := newTestServer(router)

	req := httptest.NewRequest("GET", "http://unknown.localhost/", nil)
	req.Host = "unknown.localhost"
	w := httptest.NewRecorder()

	s.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "Route Not Found")
	assert.Contains(t, body, "unknown")
	assert.Contains(t, body, "other")
}

func TestProxyIntegration(t *testing.T) {
	// Start a backend server
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", "true")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("hello from backend"))
	}))
	defer backend.Close()

	// Parse backend port
	var backendPort int
	fmt.Sscanf(backend.Listener.Addr().String(), "127.0.0.1:%d", &backendPort)

	router := &mockRouter{routes: map[string]*registry.Route{
		"myapp": {Name: "myapp", TargetPort: backendPort, Source: registry.SourceAlias},
	}}
	s := newTestServer(router)

	req := httptest.NewRequest("GET", "http://myapp.localhost/test", nil)
	req.Host = "myapp.localhost"
	w := httptest.NewRecorder()

	s.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body, _ := io.ReadAll(w.Result().Body)
	assert.Equal(t, "hello from backend", string(body))
}

func TestHealthEndpoint(t *testing.T) {
	router := &mockRouter{routes: map[string]*registry.Route{
		"app1": {Name: "app1", TargetPort: 3000, Source: registry.SourceAlias},
	}}
	s := newTestServer(router)

	req := httptest.NewRequest("GET", "http://localhost/_portless/health", nil)
	req.Host = "localhost"
	w := httptest.NewRecorder()

	s.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"status":"ok"`)
	assert.Contains(t, w.Body.String(), `"routes":1`)
}

func TestRequestIDMiddleware(t *testing.T) {
	router := &mockRouter{routes: map[string]*registry.Route{}}
	s := newTestServer(router)
	handler := s.buildMiddlewareChain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Without existing request ID
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	id := w.Header().Get(requestIDHeader)
	require.NotEmpty(t, id)

	// With existing request ID
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.Header.Set(requestIDHeader, "my-custom-id")
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	assert.Equal(t, "my-custom-id", w2.Header().Get(requestIDHeader))
}

func TestRecoveryMiddleware(t *testing.T) {
	router := &mockRouter{routes: map[string]*registry.Route{}}
	s := newTestServer(router)
	handler := s.buildMiddlewareChain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("test panic")
	}))

	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Should not panic
	handler.ServeHTTP(w, req)
	assert.Equal(t, http.StatusBadGateway, w.Code)
}
