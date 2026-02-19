# LuckHack SSH Server

SSH terminal game server using [Charm](https://charm.sh) libraries (wish, bubbletea, lipgloss).

## Auth Flow

Any user can connect. No registration required.

```bash
ssh luckhack.ch                     # Production (port 22)
ssh localhost -p 2222               # Local dev
```

- Unknown users: ephemeral guest created, username creation TUI shown
- Known team ID as username: direct login (token check if set)
- SSH public key: matched against registered keys

## Quick Start

```bash
# Run locally
go run ./cmd/server

# With Docker
docker build -t luckhack-ssh .
docker run -p 2222:2222 luckhack-ssh

# With Postgres (optional, falls back to JSON)
DB_URL=postgres://luckhack:luckhack@localhost:5432/luckhack?sslmode=disable \
DB_AUTO_MIGRATE=true go run ./cmd/server
```

## TUI Controls

### Navigation (Esc to enter nav mode)
`a` arena | `f` forecast | `m` market | `b` bounties | `d` duels | `l` leaderboard | `g` logs | `?` help | `:` command mode | `q` quit

### Commands
```
forecast submit --protocol DriftSwap --ev 180 --sd 95
market bid --item OracleQuerySlot --bid 18
act --protocol DriftSwap --action swap --amount 10
team info | team add-key <key>
session info | session list
wallet bind <addr> | wallet verify
ledger info | ledger export
glossary <term>
```

## Architecture

```
cmd/server/         Main entry, auth, TUI model + all views
pkg/teams/          Team registry: Register, GetByID, Rename, NameExists
pkg/storage/        Repository interfaces + Postgres (pg.go)
pkg/sessions/       Session management with timeout
pkg/game/           Game engine (protocols, epochs, state)
pkg/commands/       Command handlers (forecast, market, act, etc.)
pkg/scoring/        ForecastScore + GameScore calculation
pkg/ledger/         AT/MT token ledger
pkg/wallets/        Wallet binding + payment verification
pkg/validation/     Rate limiting, input validation
pkg/fuzzy/          Fuzzy command matching
pkg/ui/             UI helpers, onboarding steps
pkg/epoch/          Epoch phases + settlement
pkg/db/             Postgres schema + migrations
```

## Database

Set `DB_URL` for Postgres. Without it, JSON files used as fallback.

```bash
make db-ready       # readiness probe
make migrate        # apply schema.sql
```

Set `DB_AUTO_MIGRATE=true` for automatic migration on startup.

## Troubleshooting

```bash
# Check logs
docker compose logs ssh-game --tail 30

# List teams in DB
docker compose exec postgres psql -U luckhack -d luckhack -c "SELECT id, name, status FROM teams;"

# Full DB reset (destroys all data)
docker compose down && docker volume rm luckhack_postgres_data && docker compose up -d
```
