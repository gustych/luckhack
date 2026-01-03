# LuckHack — a CTF‑Style Statistics Hackathon for Reward Distributions

**Format:** online, 24 hours  
**Goal:** turn “reward distribution luck” into measurable expected value using statistics, not hype.

LuckHack is a game. Teams register **one wallet** and “play” inside a sandbox reward-distribution universe (token airdrops are one example). The system **auto-scores** everything; no pitch-deck judging is required.

## Recommended v1: Black‑Box Reward Distribution League (fun + serious stats)

### The game world
- 8–10 sandbox protocols (DEX, lending, bridge, NFT mint, etc.).
- Each protocol has a hidden reward rule: points are allocated from behavior features (activity, retention, diversity, timing, volume, etc.).
- Each protocol also has a **fixed points pool per epoch** (like a real reward distribution allocation) — teams compete for **share**, not “infinite points”.
- Teams only see public docs + emitted events + their own outcomes (plus a limited “oracle query” budget, optional).

### The core loop (epochs)
Run 4–6 epochs (e.g., every ~4 hours):
1) **Forecast checkpoint (mandatory):** before acting, teams submit probabilistic forecasts about:
   - next-epoch points per protocol (mean + uncertainty), and/or
   - a small set of rule parameters (e.g., snapshot window, weight on retention).
2) **Action window:** teams spend their fixed gas/tx budget to interact with protocols.
3) **Settlement + reveal:** the system computes points, releases standardized data, updates the leaderboard, and opens the next epoch.

A mid-event **twist** changes or adds rules so robustness beats overfitting.

### What “hacking it” means here
- Discover signal in noisy feedback.
- Run efficient experiments under a budget (active learning).
- Update beliefs fast and allocate resources like a bandit problem.

## Scoring (auto)

**GameScore:** `Points − λ*Cost − ρ*Risk`  
- Cost = tx count / gas / capital lock-time (if enabled).  
- Risk = fragility penalty (measured on holdouts and post-twist performance).

**ForecastScore:** proper scoring rule on checkpoint forecasts (log score or Brier; clipped).  
- Rewards calibration (honest uncertainty), not just confident guesses.

**CombinedScore (Grand Prize):** `GameScore + β*ForecastScore`  
- Pick a small `β` so play stays fun, but forecasting still matters.

**Other ways to win (all auto-scored):**
- Gas Miser (best efficiency)
- Robustness (best on holdouts + post-twist window)
- Rule Detective (best parameter-guess accuracy)

### Make it feel real (visceral stakes)
- **Shared pools:** the UI shows each protocol’s epoch pool and your current share, so other teams’ behavior is a visible force.
- **Live payout meter:** the leaderboard shows “if the event ended now, your payout would be ~$X” based on a published prize split.

## Real‑world component (still auto-scored)

Instead of waiting for future reward distributions, run a “Historical Reward Distribution Forensics” challenge:
- Use real on-chain snapshots from past reward distributions with withheld ground truth.
- Task: predict eligibility/tiers/amounts and uncertainty.
- Score with the same proper scoring rules.

Optional live research/execution can exist for learning, but is not prize-deciding.

## Rules & guardrails (sponsor-safe)
- One wallet per team (sign a message at check-in).
- No Sybil/multi-wallet strategies.
- No exploitation or adversarial behavior on live protocols; simulator enforces rate limits + cost penalties.

## Organizer checklist
- Simulator with deterministic scoring + logged actions + public leaderboard.
- Standardized event data + baseline agent so beginners can play.
- A small library of “rule templates” + a twist mechanism.
- Interface: SSH-only terminal UI for all gameplay actions, with an append-only audit log and optional AI “suggest → approve”; see `LUCKHACK_INTERFACE_SSH_TERMINAL.md`.

## Open decisions to finalize v1
- Forecast scoring rule: log vs. Brier.
- Budget model: gas-only vs. gas + capital lock-time.
- Number of epochs + twist timing.
- Default ecosystem for optional live lab (EVM L2 recommended).

## Recommended arc: Qualifiers + Token Bank
- Lead-up challenges mint **Merit Tokens (MT)** that teams invest during the main event (info/capabilities), while **Access Tokens (AT)** are purchased for entry/skip only.
- Adds in-game **auctions, bounties, and duels** to create tension without manual judging.
- MT is not part of the main score; it only changes what you can do. Final tie-breaker uses MT remaining.
- Full spec: `LUCKHACK_EVENT_ARC_TOKENS_OPEN_ARENA.md`
