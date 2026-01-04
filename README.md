# LuckHack (v1) — Files & Entry Points

## Quick preview (clickable HTML)

- Start here: `luckhack_ui_index.html`
- Landing (explains the game): `luckhack_landing.html`
- SSH TUI mock (v2): `luckhack_ui_terminal_v2.html`

## Core concept docs

- 2‑page idea sheet: `LUCKHACK_IDEA_SHEET.md`
- Event arc + tokens + auctions/bounties/duels: `LUCKHACK_EVENT_ARC_TOKENS_OPEN_ARENA.md`
- SSH-only interface spec: `LUCKHACK_INTERFACE_SSH_TERMINAL.md`
- Financial model (200 participants, $50k prize target): `LUCKHACK_FINANCIAL_MODEL.md`
- TUI design notes: `LUCKHACK_TUI_DESIGN.md`

## Challenges (theme-separated)

- `LUCKHACK_CHALLENGE_01_BLACKBOX_LEAGUE.md`
- `LUCKHACK_CHALLENGE_02_RULE_DETECTIVE.md`
- `LUCKHACK_CHALLENGE_03_AGENT_ARENA.md`
- `LUCKHACK_CHALLENGE_04_HISTORICAL_FORENSICS.md`
- `LUCKHACK_CHALLENGE_05_MECHANISM_FOUNDRY.md`

## Notes

- Real gameplay is intended to be **SSH-only** (terminal shop style). The HTML files are for sharing/marketing and for aligning on UI/UX.
- Visceral stakes are implemented conceptually as:
  - **fixed per-epoch reward pools** (teams compete for share), and
  - a live “**if ended now**” payout meter derived from the prize ladder.
- Server architecture (ssh-server):
  - Game balance is configurable via `ssh-server/configs/game_rules.json` (protocol pools/EV/SD, start balances, gas base).
  - Gameplay logic lives in `pkg/game` (pure engine) and `pkg/commands` (command handlers); TUI is view-only.
  - Hydration replays stored protocol outcomes and actions per team so sessions survive restarts when backed by storage.
