# Repository Guidelines

## Project Structure & Module Organization

- `README.md`: entry points and what to open first.
- `LUCKHACK_*.md`: core concept/spec docs (event arc, interface, financials, challenge briefs).
- `luckhack_landing.html`: sponsor/participant landing page with clickable “generated screen” concepts.
- `luckhack_ui_*.html`: static UI mocks (treat `luckhack_ui_terminal_v2.html` as the canonical TUI reference).
- `.ssh/`: local-only SSH keys (ignored). Do not add secrets to git.

This repository is intentionally **docs + static HTML only** (no backend/simulator code yet).

## Build, Test, and Development Commands

There is no build step. To preview HTML reliably, serve it locally:

- `python3 -m http.server 8000` (from repo root)
- Open `http://localhost:8000/luckhack_ui_index.html`

## Coding Style & Naming Conventions

- Keep HTML self-contained: no CDN fonts/scripts, no network calls.
- Terminology: prefer **“reward distribution”**; mention “token airdrops” only as an example when necessary.
- Preserve game constants when editing copy/specs:
  - tokens: `AT` (access) vs `MT` (merit)
  - tie-breaker: `ForecastScore → Cost → MT remaining`
- Naming:
  - docs: `LUCKHACK_SOMETHING.md`
  - UI mocks: `luckhack_ui_*.html`

## Testing Guidelines

No automated tests. When changing UI mocks, manually verify:
- `luckhack_landing.html` navigation + command bar interactions
- `luckhack_ui_terminal_v2.html` hotkeys/views and that `act --protocol ...` updates share/leaderboard/payout

## Commit & Pull Request Guidelines

- Commits: short, imperative messages (e.g., “Update landing terminology”, “Fix TUI payout meter”).
- PRs: include a 3–5 bullet summary, list touched files, and screenshots for HTML/CSS changes.
- Keep changes scoped to this repo (avoid editing unrelated parent directories).

## Security & Configuration Tips

- Never commit private keys, API tokens, or “cash-out” language.
- Keep token wording sponsor-safe: in-game chips, rank-based fiat prizes, no fixed redemption.

