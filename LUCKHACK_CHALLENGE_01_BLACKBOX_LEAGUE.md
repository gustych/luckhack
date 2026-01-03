# LuckHack Challenge 01 — Black‑Box Reward Distribution League

**Theme:** sequential decisions under uncertainty (fun “trading game” + serious stats)  
**Auto-scored:** yes (leaderboard updates each epoch)  
**Player identity:** one team wallet address

## Summary
Teams compete in a sandbox “reward-distribution universe” of 8–10 protocols whose reward rules are hidden or only partially documented. Your job is to **learn what matters** and **allocate a limited budget** (gas/tx + optional capital lock-time) to maximize total points.

This is the “main event” format: it feels like a CTF, but the winning edge is **statistics** (calibration, experiment design, bandits, robustness), not brute-force interaction spam.

**Visceral stakes (recommended):** each protocol has a **fixed points pool per epoch** (like a real reward distribution allocation). Your strategy determines your **share** of those pools, so other teams’ behavior directly changes your outcomes.

## Where it fits in the event
- **Main event (Phase C):** full 24h league with epochs + twist.
- **Qualifier:** run as shorter 60–120 minute “mini-league” episodes that mint Merit Tokens (MT).

## What teams do (the gameplay loop)
Run 4–6 epochs across 24h (e.g., every ~4 hours):
1) **Forecast checkpoint (mandatory):** submit probabilistic forecasts before acting:
   - next-epoch points per protocol (mean + uncertainty), and/or
   - small rule hypotheses (“retention weight is high”, “snapshot window is narrow”).
2) **Action window:** interact with protocols using your fixed budgets.
3) **Settlement:** the system computes points, releases standardized data, and updates the leaderboard.

Optional (fully in-system, auto-scored): an economy layer using Merit Tokens (MT)
- **Auctions:** bid MT for scarce oracle query slots / high-signal hints.
- **Bounties:** auto-verified tasks that mint MT (calibration, discovery, efficiency, twist performance).
- **Duels:** matchmade sealed mini-episodes for extra MT/points (capped; no peer-to-peer token transfers).

Full arc reference (qualifiers → token bank → main event): `LUCKHACK_EVENT_ARC_TOKENS_OPEN_ARENA.md`

## What counts as a submission
- Register one team wallet (signed message at check-in).
- Everything else happens **inside the system**: actions + forecasts are your submission.
- No demos, repos, or write-ups are required to win (but can be optional awards).
- Recommended interface: SSH-only terminal UI (terminal.shop-style), with all actions executed via the terminal and an append-only audit log; see `LUCKHACK_INTERFACE_SSH_TERMINAL.md`.

## Scoring (auto)
**GameScore:** `Points − λ*Cost − ρ*Risk`
- Cost = gas/tx (and optionally capital lock-time).
- Risk = fragility penalty (measured on hidden holdouts + post-twist performance).
- Points are earned as **shares of fixed per-epoch pools** (e.g., pool per protocol per epoch), not as an unbounded counter.

**ForecastScore:** proper scoring rule on checkpoint forecasts (Brier or clipped log score).

**CombinedScore (Grand Prize):** `GameScore + β*ForecastScore`
- Choose a small `β` to keep the game action-forward while forcing statistical honesty.
- MT is not added to score; it only buys in-game capabilities (information/tools/duels) and is a final tie-breaker (higher MT remaining).
- To make stakes legible, the leaderboard UI can show a live “if ended now” payout estimate from the published prize ladder.

**Side wins (auto):**
- Gas Miser (best efficiency)
- Robustness (best on holdouts + post-twist)
- Rule Detective (best hypothesis/parameter accuracy)

## Guardrails (sponsor-safe)
- One wallet per team; no Sybil/multi-wallet strategies.
- Simulator enforces rate limits + cost penalties to prevent spam.
- No exploitation/security testing on live protocols (if optional live lab exists).

## Organizer checklist (v1)
- Deterministic simulator/testnet + public event stream + scoring runner.
- “Rule templates” library (snapshots, retention, diminishing returns, diversity bonuses).
- A twist mechanism (mid-event rule shift / new protocol).
- Baseline bot + starter kit so beginners can play competitively.
