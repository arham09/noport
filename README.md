# noport

A local dev reverse proxy that maps `<name>.localhost` subdomains to local ports, replacing `localhost:<port>` URLs with stable, human-readable `.localhost` URLs.

## Installation

### From source

```bash
go install github.com/arham09/noport/cmd/noport@latest
```

### Build locally

```bash
git clone https://github.com/arham09/noport.git
cd noport
make build
# Binary: ./noport
```

## Quick Start

### 1. Start the proxy

```bash
# Foreground (port 80 requires sudo on macOS/Linux)
sudo noport proxy start --foreground

# Or on a non-privileged port
noport proxy start --foreground -p 8080

# Background mode
sudo noport proxy start
```

### 2. Register a route

```bash
# Map myapp.localhost → localhost:3000
noport alias myapp 3000
```

### 3. Open in browser

Navigate to `http://myapp.localhost` (or `http://myapp.localhost:8080` if using a custom port).

### 4. Auto-detect with runner

Instead of manually aliasing, let noport detect the port automatically:

```bash
# Shorthand syntax
noport myapp npm start

# Explicit syntax
noport run --name myapp -- npm start
```

noport scans the child process output for common port patterns (e.g., `Listening on port 3000`) and auto-registers the route.

## Commands

### `noport alias <name> <port>`

Create a route mapping.

```bash
noport alias api 4000          # api.localhost → localhost:4000
noport alias api 5000 --force  # overwrite existing
noport alias --remove api      # remove route
```

### `noport list`

List all registered routes.

```bash
noport list
# NAME   PORT  URL                    SOURCE  CREATED
# api    4000  http://api.localhost   alias   2024-01-15 10:30:00
# web    3000  http://web.localhost   runner  2024-01-15 10:35:00
```

### `noport run --name <name> -- <command> [args...]`

Run a command and auto-detect its port.

```bash
noport run --name api -- go run ./cmd/server
noport run --name web -- npm run dev
```

### `noport <name> <command> [args...]`

Shorthand for `noport run`:

```bash
noport api go run ./cmd/server
noport web npm run dev
```

### `noport proxy start`

Start the reverse proxy server.

| Flag | Description |
|------|-------------|
| `-p, --port` | Port to listen on (default: 80) |
| `--https` | Enable HTTPS with auto-generated certificates |
| `--foreground` | Run in foreground instead of daemonizing |

### `noport proxy stop`

Stop the background proxy server.

### `noport trust`

Install the noport CA certificate into the system trust store (for HTTPS support). Requires sudo.

```bash
sudo noport trust
```

### `noport hosts sync`

Sync routes to `/etc/hosts`. Useful for older browsers that don't auto-resolve `*.localhost`. Requires sudo.

```bash
sudo noport hosts sync
```

### `noport hosts clean`

Remove noport-managed entries from `/etc/hosts`.

```bash
sudo noport hosts clean
```

### `noport version`

Print the version.

## HTTPS Support

```bash
# 1. Generate CA and install to system trust store
sudo noport trust

# 2. Start proxy with HTTPS
sudo noport proxy start --foreground --https

# 3. Access via HTTPS
# https://myapp.localhost
```

noport generates a local CA (stored in `~/.noport/ca/`) and creates per-subdomain leaf certificates on-the-fly.

## Configuration

noport is configured via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORTLESS_PORT` | `80` | Proxy listen port |
| `PORTLESS_TLD` | `localhost` | TLD for subdomains |
| `PORTLESS_HTTPS` | `false` | Enable HTTPS |
| `PORTLESS_DATA_DIR` | `~/.noport` | Data directory |
| `PORTLESS_LOG_LEVEL` | `info` | Log level (debug, info, warn, error) |

## How It Works

1. **`.localhost` TLD**: Per [RFC 6761](https://www.rfc-editor.org/rfc/rfc6761), modern browsers resolve `*.localhost` to `127.0.0.1` automatically — no DNS server or `/etc/hosts` modification needed.

2. **Reverse proxy**: noport listens on a single port and routes requests based on the `Host` header subdomain to the appropriate local port.

3. **Port detection**: The runner scans child process stdout/stderr for common patterns like `Listening on port 3000` or `http://localhost:3000` to auto-detect ports.

4. **WebSocket support**: Go's `httputil.ReverseProxy` handles HTTP upgrades (including WebSocket) natively.

## Architecture

```
Browser → myapp.localhost:80
              ↓
         [noport Proxy]
              ↓ Host header: myapp.localhost
         [Registry Lookup] → myapp → port 3000
              ↓
         [Reverse Proxy] → 127.0.0.1:3000
              ↓
         [Your App]
```

## Data Files

All data is stored in `~/.noport/`:

| File | Purpose |
|------|---------|
| `routes.json` | Registered routes |
| `noport.pid` | Daemon PID file |
| `noport.log` | Daemon log output |
| `ca/ca.pem` | CA certificate |
| `ca/ca-key.pem` | CA private key |

## Development

```bash
# Run tests
make test

# Build
make build

# Install
make install
```

## License

MIT
