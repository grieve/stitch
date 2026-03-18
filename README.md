# stitch

A TUI dashboard for Docker Compose. View logs from each service in separate panels instead of interleaved chaos.

## Features

- **Per-service log panels** — Each service gets its own scrollable log view
- **Tabbed or tiled layout** — Switch between viewing one service at a time or all at once
- **Service control** — Restart, stop, or start services with keyboard shortcuts
- **Auto-detection** — Works with Docker Compose, docker-compose (v1), Podman Compose
- **Zero config** — Just run `stitch` in a directory with a compose file

## Installation

```bash
go install github.com/grieve/stitch@latest
```

Or build from source:

```bash
git clone https://github.com/grieve/stitch
cd stitch
make install
```

## Usage

```bash
# Run in a directory with docker-compose.yml / compose.yaml
stitch

# Specify a compose file
stitch -f docker-compose.dev.yml

# Adjust log buffer size (default: 10000 lines per service)
stitch -buffer 50000
```

## Keyboard Shortcuts

### Navigation

| Key | Action |
|-----|--------|
| `Tab` / `l` / `→` | Next service |
| `Shift+Tab` / `h` / `←` | Previous service |
| `1-9` | Jump to service N |
| `t` | Toggle tabbed/tiled layout |

### Scrolling

| Key | Action |
|-----|--------|
| `j` / `↓` | Scroll down |
| `k` / `↑` | Scroll up |
| `g` | Jump to top (oldest) |
| `G` | Jump to bottom (newest, auto-follow) |

### Service Control

| Key | Action |
|-----|--------|
| `r` | Restart focused service |
| `R` | Restart all services |
| `s` | Stop focused service |
| `S` | Stop all services |
| `u` | Start focused service |
| `U` | Start all services |

### General

| Key | Action |
|-----|--------|
| `?` | Toggle help |
| `q` / `Ctrl+C` | Quit (runs `compose down`) |

## Compose Command Detection

stitch automatically detects the available compose command in this order:

1. `docker compose` (Docker Compose v2 plugin)
2. `docker-compose` (Docker Compose v1 standalone)
3. `podman compose` (Podman Compose plugin)
4. `podman-compose` (podman-compose standalone)

Override with the `STITCH_COMPOSE_CMD` environment variable:

```bash
STITCH_COMPOSE_CMD="podman-compose" stitch
```

## Requirements

- Go 1.21+ (for building)
- Docker with Compose, or Podman with podman-compose
- A terminal that supports ANSI escape codes

## License

MIT
