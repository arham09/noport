package runner

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDetectPort(t *testing.T) {
	tests := []struct {
		name     string
		line     string
		wantPort int
		wantOk   bool
	}{
		// Node.js / Express
		{"node express", "Listening on port 3000", 3000, true},
		{"node http", "Server running at http://localhost:3000/", 3000, true},

		// Python Flask
		{"flask", " * Running on http://127.0.0.1:5000", 5000, true},

		// Go
		{"go http", "Listening on :8080", 8080, true},

		// Rails
		{"rails", "* Listening on http://0.0.0.0:3000", 3000, true},

		// Next.js
		{"nextjs", "  - Local:        http://localhost:3000", 3000, true},

		// Vite
		{"vite", "  > Local:   http://localhost:5173/", 5173, true},

		// Generic patterns
		{"port equals", "PORT=4000", 4000, true},
		{"port colon", "port: 9090", 9090, true},
		{"on port", "Started on port 8888", 8888, true},
		{"serving at", "Serving at :4567", 4567, true},
		{"arrow port", "→ :3000", 3000, true},
		{"dash arrow", "-> :3000", 3000, true},

		// Should not match
		{"random text", "Hello world", 0, false},
		{"no port number", "listening on something", 0, false},
		{"port zero", "port=0", 0, false},
		{"port too high", "port=99999", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			port, ok := DetectPort(tt.line)
			assert.Equal(t, tt.wantOk, ok, "ok mismatch for line: %s", tt.line)
			if tt.wantOk {
				assert.Equal(t, tt.wantPort, port, "port mismatch for line: %s", tt.line)
			}
		})
	}
}
