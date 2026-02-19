# LuckHack

SSH terminal statistics challenge for Swiss university students. Solve tasks, earn points, win CHF 1500/semester scholarship.

## Quick Start

```bash
# Connect (once deployed)
ssh luckhack.ch

# Local dev
cd ssh-server && go run ./cmd/server    # SSH on localhost:2222
cd landing && npm run dev               # Landing on localhost:3000

# Full stack
docker compose up -d --build
```

## How It Works

1. Player visits luckhack.ch, sees an encoded message: `"ffu yhpxunpx.pu"`
2. Curious explorers find clues (HTML source, HTTP headers, robots.txt) that reveal the SSH entry
3. Decode → `ssh luckhack.ch`
4. Connect, choose a username, enter the arena
5. Solve statistics tasks, compete on leaderboard

## Architecture

| Service | Stack | Port |
|---|---|---|
| Landing | Next.js, single HTML file | 3000 (internal) |
| SSH Game | Go, Charm/wish/bubbletea | 22 → 2222 |
| Proxy | Caddy (auto TLS) | 80, 443 |
| DB | PostgreSQL 16 | 5432 (internal) |

## Project Structure

```
landing/                 Next.js landing page
ssh-server/              Go SSH game server
  cmd/server/            Entry point, auth, TUI
  pkg/teams/             Team registry
  pkg/storage/           Postgres + JSON storage
  pkg/game/              Game engine
  pkg/commands/          Command handlers
  pkg/scoring/           Score engine
caddy/                   Caddyfile
docker-compose.yml       All services
deploy/                  VPS deploy hook
```

## Deployment

`git push origin main` pushes to GitHub + VPS bare repo. Post-receive hook checks out code and runs `docker compose up -d --build`.

VPS: Infomaniak 83.228.216.13, admin SSH on port 2200.

## Core Concept Docs

- `LUCKHACK_IDEA_SHEET.md`: 2 page overview
- `LUCKHACK_EVENT_ARC_TOKENS_OPEN_ARENA.md`: event arc, tokens, auctions/bounties/duels
- `LUCKHACK_INTERFACE_SSH_TERMINAL.md`: SSH-only interface spec
- `LUCKHACK_FINANCIAL_MODEL.md`: financial model
- `LUCKHACK_CHALLENGE_01..05`: challenge briefs
