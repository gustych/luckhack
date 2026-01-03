# LuckHack Event Arc — Qualifiers → Token Bank → Open Arena Main Event

This document proposes a progression system where **pre-event challenges mint in-game tokens** that teams can **spend (invest)** during the main event. The goal is to make the “game” fully in-system and auto-scored, while keeping incentives aligned: **playing qualifiers dominates paying to skip**.

**Decisions locked for v1 (per our discussion):**
- Token design: **two balances** (Access Tokens + Merit Tokens)
- Main event: **Open Arena** (no Red/Blue roles)
- Extra game mechanics: **auctions, bounties, duels** (all in-system, auto-scored)
- Merit Tokens: **do not add to final score** (MT only buys capabilities; final tie-breaker uses MT remaining)

## 0) First, a necessary caution (so you don’t accidentally build a legal nightmare)

If participants can **pay money for tokens** and later **cash out those tokens**, you may be building something that looks like gambling and/or a financial product depending on jurisdiction. A safer framing is:

- Tokens are **non-transferable tournament chips** used only inside LuckHack.
- “Cash out” happens as **fixed prize payouts** to winners based on leaderboard rank, not a guaranteed redemption rate.

If you still want direct cash-out of tokens, get jurisdiction-specific legal advice early.

## 1) The cleanest incentive design: two balances, one UI label (“LuckTokens”)

To allow “pay-to-skip” without “pay-to-win”, track two balances per team:

1) **Access Tokens (AT)** — purchased (or included in a ticket)  
   - Purpose: unlock/skip qualifier gates and pay entry fees.  
   - Not counted in prizes; not spendable for competitive advantages.

2) **Merit Tokens (MT)** — earned only by playing (qualifiers + in-game achievements)  
   - Purpose: the only tokens that can be invested in the main event to buy *capabilities* (queries, budget, deployments).  
   - Not counted in the main leaderboard score; used for in-game capabilities and as the final tie-breaker (higher MT remaining at freeze).

In the UI, you can call both “LuckTokens”, but the rules should clearly separate what each balance can do.

This preserves your principle:
- Teams **must buy** something to enter (AT), but
- The best path is to **play** (MT), because MT has the real utility.

### 1.2) Concrete policy (recommended defaults)

- **AT**
  - Comes from: entry fee (ticket) or a sponsor scholarship code.
  - Used for: entry fees, qualifier-gate skipping, cosmetic perks.
  - Not used for: auctions, bounties, duels, or any competitive capability.
  - Transfer: none.

- **MT**
  - Comes from: qualifier performance + in-event bounties (fixed pools).
  - Used for: auctions + buying competitive capabilities + duel entry.
  - Transfer: none (prevents “token laundering” between teams).
  - Cash-out: no fixed redemption; prizes are rank-based (Section 6).
  - Scoring: MT is not score; it only changes what you can do. If scores tie, higher MT remaining breaks the tie (after ForecastScore and Cost).

## 1.1) If you insist on a single token

You can do it, but you need guardrails to avoid “pay-to-win” and regulatory confusion:

- **Cap purchases** (e.g., you can buy at most 10–20% of what a strong qualifier run can earn).
- **No fixed redemption rate** (tokens are tournament chips; prizes are rank-based).
- **Per-epoch spend caps** (so extra tokens don’t linearly translate into more actions).
- **Diminishing returns sinks** (the first oracle query is cheap, later ones get expensive).

Even with these, two-balance accounting is usually simpler to message and safer to run.

## 2) Event arc (24h main event with lead-up challenges)

### Phase A — Qualifiers (run in the days/weeks before)
Run 3–5 auto-scored qualifiers. Each qualifier mints MT according to rank/score.

Recommended qualifier set (fast to understand, strongly “stats”):
- **Historical Forensics** (predict outcomes of past reward distributions; proper scoring) — see `LUCKHACK_CHALLENGE_04_HISTORICAL_FORENSICS.md`
- **Rule Detective** (infer hidden parameters; experiment design) — see `LUCKHACK_CHALLENGE_02_RULE_DETECTIVE.md`
- **Mini Black‑Box League** (short 1–2 hour episodes; exploration/exploitation) — a short form of `LUCKHACK_CHALLENGE_01_BLACKBOX_LEAGUE.md`

Teams can enter the main event by either:
- earning a minimum MT threshold in qualifiers, or
- using AT to “skip” the gate.

**Incentive alignment rule:** skipping gets you access, but **not MT**. MT is the only currency that buys competitive capabilities in the main event.

### Phase B — Token Bank (between qualifiers and main event)
Teams choose what to do with MT:
- **Hold** MT (for later capabilities + final standing)
- **Invest** MT into main-event “capabilities” (see Section 4)
- Optional: convert MT into cosmetic perks or side benefits (never competitive)

### Phase C — Main Event (Open Arena, auto-scored)
The main event is a shared **Open Arena Black‑Box League**:
- Organizers provide 8–10 sandbox protocols with hidden/partial reward rules.
- All teams compete in the same role: **learn the rules + allocate budget** to maximize points.
- The system runs in epochs (forecast checkpoint → action window → settlement).
- Each protocol has a **fixed points pool per epoch** and teams compete for **share** of that pool (makes competition visceral).
- The UI can show a **live payout meter** (“if the event ended now: ~$X”) based on rank and a published prize split.

Teams can spend MT on strictly capped, diminishing-returns capabilities (information and evaluation tools), creating a real “invest vs save” tradeoff.

Main-event spec reference: `LUCKHACK_CHALLENGE_01_BLACKBOX_LEAGUE.md`
Recommended interface: SSH-only terminal UI (terminal.shop-style) where all actions happen in the terminal and every command is logged (append-only audit log); see `LUCKHACK_INTERFACE_SSH_TERMINAL.md`.

## 3) How to make “playing qualifiers > paying to skip”

You don’t need to guarantee ROI; you need to guarantee **dominance of utility**:

- **AT is only for access** (skip gates, entry fees). AT never buys extra power.
- **MT buys power** (but with caps + diminishing returns so it’s not a grindfest).

Then you can safely price AT at a “convenience premium”:
- Example: skipping Qualifier 1 costs `50 AT`, but Qualifier 1 typically yields `0–300 MT` depending on performance.
- A strong team earns far more value by playing; a time-poor team can still enter.

Key constraint: cap AT usage so nobody can brute-force access + repeatedly re-enter.

## 4) Main-event “capabilities” (what MT can buy/invest in)

Capabilities should make the game more interesting without letting whales dominate.

Good capability types (skill-amplifying, capped per epoch; paid in MT):
- **Oracle queries** (limited; priced in MT; per-epoch cap)
- **Extra episode replays** (run sealed evals; helps robustness)
- **Protocol unlocks** (access to one additional protocol for your team)
- **Docs reveal** (buy a small, noisy hint about a protocol rule)
- **Budget smoothing** (carry unused gas budget forward; small cap)

Avoid capability types that turn into linear pay-to-win:
- Unlimited tx/gas
- Unlimited capital
- Anything uncapped that directly increases score

### 4.1) Fixed-price vs auctioned capabilities

To keep the market fun but not chaotic:
- **Fixed price (simple, predictable):** replays, budget smoothing, a small “noisy hint”.
- **Auction (scarce resources):** oracle query slots, high-signal hints, rare protocol unlocks.

## 5) Auctions, bounties, and duels (all in-system, auto-scored)

### 5.1) Auction House (MT only)

Purpose: allocate scarce information/capabilities to teams who value them most, while creating a strategic MT sink.

**What gets auctioned (examples):**
- `OracleQuerySlot` (limited per epoch)
- `HighSignalHint` (limited per epoch; higher quality than fixed-price hints)
- `ProtocolUnlock` (rare; strict cap)

**Simple auction format (recommended):** sealed-bid, uniform-price, with per-team win caps
- Each epoch has a bid window.
- Each team can win at most `1` unit per item per epoch (prevents whales).
- Top `Q` bids win `Q` units; all winners pay the same clearing price (e.g., the `Q`‑th highest bid).

### 5.2) Bounty Board (fixed MT pools)

Purpose: reward good statistical behavior (calibration, discovery, efficiency) without manual judging.

How it works:
- Each epoch publishes a set of bounties with a fixed MT payout.
- Bounties are auto-verified from the game logs/score.
- Rewards are paid from a **fixed per-epoch MT pool** (avoids uncontrolled inflation).

Example bounty types:
- **Calibration bounty:** best forecast score this epoch (proper scoring rule).
- **Discovery bounty:** first correct identification of a rule parameter bucket (commit–reveal optional).
- **Efficiency bounty:** best `Δscore / Δcost` improvement over baseline on a protocol.
- **Twist bounty:** best post-twist performance on the new/changed protocol.

### 5.3) Duels (matchmade, non-transferable MT)

Purpose: add clear team-vs-team moments without introducing Red/Blue roles or enabling MT transfer between teams.

Recommended design:
- Teams enter a duel queue by paying a **duel entry fee** in MT (burned).
- The system **matchmakes** opponents (no direct “pick your friend” challenges).
- Both teams play the same sealed mini-episode (same budgets, same conditions).
- Winner earns **duel points**; a fixed **Duel Pool** of MT is distributed to top duel performers (or per win).

Why this avoids incentive breakage:
- No MT moves directly from Team A to Team B (prevents intentional-loss token transfers).
- Duels have caps (e.g., max duels per team per event) so they don’t dominate the main league.

## 5.4) Token sinks and supply (so MT stays meaningful)

Keep MT meaningful with predictable issuance and sinks:
- **Issuance:** fixed MT pools per qualifier and per epoch bounty/duel pools.
- **Sinks:** auctions + duel entry fees + (optionally) a small “market fee” burn on high-signal items.

## 6) Prize logic (keep it clean)

To stay sponsor-safe, avoid a fixed redemption rate for MT.

Instead:
- Prize pool is fixed in fiat (sponsors + ticket revenue).
- Winners are determined by leaderboard rank (Overall + optional side categories).
- MT is used for in-game investing and is the final tie-breaker (higher MT remaining), but is not part of the leaderboard score and is not directly redeemable.

If you insist on “cash-out” semantics, use **rank-based** conversion:
- Top K teams share prize pool by a published formula (e.g., geometric), not “$X per token”.

## 7) What to decide next (to turn this into a build spec)

1) Do you want qualifiers open to everyone or only paid registrants?
2) Set economics: entry fee → AT amount, skip costs (AT), MT issuance pools (qualifiers/epochs), MT sinks (auction burn, duel fees).
3) Set caps: auction supply per epoch, per-team win caps, bounty pool per epoch, duel pool + duel caps.

## Appendix A — Example numbers (reasonable v1 defaults)

These are starter numbers to make the system concrete; tune after one pilot.

**Access Tokens (AT)**
- Entry fee: `$100/team` → `100 AT` included.
- Skip a qualifier gate: `25 AT` (so skipping all 3 gates costs `75 AT`).
- AT never buys competitive capabilities.

**Merit Tokens (MT)**
- Qualifier MT pool: `20,000 MT` per qualifier (e.g., participation reward + rank-based distribution).
- Main-event starting grant: `25 MT` to every team (so “skippers” can still engage).
- Per-epoch bounty pool: `1,000 MT` (distributed across 4–8 bounties).
- Per-epoch duel pool: `300 MT`.
- Duel entry fee: `10 MT` (burned), max `3` duels/team for the whole event.

**Auctions (MT only)**
- Oracle query supply: `10` slots per epoch, max `1` slot/team/epoch.
- High-signal hint supply: `20` hints per epoch, max `2` hints/team/epoch.
- Auction format: sealed-bid, uniform-price.
