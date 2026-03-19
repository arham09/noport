package proxy

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/arham09/noport/internal/registry"
	"github.com/rs/zerolog"
)

// Server is the reverse proxy server.
type Server struct {
	router  registry.Router
	tld     string
	addr    string
	logger  zerolog.Logger
	proxies sync.Map // map[int]*httputil.ReverseProxy
}

// NewServer creates a new proxy server.
func NewServer(router registry.Router, tld, addr string, logger zerolog.Logger) *Server {
	return &Server{
		router: router,
		tld:    tld,
		addr:   addr,
		logger: logger,
	}
}

// Start starts the HTTP server and blocks until ctx is cancelled.
func (s *Server) Start(ctx context.Context) error {
	handler := s.buildMiddlewareChain(s)

	srv := &http.Server{
		Addr:              s.addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info().Str("addr", s.addr).Msg("proxy server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		s.logger.Info().Msg("shutting down proxy server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown error: %w", err)
		}
		return nil
	}
}

// StartTLS starts the HTTPS server with the given TLS config and blocks until ctx is cancelled.
func (s *Server) StartTLS(ctx context.Context, tlsCfg *tls.Config) error {
	handler := s.buildMiddlewareChain(s)

	srv := &http.Server{
		Addr:              s.addr,
		Handler:           handler,
		TLSConfig:         tlsCfg,
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		s.logger.Info().Str("addr", s.addr).Msg("proxy server starting (TLS)")
		if err := srv.ListenAndServeTLS("", ""); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		s.logger.Info().Msg("shutting down proxy server")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown error: %w", err)
		}
		return nil
	}
}

// ServeHTTP handles incoming requests by routing based on subdomain.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	subdomain := s.extractSubdomain(r.Host)

	// Bare TLD → dashboard
	if subdomain == "" {
		// Check for health endpoint
		if r.URL.Path == "/_portless/health" {
			s.handleHealth(w, r)
			return
		}
		s.handleDashboard(w, r)
		return
	}

	route, ok := s.router.Lookup(subdomain)
	if !ok {
		s.handleNotFound(w, r, subdomain)
		return
	}

	proxy := s.getOrCreateProxy(route.TargetPort)
	proxy.ServeHTTP(w, r)
}

func (s *Server) extractSubdomain(host string) string {
	// Strip port if present
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}

	h = strings.ToLower(h)

	// Check if it ends with our TLD
	suffix := "." + s.tld
	if !strings.HasSuffix(h, suffix) {
		// Might be bare TLD
		if h == s.tld {
			return ""
		}
		return ""
	}

	return strings.TrimSuffix(h, suffix)
}

func (s *Server) getOrCreateProxy(port int) *httputil.ReverseProxy {
	if v, ok := s.proxies.Load(port); ok {
		return v.(*httputil.ReverseProxy)
	}

	target := &url.URL{
		Scheme: "http",
		Host:   fmt.Sprintf("127.0.0.1:%d", port),
	}

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			pr.SetURL(target)
			pr.Out.Host = pr.In.Host
		},
	}

	actual, _ := s.proxies.LoadOrStore(port, proxy)
	return actual.(*httputil.ReverseProxy)
}

func (s *Server) handleDashboard(w http.ResponseWriter, _ *http.Request) {
	routes := s.router.List()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><title>noport</title>
<style>
body { font-family: system-ui, sans-serif; max-width: 800px; margin: 40px auto; padding: 0 20px; }
h1 { color: #333; }
table { width: 100%%; border-collapse: collapse; }
th, td { text-align: left; padding: 8px 12px; border-bottom: 1px solid #eee; }
th { background: #f8f8f8; }
a { color: #0066cc; }
.empty { color: #888; font-style: italic; }
</style></head><body>
<h1>noport Routes</h1>`)

	if len(routes) == 0 {
		fmt.Fprintf(w, `<p class="empty">No routes configured. Use <code>noport alias &lt;name&gt; &lt;port&gt;</code> to add one.</p>`)
	} else {
		fmt.Fprintf(w, `<table><tr><th>Name</th><th>Port</th><th>URL</th><th>Source</th></tr>`)
		for _, r := range routes {
			routeURL := fmt.Sprintf("http://%s.%s", r.Name, s.tld)
			fmt.Fprintf(w, `<tr><td>%s</td><td>%d</td><td><a href="%s">%s</a></td><td>%s</td></tr>`,
				r.Name, r.TargetPort, routeURL, routeURL, r.Source)
		}
		fmt.Fprintf(w, `</table>`)
	}

	fmt.Fprintf(w, `</body></html>`)
}

func (s *Server) handleNotFound(w http.ResponseWriter, _ *http.Request, subdomain string) {
	routes := s.router.List()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)

	fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><title>Not Found - noport</title>
<style>
body { font-family: system-ui, sans-serif; max-width: 800px; margin: 40px auto; padding: 0 20px; }
h1 { color: #cc3333; }
a { color: #0066cc; }
ul { list-style: none; padding: 0; }
li { padding: 4px 0; }
</style></head><body>
<h1>Route Not Found</h1>
<p>No route configured for <strong>%s</strong>.</p>`, subdomain)

	if len(routes) > 0 {
		fmt.Fprintf(w, `<p>Available routes:</p><ul>`)
		for _, r := range routes {
			routeURL := fmt.Sprintf("http://%s.%s", r.Name, s.tld)
			fmt.Fprintf(w, `<li><a href="%s">%s</a> → port %d</li>`, routeURL, r.Name, r.TargetPort)
		}
		fmt.Fprintf(w, `</ul>`)
	}

	fmt.Fprintf(w, `</body></html>`)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	routes := s.router.List()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, `{"status":"ok","routes":%d}`, len(routes))
}
