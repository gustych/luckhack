# LuckHack SSH Server

SSH-based terminal UI for the LuckHack statistics tournament.

## Features

- SSH server using [Charm](https://charm.sh) libraries (wish, bubbletea, lipgloss)
- Interactive TUI with multiple views (arena, forecast, market, leaderboard)
- Public key authentication (prototype accepts all keys)
- Keyboard navigation

## Running Locally

### With Go installed:

```bash
cd ssh-server
go mod tidy
go run ./cmd/server
```

### With Docker:

```bash
docker build -t luckhack-ssh .
docker run -p 2222:2222 luckhack-ssh
```

## Connecting

```bash
ssh -p 2222 localhost
# or with any username:
ssh -p 2222 yourteam@localhost
```

## TUI Controls

- `o` - Overview
- `a` - Arena (protocols and budget)
- `f` - Forecast checkpoint
- `m` - Market (auction house)
- `l` - Leaderboard
- `q` - Quit

## Architecture

```
ssh-server/
├── cmd/
│   └── server/
│       └── main.go      # SSH server entry point
├── internal/
│   ├── tui/             # Terminal UI components (future)
│   └── game/            # Game logic (future)
├── Dockerfile
├── go.mod
└── README.md
```

## Next Steps

1. Implement command parser for game actions
2. Add database backend for game state
3. Implement protocol simulators
4. Add proper key authentication against registered teams
5. Add scoring engine
6. Add real-time updates via pub/sub
