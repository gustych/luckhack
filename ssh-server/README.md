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
# Quick start (no password, no registration):
ssh alfred.escher@demo.luckhack.ch -p 2222

# Ephemeral demo session (auto-registers a throwaway team):
ssh demo@demo.luckhack.ch -p 2222

# Registered team (SSH key auth):
ssh -p 2222 yourteam@localhost
```

**Note**: `alfred.escher` and `demo` accept any password (or empty). Registered teams use SSH key auth. See [TEAM_REGISTRATION.md](TEAM_REGISTRATION.md) for details.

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
│   ├── teams/           # Team registry and authentication
│   ├── sessions/        # Session management with timeout
│   ├── wallets/         # Wallet binding and payment verification
│   ├── ledger/          # AT/MT token ledger
│   ├── validation/      # Input validation and rate limiting
│   ├── glossary/        # Dual-audience term definitions (Plain/Technical/Analogy)
│   ├── fuzzy/           # Fuzzy command matching
│   ├── ui/              # UI helpers (feedback, indicators, display modes)
│   ├── scoring/         # ForecastScore and GameScore calculation
│   ├── protocols/       # Protocol simulators (stub)
│   ├── auction/         # Sealed-bid uniform-price auctions
│   ├── bounty/          # Auto-verified bounty tasks
│   ├── duel/            # FIFO matchmaking duels
│   ├── payments/        # ETH payment monitoring (stub)
│   ├── storage/         # Repository interfaces
│   └── db/              # Postgres schema and migrations
├── Dockerfile
├── go.mod
├── teams.json           # Team data storage (JSON fallback)
├── README.md
└── TEAM_REGISTRATION.md # Detailed registration guide
```

## Security Features

### Team Authentication
- SSH public key validation against registered teams
- Password auth for seeded users (`alfred.escher`, `play`) and ephemeral `demo` logins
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

## Display Modes

The UI supports two display modes for different audiences:

### Simple Mode (default)
- Plain English explanations
- Visual confidence bars: `[████████░░] CONFIDENT`
- Risk indicators: `● MEDIUM RISK - Some concentration or bold bets`
- Contextual feedback: "You're ranked #3 (top quarter)"

### Expert Mode
- Full technical details and formulas
- Stats in feedback: `EV=185.0 SD=12.0 | Log-score sensitivity: 0.08`
- Raw numbers alongside visual indicators

Toggle with: `mode simple` or `mode expert` (or press `E`)

## Glossary

30+ terms with dual-layer explanations:
- **Plain**: "How good your prediction was. Higher = you nailed it."
- **Technical**: "Log-likelihood score: ln(φ((actual-EV)/SD))..."
- **Analogy**: "Like darts: hitting bullseye with confidence scores more."

Access via: `glossary`, `glossary <term>`, or `glossary search <query>`

## Troubleshooting

### "Permission denied" when connecting

If `ssh alfred.escher@demo.luckhack.ch -p 2222` or `ssh demo@demo.luckhack.ch -p 2222` fails with "Permission denied", check the server logs:

```bash
docker compose logs ssh-game --tail 30
```

**Common issues and fixes:**

#### 1. Missing `login_token` column

Error: `column "login_token" of relation "teams" does not exist`

Fix:
```bash
docker compose exec postgres psql -U luckhack -d luckhack -c "ALTER TABLE teams ADD COLUMN IF NOT EXISTS login_token TEXT DEFAULT '';"
docker compose restart ssh-game
```

#### 2. Duplicate SSH key constraint violation

Error: `duplicate key value violates unique constraint "team_ssh_keys_fingerprint_key"`

This happens when orphaned SSH keys exist in the database. Fix:
```bash
# Remove orphaned keys (keys with no associated team)
docker compose exec postgres psql -U luckhack -d luckhack -c "DELETE FROM team_ssh_keys WHERE team_id NOT IN (SELECT id FROM teams);"

# Remove empty public key entries
docker compose exec postgres psql -U luckhack -d luckhack -c "DELETE FROM team_ssh_keys WHERE public_key = '';"
```

#### 3. Seeded users not found

Check if seeded users exist:
```bash
docker compose exec postgres psql -U luckhack -d luckhack -c "SELECT id, name, login_token FROM teams WHERE id IN ('play', 'alfred.escher') OR name LIKE 'Demo%';"
```

If missing, restart the ssh-game container (it seeds `play` and `alfred.escher` on startup):
```bash
docker compose restart ssh-game
```

#### 4. Full database reset (nuclear option)

If nothing works, reset the database completely:
```bash
docker compose down
docker volume rm luckhack_postgres_data
docker compose up -d
```

**Warning:** This deletes all teams, sessions, and game data.

### Checking database state

Useful queries for debugging:
```bash
# List all teams
docker compose exec postgres psql -U luckhack -d luckhack -c "SELECT id, name, status, login_token FROM teams;"

# List SSH keys
docker compose exec postgres psql -U luckhack -d luckhack -c "SELECT team_id, fingerprint, added_at FROM team_ssh_keys;"

# Check for orphaned data
docker compose exec postgres psql -U luckhack -d luckhack -c "SELECT * FROM team_ssh_keys WHERE team_id NOT IN (SELECT id FROM teams);"
```

## Next Steps

1. ✅ ~~Add proper key authentication against registered teams~~
2. ✅ ~~Add database backend (Postgres with JSON fallback)~~
3. ✅ ~~Add session management with timeout~~
4. ✅ ~~Add wallet binding and payment verification~~
5. ✅ ~~Add glossary with dual-audience explanations~~
6. ✅ ~~Add display mode toggle (Simple/Expert)~~
7. Implement epoch settlement logic
8. Integrate scoring engine with settlement
9. Add real protocol state (depth, spread, utilization)
10. Add AI agent integration (paid feature)

See [featureupgrade5.md](../featureupgrade5.md) for the full roadmap.
