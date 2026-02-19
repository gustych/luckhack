# CLAUDE.md

## Project Overview

LuckHack: SSH terminal statistics challenge for Swiss university students. Players solve stats/data tasks to win CHF 1500/semester scholarship.

## Architecture

```
luckhack/
├── landing/            Next.js landing page (serves luckhack_landing.html)
│   ├── pages/index.tsx   SSR wrapper, extracts CSS/body/script from HTML
│   ├── luckhack_landing.html  Single-file landing (styles + markup + JS)
│   ├── next.config.js    Custom headers (X-Hint, X-Clue)
│   └── public/robots.txt Puzzle clue for explorers
├── ssh-server/         Go SSH game server (Charm/wish/bubbletea)
│   ├── cmd/server/       Main entry, auth, TUI model + views
│   ├── pkg/teams/        Team registry (JSON fallback + Postgres)
│   ├── pkg/storage/      Repository interfaces + Postgres impl
│   ├── pkg/sessions/     Session management
│   ├── pkg/game/         Game engine (protocols, epochs)
│   ├── pkg/commands/     Command handlers
│   ├── pkg/scoring/      Score calculation
│   └── schema.sql        DB schema
├── caddy/              Caddyfile reverse proxy config
├── tui/                Web TUI mirror (broken Dockerfile)
├── docker-compose.yml  All services
└── deploy/             VPS bare repo + post-receive hook
```

## VPS (Infomaniak)

- IP: 83.228.216.13
- SSH admin: `ssh -p 2200 ubuntu@83.228.216.13`
- System sshd on port 2200 (moved from 22 for game SSH)
- Game SSH: port 22 → container 2222
- Domains: luckhack.ch, demo.luckhack.ch (Caddy handles TLS)
- Deploy: `git push origin main` triggers post-receive hook on VPS

## Current State (2026-02-19)

### Just Completed
- Ready Player One puzzle redesign: landing page no longer reveals the SSH command
- Terminal box shows only `"ffu yhpxunpx.pu"` attributed to `A.E., 1882`
- Scattered clues: HTML source comment, HTTP headers, robots.txt, og:description
- SSH server accepts all connections (any user, any/empty password)
- Unknown users get ephemeral guest + username creation TUI screen
- Caddy config: luckhack.ch domain + X-Hint/X-Clue headers
- Docker port mapping changed: 22:2222

### Blocked / Needs Attention
- **VPS port 22 not yet working for game SSH**: system sshd moved to 2200, but Docker containers need restart to claim port 22. Need to SSH into VPS (`ssh -p 2200 ubuntu@83.228.216.13`) and run `cd /opt/luckhack && docker compose up -d --build`
- **VPS firewall**: port 2200 was opened via ufw but connectivity was flaky during session. Verify with `ssh -p 2200 ubuntu@83.228.216.13`
- **tui service**: Dockerfile missing, build fails (pre-existing)

### Not Yet Started (next tasks)
- Leaderboard subpage on landing
- Arena spectator subpage on landing
- DNS A record for luckhack.ch → 83.228.216.13 (may already exist)

## Dev Commands

```bash
# Local SSH server
cd ssh-server && go run ./cmd/server

# Local landing
cd landing && npm run dev    # port 3000

# Full stack
docker compose up -d --build

# Deploy (pushes to GitHub + VPS)
git push origin main

# Build check
cd ssh-server && go build ./cmd/server/
```

## Auth Flow (current)

1. `ssh luckhack.ch` → client sends local username, any/empty password
2. Server checks if username matches existing team ID
3. Known team with token: verify token matches password
4. Known team without token: allow
5. Unknown user: create ephemeral guest, flag `needs_username=true`
6. TUI shows username creation screen (3-32 chars, alphanumeric + underscores, unique)
7. After username set, welcome screen → game

## Key Files for Common Tasks

| Task | Files |
|---|---|
| Landing page content/i18n | `landing/luckhack_landing.html` |
| Landing Next.js wrapper | `landing/pages/index.tsx`, `landing/next.config.js` |
| SSH auth logic | `ssh-server/cmd/server/main.go` (WithPasswordAuth, ~line 365) |
| TUI views | `ssh-server/cmd/server/main.go` (renderWelcome, renderUsernameCreation, renderArena, etc.) |
| Team storage | `ssh-server/pkg/teams/teams.go`, `ssh-server/pkg/storage/pg.go` |
| Reverse proxy + headers | `caddy/Caddyfile` |
| Port mapping | `docker-compose.yml` |
| Puzzle clues | robots.txt, Caddyfile headers, HTML comment, og:description |
