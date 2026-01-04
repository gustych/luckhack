# LuckHack SSH Server

SSH-based terminal UI for the LuckHack statistics tournament.

## Features

- SSH server using [Charm](https://charm.sh) libraries (wish, bubbletea, lipgloss)
- Interactive TUI with multiple views (arena, forecast, market, leaderboard)
- **Secure team registration and SSH key authentication**
- Team management commands (view info, add keys, list keys)
- Keyboard navigation and command autocomplete

## Quick Start

### 1. Register Your Team

Before connecting, you must register your team:

```bash
cd ssh-server
go run cmd/register/main.go
```

Follow the prompts to enter:
- Team name
- Email
- SSH public key (from `~/.ssh/id_ed25519.pub` or similar)

You'll receive a Team ID. Keep this safe!

### 2. Start the Server

#### With Go installed:

```bash
go run ./cmd/server
```

#### With Docker:

```bash
docker build -t luckhack-ssh .
docker run -p 2222:2222 -v $(pwd)/teams.json:/app/teams.json luckhack-ssh
```

### Optional: Use Postgres instead of JSON

1) Create a database and set `DB_URL` (or `DATABASE_URL`) with permissions to create tables.  
2) Run migrations:
```bash
cd ssh-server
make migrate
```
This applies `pkg/db/schema.sql` (teams, sessions, wallets, ledger, bounties, duels, protocol_outcomes).  
3) Start the server with `DB_URL` set; registries will use Postgres automatically.

### 3. Connect via SSH

```bash
ssh -p 2222 localhost
# or with any username:
ssh -p 2222 yourteam@localhost
```

**Note**: Only registered SSH keys can connect. See [TEAM_REGISTRATION.md](TEAM_REGISTRATION.md) for details.

## TUI Controls

### Navigation Mode (press Esc to enter)
- `a` - Arena (protocols and budget)
- `f` - Forecast checkpoint
- `m` - Market (auction house)
- `b` - Bounties
- `d` - Duels
- `l` - Leaderboard
- `g` - Logs
- `?` - Help
- `:` - Enter command mode
- `q` - Quit

### Command Mode (press : to enter)
- `forecast submit --protocol <name> --ev <int> --sd <int>`
- `market bid --item <name> --bid <int>`
- `act --protocol <name> --action <type> --amount <int>`
- `team info` - View your team information
- `team list-keys` - List registered SSH keys
- `team add-key <key>` - Add a new SSH key to your team
- `status` - Show current game status
- `clear` - Clear logs
- `help` - Show help

## Architecture

```
ssh-server/
├── cmd/
│   ├── server/          # SSH server entry point
│   │   └── main.go
│   └── register/        # Team registration CLI
│       └── main.go
├── pkg/
│   └── teams/           # Team registry and authentication
│       └── teams.go
├── Dockerfile
├── go.mod
├── teams.json           # Team data storage (created on first registration)
├── README.md
└── TEAM_REGISTRATION.md # Detailed registration guide
```

## Security Features

### Team Authentication
- SSH public key validation against registered teams
- Team status verification (active/suspended/banned)
- Multiple SSH keys per team support
- Comprehensive authentication logging

### Data Protection
- Team data stored in JSON format with 0600 permissions
- No plaintext passwords (SSH key-based only)
- Team IDs generated cryptographically

### Access Control
- Rejected connections for unregistered keys
- Suspended/banned team enforcement
- Per-team key management

## Testing

Run the test suite:
```bash
./test_registration.sh
```

This will:
1. Register test teams
2. Verify teams.json creation
3. Test duplicate key rejection
4. Validate team data structure

### Database health check and migrations

Set `DB_URL` (or `DATABASE_URL`) and run:
```bash
cd ssh-server
make db-ready      # psql SELECT 1 probe
make migrate       # apply pkg/db/schema.sql
```
Use `make db-auto-migrate` to run the probe and migrations together.

Runtime auto-migrate (optional): set `DB_AUTO_MIGRATE=true` alongside `DB_URL` and the server will run a readiness probe plus the embedded schema before starting.

## Next Steps

1. ✅ ~~Add proper key authentication against registered teams~~
2. Add database backend for game state (replace JSON)
3. Implement protocol simulators
4. Add scoring engine
5. Add real-time updates via pub/sub
6. Web-based team registration interface
