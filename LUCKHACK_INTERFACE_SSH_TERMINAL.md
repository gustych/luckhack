# LuckHack Interface Concept — SSH Terminal UI (terminal.shop‑style) + AI Assist

## Summary

LuckHack can be run **entirely as a terminal experience over SSH**: teams connect to a host (like `ssh terminal.shop`), and the server drops them into a **locked-down interactive terminal app**. There is no web GUI required for players.

All gameplay interaction happens through this terminal, and every command produces an **append-only audit log** that becomes the source of truth for scoring and dispute resolution.

## What users experience

- **Access via SSH:** `ssh play@arena.luckhack.example`
- **Terminal UI (TUI):** **full-screen interface (primary)** with a persistent command bar (“prompt-second”) and views like:
  - `arena` (protocol map), `forecast`, `market` (auctions), `bounties`, `duels`, `leaderboard`, `logs`, `help`
- **Prompt-only fallback (optional):** a simpler `>` prompt mode for accessibility, copy/paste workflows, or low-bandwidth terminals.
- **Command execution (the only write interface):** submit forecasts, place bids, buy hints, queue duels, and execute sandbox actions.
- **Audit log:** every command is logged with timestamps, parameters, results, and hashes; teams can export their own logs.
- **AI assist (optional):** type intent and get a proposed command plan; **nothing executes without explicit approval**.

## Interaction model (TUI-first, prompt-second)

### Layout (full-screen TUI)

- **Top status bar:** epoch/phase timer, budgets, AT/MT balances, tie-breakers.
- **Stakes indicators (recommended):** per-protocol pool/share hints and a live “if ended now” payout estimate from the published prize split.
- **Left navigation:** hotkeys to switch views (`arena`, `forecast`, `market`, …).
- **Main pane:** current view content (protocols, auctions, bounties, leaderboard, etc.).
- **Right pane (optional):** help/context, “last receipts”, or live public feed.
- **Bottom command bar (prompt-second):** type commands from anywhere without leaving the view.

### Keybindings (example)

- `?` help, `Tab` autocomplete, `Ctrl+R` history search
- `a` arena, `f` forecast, `m` market, `b` bounties, `d` duels, `l` leaderboard, `g` logs
- `:` focus command bar, `Esc` blur
- `Ctrl+P` toggle prompt-only mode (fallback)

### Prompt-second behavior (the important part)

- The UI is always navigable and informative without typing.
- When you want to act, you hit `:` (or just start typing) and run a command.
- Every command yields a receipt and is appended to your log immediately.

## Why this design is useful

- **Very “CTF”:** the terminal is the game.
- **Serious stats:** forecasting checkpoints and uncertainty are first-class and auto-scored.
- **Security:** SSH + forced-command isolation keeps the surface small.
- **Reproducibility:** event-sourced logs enable deterministic replays and audits.

## Access & isolation (how to run it safely)

Run `sshd` so users cannot get a shell:

- `ForceCommand /usr/local/bin/luckhack-tui`
- Disable risky SSH features:
  - `AllowTcpForwarding no`
  - `PermitTunnel no`
  - `X11Forwarding no`
  - `PermitUserEnvironment no`
- Optional: use a dedicated unprivileged user and a locked filesystem/container.

## Identity model (one team = one identity)

You have two practical options; pick one:

1) **SSH-key identity (simplest):** the team’s SSH public key *is* the team identity.  
   - Pro: clean UX, no wallets required.  
   - Con: departs from “one wallet per team” framing.

2) **Wallet-bound SSH (recommended for LuckHack):**
   - Team registers a wallet address once.
   - On first SSH login, the server prints a nonce; the team signs it with their wallet and pastes the signature to bind the SSH key to the wallet/team.
   - After binding, the SSH key authenticates future sessions.

Either way: one identity, strict caps/budgets server-side.

## Command protocol (server is authoritative)

Even if the UI looks like a shell, it should be a controlled command runner:

- Each command is validated against a schema (no arbitrary execution).
- Server enforces:
  - epoch phase (forecast vs action vs settlement)
  - budgets (gas/tx, oracle slots, duel caps)
  - token rules (AT vs MT; MT-only for competitive capabilities)
  - rate limits (anti-spam)
- Every accepted command returns a receipt: `command_id`, `result`, and a log hash.

## Logging (auditable without leaking strategies)

- **Private team log:** full payloads + AI prompts + command receipts.
- **Public feed (optional):** sanitized events (“Team X placed a bid”, “Team Y score +140”) without revealing exact parameters until after freeze.

Provide:
- `logs tail`
- `logs export --format json` (prints or streams)

## AI assist: “suggest → review → approve”

Expose AI inside the terminal (no web):

- `ai suggest "intent..."` → returns a proposed command batch
- `ai show <plan_id>` → shows exact commands
- `ai approve <plan_id>` → executes in order (still subject to server validation)

Fairness knobs:
- same AI credit allowance per team, or
- sponsor-funded shared pool, or
- BYO (but this changes the competitive landscape).

## Example SSH session (illustrative)

```
$ ssh play@arena.luckhack.example
LuckHack Arena • epoch 3/6 • phase=FORECAST • tie_breakers=forecast_score,cost,mt_remaining

[TUI opens: arena view + bottom command bar]

: forecast submit --protocol DriftSwap --ev 180 --sd 95
ok id=cmd_4f12c8a1 hash=8c2e11d4

: market bid --item OracleQuerySlot --bid 18
ok id=cmd_0ab1d09c hash=af72a003

: ai suggest "be conservative on forecasts and focus on retention"
plan id=plan_91c0 (3 commands) — run `ai approve plan_91c0` to execute
```

## How this fits LuckHack tokens and tie-breakers

- Entry fee buys **Access Tokens (AT)** for entry/skip only.
- **Merit Tokens (MT)** are earned via qualifiers/bounties/duels and are spent on information/capabilities.
- MT does **not** add to score; final tie-breaker uses **MT remaining at freeze** (after ForecastScore and Cost).
