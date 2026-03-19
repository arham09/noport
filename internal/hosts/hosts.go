package hosts

import (
	"fmt"
	"os"
	"strings"

	"github.com/arham09/noport/internal/registry"
)

const (
	beginMarker = "# BEGIN noport managed block"
	endMarker   = "# END noport managed block"
)

// Sync updates the hosts file with entries for all routes.
func Sync(hostsPath string, routes []*registry.Route, tld string) error {
	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("reading hosts file: %w", err)
	}

	cleaned := removeBlock(string(content))

	if len(routes) > 0 {
		block := buildBlock(routes, tld)
		cleaned = strings.TrimRight(cleaned, "\n") + "\n\n" + block + "\n"
	}

	if err := os.WriteFile(hostsPath, []byte(cleaned), 0o644); err != nil {
		return fmt.Errorf("writing hosts file: %w", err)
	}

	return nil
}

// Clean removes the managed block from the hosts file.
func Clean(hostsPath string) error {
	content, err := os.ReadFile(hostsPath)
	if err != nil {
		return fmt.Errorf("reading hosts file: %w", err)
	}

	cleaned := removeBlock(string(content))

	if err := os.WriteFile(hostsPath, []byte(cleaned), 0o644); err != nil {
		return fmt.Errorf("writing hosts file: %w", err)
	}

	return nil
}

func buildBlock(routes []*registry.Route, tld string) string {
	var sb strings.Builder
	sb.WriteString(beginMarker + "\n")
	for _, r := range routes {
		sb.WriteString(fmt.Sprintf("127.0.0.1 %s.%s\n", r.Name, tld))
	}
	sb.WriteString(endMarker)
	return sb.String()
}

func removeBlock(content string) string {
	lines := strings.Split(content, "\n")
	var result []string
	inBlock := false

	for _, line := range lines {
		if strings.TrimSpace(line) == beginMarker {
			inBlock = true
			continue
		}
		if strings.TrimSpace(line) == endMarker {
			inBlock = false
			continue
		}
		if !inBlock {
			result = append(result, line)
		}
	}

	// Remove trailing empty lines that were before the block
	text := strings.Join(result, "\n")
	return strings.TrimRight(text, "\n") + "\n"
}
