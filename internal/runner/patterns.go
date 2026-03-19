package runner

import (
	"regexp"
	"strconv"
)

// portPattern is a compiled regex with its description.
type portPattern struct {
	re   *regexp.Regexp
	desc string
}

var patterns = []portPattern{
	// "Listening on :3000" or "listening on port 3000"
	{regexp.MustCompile(`(?i)listening\s+on\s+(?::|\s*port\s*)(\d+)`), "listening on :PORT"},
	// "http://localhost:3000" or "http://127.0.0.1:3000" or "http://0.0.0.0:3000"
	{regexp.MustCompile(`https?://(?:localhost|127\.0\.0\.1|0\.0\.0\.0):(\d+)`), "http://localhost:PORT"},
	// "port 3000" or "PORT=3000" or "port=3000"
	{regexp.MustCompile(`(?i)port[=:\s]+(\d+)`), "port=PORT"},
	// "on port 3000" or "started on port 3000"
	{regexp.MustCompile(`(?i)on\s+port\s+(\d+)`), "on port PORT"},
	// "listening at 0.0.0.0:3000" or "serving at :3000"
	{regexp.MustCompile(`(?i)(?:listening|serving|started|running)\s+(?:at|on)\s+(?:\S*:)?(\d+)`), "serving at :PORT"},
	// "Local:   http://localhost:5173/"  (Vite format)
	{regexp.MustCompile(`(?i)local:\s+https?://(?:localhost|127\.0\.0\.1|0\.0\.0\.0):(\d+)`), "Local: http://localhost:PORT"},
	// ":3000" at start of line or after arrow
	{regexp.MustCompile(`(?:^|→|->|=>)\s*:(\d+)`), ":PORT"},
}

// DetectPort tries each pattern against a line of output and returns the
// detected port if found.
func DetectPort(line string) (int, bool) {
	for _, p := range patterns {
		matches := p.re.FindStringSubmatch(line)
		if len(matches) >= 2 {
			port, err := strconv.Atoi(matches[1])
			if err != nil {
				continue
			}
			if port >= 1 && port <= 65535 {
				return port, true
			}
		}
	}
	return 0, false
}
