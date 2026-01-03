# LuckHack SSH TUI — Design Notes (inspired by eDEX‑UI, trimmed for the game)

This document describes a **full-screen SSH TUI** for LuckHack (terminal.shop-style): **TUI-first**, with a persistent **prompt-second** command bar. It uses the repo-root `tui/` folder (eDEX‑UI) as aesthetic inspiration (panelized “sci‑fi” layout), but drops everything that isn’t needed for the LuckHack game loop.

## 1) What we keep from eDEX‑UI (inspiration)

From the repo-root `tui/` (eDEX‑UI), keep the *ideas*:
- **Full-screen, panelized layout** (clear columns + modules).
- **Always-visible status HUD** (state at a glance).
- **Fast keyboard nav** (hotkeys, no mouse).
- **Theming** (one coherent visual language).

We do *not* reuse eDEX‑UI’s Electron/HTML architecture for gameplay; LuckHack is SSH-native.

## 2) What we drop (not needed for LuckHack)

Drop eDEX‑UI features that don’t serve the tournament:
- Terminal emulator tabs, filesystem browser, on-screen keyboard.
- CPU/RAM/process/netstat/geo-globe/system monitors.
- Media player/sound FX, PDF/doc viewer.
- Any “desktop app” assumptions (mouse/touch).

Keep the interface “game-focused” and auditable.

## 3) TUI philosophy: TUI-first, prompt-second

Players should be able to:
- **navigate visually** (read the arena state) without typing,
- then **act via commands** from a persistent command bar.

Key behavior:
- `:` focuses the command bar from anywhere.
- `Esc` blurs it (back to view navigation).
- `Ctrl+P` toggles **prompt-only fallback** for minimal terminals / copy-paste workflows.

## 4) Layout (recommended)

**Top HUD (always visible)**
- Event name, epoch/phase countdown.
- Budgets (gas/tx), tokens (AT/MT), score summary.
- Stakes: per-protocol pool/share summary and an “if ended now” payout estimate (from the published prize split).
- Tie-breakers: `ForecastScore → Cost → MT_remaining`.

**Left column (navigation + quick state)**
- View list with hotkeys:
  - `a` arena, `f` forecast, `m` market, `b` bounties, `d` duels, `l` leaderboard, `g` logs, `?` help
- Compact “modules” (optional):
  - `Auction slots left` (this epoch)
  - `Bounty pool` (this epoch)
  - `Duels remaining` (cap)

**Center column (main view)**
- The current view rendered as a table/list/cards using box-drawing characters.
- A view header that shows the relevant constraints (“FORECAST PHASE: actions locked”).

**Right column (receipts + live feed)**
- Last N receipts (command_id, result, error/warn).
- AI plan preview (if pending).
- Audit log tail (team-private).

**Bottom command bar (prompt-second)**
- Input with history + autocomplete.
- Server prints receipts in the right column and/or below the input.

## 5) Views (what the player sees)

### `arena` (default)
Purpose: choose where to spend budget.
- Protocol list with:
  - your EV estimate and ± uncertainty,
  - cost estimate,
  - epoch pool size + your current share (visceral, zero-sum feel),
  - last points earned,
  - “signal strength” indicator.

### `forecast`
Purpose: force serious stats.
- Shows required forecasts per protocol (missing/submitted).
- Supports:
  - `forecast submit --protocol X --ev 180 --sd 95`
  - optional hypothesis fields (parameter bucket guesses).
- Proper scoring feedback appears after settlement.

### `market`
Purpose: auctions for scarce information.
- Lists auction items (oracle slots, high-signal hints), supply, per-team caps, indicative price.
- Bidding is **MT-only** and always server-validated.

### `bounties`
Purpose: auto-scored side objectives.
- Lists active bounties with payout and “current rank/progress”.
- Claiming is automatic (server pays from fixed pool).

### `duels`
Purpose: PvP moments without MT-transfer abuse.
- Shows duel cap remaining and current queue status.
- Entry MT is burned; rewards come from a fixed pool (no peer-to-peer transfers).

### `leaderboard`
Purpose: make progress legible.
- Shows top teams and your rank with fields:
  - CombinedScore, GameScore, ForecastScore, Cost, MT_remaining.

### `logs`
Purpose: auditability.
- Tail view of command log; export command to stream JSON.

### `help`
Purpose: reduce confusion fast.
- Hotkeys, example commands, phase rules, tie-breakers.

## 6) Commands (minimum surface area)

Keep a small, composable command set:
- `arena.status`
- `forecast submit …`, `forecast status`
- `market list`, `market bid …`
- `bounties list`
- `duels queue …`, `duels status`
- `leaderboard show`
- `logs tail`, `logs export --format json`
- `ai suggest "…"`, `ai show <plan>`, `ai approve <plan>`

Everything else is derived from these primitives.

## 7) Phase rules as UI constraints (avoid mistakes)

The TUI should actively prevent wrong actions:
- In `FORECAST` phase: allow forecast + market (bids) + hints, block `act`.
- In `ACTION` phase: allow `act` + auctions/hints/duels, lock new forecasts.
- In `SETTLE` phase: lock writes; show settlement report + calibration feedback.

## 8) Visual style (SSH-friendly)

Use terminal-native affordances:
- Box drawing for panels and tables.
- Color is helpful but never required (works in monochrome).
- Avoid “too much art”; readability beats flair.

Recommended palette (matches existing LuckHack mocks):
- primary: green/cyan accents
- warnings: yellow
- errors: red

## 9) Prompt-only fallback (minimal terminals)

When toggled (`Ctrl+P`), show:
- one-line status + current view summary,
- `>` prompt only, no panes,
- same command set and receipts.

This should be feature-complete.

## 10) Reference mock

The HTML preview that matches this structure is `luckhack_ui_terminal_v2.html` (for sharing with sponsors/devs). The real event UI should be SSH-native.
