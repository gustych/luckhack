# LuckHack Financial Model (v0.1)

This is a practical budgeting template for an **online, 24h** LuckHack run with auto-scoring (minimal manual review).

## 1) Key levers (inputs)

Define these first:

- `T` = number of teams (typical team size 2–4)
- `F` = entry fee per team (or “Access Token pack” price)
- `P` = prize pool (cash/fiat)
- `R` = run cost excluding prizes (ops + cloud + marketing + legal + support)
- `B` = one-time build cost (simulator + leaderboard) if you don’t already have it
- `M` = desired margin/profit

**Sponsor needed (per event):**
- `S = P + R + M − (T * F) − other_revenue`

## 2) What “entry fee” should be (typical ranges)

If this is positioned as a **tournament** (not a traditional free hackathon):

- **Low-friction:** `$50–$75 / team` (good for volume; sponsors fund most costs)
- **Standard:** `$100–$150 / team` (covers ops at moderate scale)
- **Premium:** `$200+ / team` (harder to fill; only works with strong demand/brand)

Offer a small number of scholarships to avoid filtering out students.

## 3) Cost structure (typical ranges)

### Variable costs (scale with teams)
- Payment processing: ~`3–5%` of ticket revenue
- Support/moderation: can scale with `T` (Discord mods, helpdesk)
- Cloud: usually modest unless you run heavy compute

### Fixed run costs `R` (excluding prizes)
Typical ranges for a 24h online event:
- Ops + moderation + support: `$2k–$8k`
- Cloud + monitoring: `$0.5k–$2k`
- AI assist compute/credits (optional): `$0.5k–$5k` (or sponsor-provided)
- Production (streaming, design assets): `$0.5k–$5k`
- Marketing/community: `$1k–$10k` (can be near-zero if you have a channel)
- Legal/accounting (especially if “tokens” are involved): `$1k–$10k`
- Contingency: `~10%` of non-prize costs

**Rule of thumb:** `R ≈ $7k–$20k` for a lean run if the platform already exists.

### One-time build cost `B` (if needed)
If you need to build the simulator + leaderboard from scratch:
- MVP (lean): `$10k–$30k`
- Robust + polished: `$30k–$80k+`

This can be funded by sponsors as a “platform sponsorship” or amortized across multiple events.

## 4) Sponsor strategy (what to ask for)

Best practice: let sponsors **fund prizes** and optionally some platform/run costs, while entry fees cover ops.

Example tiers (adjust to your network):
- **Title (1):** `$20k–$50k` (naming rights, keynote, 1 sponsored protocol in simulator)
- **Gold (2–4):** `$7.5k–$15k` (sponsored protocol/bounty, workshop slot)
- **Silver (5–10):** `$2.5k–$5k` (branding + recruiting visibility)

If you want the event to feel legit fast: fund `P` mostly via sponsors.

## 5) Example scenarios (illustrative)

Assume:
- `R = $12k` (lean run)
- `P = $20k` (meaningful prize pool)
- `M = $3k` (small profit / cushion)
- `F = $100 / team`

Then:
- `T = 50` → ticket rev `$5k` → `S = 20 + 12 + 3 − 5 = $30k`
- `T = 100` → ticket rev `$10k` → `S = 20 + 12 + 3 − 10 = $25k`
- `T = 150` → ticket rev `$15k` → `S = 20 + 12 + 3 − 15 = $20k`

If you reduce prizes to `P = $10k`, sponsor need drops by `$10k` across the board.

## 6) What “profit” makes sense

For a first run (new format + new platform):
- Aim for **break-even to ~10% margin** on non-prize costs.
- Treat `B` as an investment (or get a platform sponsor to cover it).

For repeatable runs (platform stable):
- **10–25% margin** on total run costs is reasonable.
- Keep a visible share of revenue flowing into prizes and platform improvements to maintain trust.

## 7) Token-specific note (pricing without “pay-to-win”)

If you implement the two-balance design:
- Entry fee buys **Access Tokens (AT)** for gating/skip only.
- **Merit Tokens (MT)** are earned in qualifiers and are the only ones that buy competitive “capabilities” (and power in-game auctions / bounties / duels).
- MT is not cash-redeemable and does not add to the main leaderboard score.

Financially this means:
- Ticket revenue is predictable (AT packs).
- Competitive integrity stays intact (MT can’t be bought).

If you insist on a single token, cap purchases and avoid any fixed redemption rate (see `LUCKHACK_EVENT_ARC_TOKENS_OPEN_ARENA.md`).

## 8) What I need from you to produce a concrete budget

- Target `T`: how many teams do you realistically want for the first run?
- Prize pool target `P`: `$10k`, `$20k`, `$50k`?
- Platform build: do you already have engineers/time for the simulator + leaderboard, or should we budget external build cost `B`?
- Audience: students/academics vs. crypto natives (changes `F`).

## 9) Concrete scenario (your inputs)

**Inputs provided:**
- ~`200` participants (students/academics; data science/statistics)
- Prize pool `P = $50k`
- External platform build budget (`B` required)

### Team count (because pricing is usually per team)

If you expect average team size:
- `2` → ~`100` teams
- `3` → ~`67` teams
- `4` → ~`50` teams

Below, I’ll use **~67 teams** as a working assumption (200 participants ÷ 3).

### Entry fee (student-friendly)

Recommended: **$50 per participant** (or roughly **$150 per team**), plus scholarships.
- Revenue (200 × $50): `$10k` gross
- Net after fees (≈4%): `~$9.6k`

Alternative lower-friction: **$25 per participant** → `~$4.8k` net (harder to cover ops without sponsors).

### Costs to budget (first run)

- **Run cost `R` (excluding prizes):** budget `~$20k–$30k` for a clean online run (ops/mods + cloud + production + legal + AI credits + contingency).
- **Build cost `B` (one-time):** budget `~$50k–$90k` to build the simulator + scoring + SSH TUI + admin tooling. A realistic planning number is **`$70k`** for “solid MVP”.

### Sponsor need (illustrative)

Assume:
- `P = $50k`
- `R = $25k`
- Cushion/profit `M = $5k`
- Ticket net `~$9.6k`

Then:
- **Event sponsor need (excluding build):** `S ≈ 50 + 25 + 5 − 9.6 = $70.4k`
- **Total sponsor need (including build):** `S_total ≈ 70.4 + 70 = $140.4k`

Practical fundraising structure:
- **Platform sponsor** (covers build `B`): `~$70k`
- **Event sponsors** (covers prizes + run `P + R + M − tickets`): `~$70k`
