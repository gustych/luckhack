# Repository Guidelines

## Project Structure

- `CLAUDE.md`: project context, current state, key files reference
- `README.md`: overview and quick start
- `landing/`: Next.js landing page (SSR wrapper around single HTML file)
- `ssh-server/`: Go SSH game server (Charm stack)
- `caddy/`: reverse proxy config with puzzle headers
- `docker-compose.yml`: full stack orchestration
- `deploy/`: VPS bare repo + post-receive hook
- `LUCKHACK_*.md`: concept/spec docs (challenges, financials, event arc)

## Build & Dev

```bash
cd ssh-server && go build ./cmd/server/   # verify Go compiles
cd landing && npm run dev                  # landing dev server
docker compose up -d --build               # full stack
```

## Coding Style

- Go: standard library style, Charm conventions for TUI
- HTML: single-file landing with inline CSS/JS, i18n via JS dict
- Terminology: AT (access tokens), MT (merit tokens), ForecastScore, GameScore
- Commit messages: short, imperative

## Key Conventions

- SSH auth: all connections accepted, unknown users become guests
- Storage: Postgres primary, JSON file fallback (no DB_URL)
- Game constants in `ssh-server/configs/game_rules.json`
- Landing i18n: DE default, EN toggle, keys in JS `i18n` object
- Puzzle clues scattered across: HTML comment, HTTP headers, robots.txt, og:description

## Security

- No secrets in git (.ssh/ is gitignored)
- Team IDs cryptographically generated
- Rate limiting on gameplay commands
- Input validation + security logging
