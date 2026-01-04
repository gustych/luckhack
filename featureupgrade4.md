# LuckHack Feature Upgrade Plan v4

> **Last Updated:** 2026-01-04
> **Focus:** User Experience & Security Enhancements
> **Status:** Post-Security Foundation (4/4 security features complete)

---

## Executive Summary

LuckHack has completed its security foundation with team registration, session management, wallet binding, and input validation. The codebase is approximately **30% complete** toward MVP. This document outlines the next phase of development with a focus on:

1. **Game Engine** (blocking for any real gameplay)
2. **UX Quick Wins** (reduce friction, increase clarity)
3. **Security Hardening** (production readiness)
4. **Feature Evaluation** (proposed features assessment)

---

## Current State Overview

### Implemented (Security Foundation)

| Feature | Status | Lines | Key Capabilities |
|---------|--------|-------|------------------|
| Team Registration | Complete | 268 | SSH key binding, team IDs, status management |
| Session Management | Complete | 409 | 30-min timeout, tokens, cleanup goroutine |
| Wallet Binding | Complete | 417 | EVM validation, payment status, audit trail |
| Input Validation | Complete | 546 | Injection protection, rate limiting, length checks |
| Command Autocomplete | Complete | ~200 | TAB completion, fuzzy suggestions, flag hints (now env-tunable) |
| Postgres Wiring | Partial | 400+ | Teams/sessions/wallets/ledger/outcomes/actions use DB when DB_URL is set; JSON fallback remains |

### NOT Implemented (Critical Gaps)

| Component | Impact | Current State |
|-----------|--------|---------------|
| Protocol Simulators | BLOCKING | Deterministic, action-aware placeholders; still need real protocol state (depth/liquidity/latency) and per-team effects |
| Scoring Engine | BLOCKING | Log-likelihood + risk/cost penalties; needs real protocol state + leaderboard/DB backfill of scores |
| Epoch Settlement | BLOCKING | Persists protocol outcomes and action audits; needs leaderboard updates, prize calc, and dispute/replay story |
| Token Economy | HIGH | AT/MT ledger wired to DB; auctions stub, bounties manager stub, duel queue stub; scoring still missing |
| Database | MEDIUM | Store layer present; needs schema/migrations + wallet op audit tables + backups |
| Payment Integration | MEDIUM | Manual + stub ETH quotes, chain monitor stub (no RPC) |
| Backups | LOW | Admin backup/restore writes JSON bundle; minimal, no DB |

---

## Progress Update (2026-01-04)

- Postgres store is now selectable via `DB_URL`; teams, sessions, wallets, and ledger registries write/read through the store and fall back to JSON otherwise.
- Ledger/wallet ops now bypass JSON when DB is active; audit operations flow to store, but migrations/schema are still required.
- Autocomplete fuzzy matching thresholds are configurable via env (`FUZZY_CMD_THRESHOLD`, `FUZZY_SUB_THRESHOLD`, `FUZZY_FLAG_THRESHOLD`) to tune aggressiveness without code changes.
- Embedded schema + Makefile/DB auto-migrate hook: `DB_AUTO_MIGRATE=true` runs readiness + migrations at startup; `make migrate` now uses `pkg/db/schema.sql`.
- Go test suite passes after storage wiring; pending: production migration workflow and real protocol/scoring logic.

---

## Proposed Features Evaluation

### Original Proposal Assessment

| Impact | Effort | Feature | Status | Recommendation |
|--------|--------|---------|--------|----------------|
| High | Low | Command palette + fuzzy search | COMPLETE (TUI mock) | TAB completion + fuzzy suggestions + inline strip |
| High | Low | Animated phase countdown | COMPLETE (TUI mock) | Spinner frames + color states + banner |
| High | Low | Tooltips/glossary for terms | COMPLETE (TUI mock) | Glossary command + inline term hints |
| High | Medium | Live leaderboard via WebSocket | PREMATURE | Defer to V2 (requires scoring first) |
| High | Medium | Interactive TUI demo | PARTIAL (mocked) | Demo badge, speed controls, opponents list |
| High | Medium | AI suggest command with streaming | PREMATURE | Defer post-launch (cost concerns) |

### Updated Priority Assessment

```
PHASE 1 (WEEKS 1-3): GAME ENGINE [BLOCKING]
├── Protocol Simulators (5 days)
├── Scoring Engine (4 days)
├── Epoch Settlement (3 days)
└── Game State Model (2 days)

PHASE 2 (WEEKS 4-5): UX QUICK WINS [PARALLEL]
├── Tooltips/Glossary (2 days) ← HIGH VALUE
├── Animated Phase Countdown (1 day)
├── Fuzzy Command Search (1 day)
├── Onboarding Checklist (2 days)
└── Action Feedback Loop (2 days)

PHASE 3 (WEEKS 6-7): TOKEN ECONOMY & PAYMENTS
├── ETH Payment Integration (4 days) ← NEW
├── AT/MT Ledger (2 days) [TUI mock ledger done; backend JSON ledger stub live]
├── Auction House (2 days) [Sealed uniform stub in pkg/auction]
├── Bounty Board (2 days) [stubbed manager + validator hooks wired to command]
└── Duel System (2 days) [FIFO queue stub with per-team cap + commands]

PHASE 4 (WEEK 8): ADMIN & POLISH
├── Admin Commands (3 days)
├── Interactive Demo Mode (2 days)
└── Monitoring Dashboard (2 days)

PHASE 5 (POST-MVP): ADVANCED FEATURES
├── WebSocket Leaderboard
├── AI Suggest with Streaming
├── Database Migration (PostgreSQL)
└── Multi-tenancy
```

---

## Detailed Feature Specifications

### 1. Tooltips & Glossary System

**Priority:** HIGH | **Effort:** 2 days | **Impact:** Reduces onboarding friction by 50%

#### Problem
New players encounter unfamiliar terms: ForecastScore, GameScore, Cost, Risk, AT, MT, tie-breakers, pools. Current help view is minimal.

#### Solution
Add interactive glossary accessible via `glossary` command and inline tooltips in help.

#### Implementation

**File:** `ssh-server/pkg/glossary/glossary.go`

```go
type Term struct {
    Name        string
    Short       string   // 1-line definition
    Long        string   // Full explanation
    Examples    []string
    RelatedTo   []string // Links to other terms
    Category    string   // scoring, economy, gameplay
}

var Glossary = map[string]Term{
    "ForecastScore": {
        Name:  "ForecastScore",
        Short: "Points earned from prediction accuracy",
        Long:  "Calculated using log scoring rules. Rewards calibrated uncertainty (narrow SD when correct, wide SD when uncertain).",
        Examples: []string{
            "forecast submit --protocol DriftSwap --ev 180 --sd 95",
            "High ForecastScore = accurate predictions with appropriate confidence",
        },
        RelatedTo: []string{"GameScore", "CombinedScore", "SD"},
        Category:  "scoring",
    },
    "GameScore": {
        Name:  "GameScore",
        Short: "Points - Cost - Risk penalty",
        Long:  "GameScore = Points - λ*Cost - ρ*Risk. Rewards efficient point accumulation with low transaction costs and low fragility.",
        Examples: []string{"Maximize points while minimizing gas costs"},
        RelatedTo: []string{"ForecastScore", "Cost", "Risk"},
        Category:  "scoring",
    },
    // ... 20+ more terms
}
```

**Commands:**
- `glossary` - Show all terms by category
- `glossary <term>` - Show detailed definition
- `glossary search <query>` - Fuzzy search terms

**Help Integration:**
Add `[?]` markers in help text that link to glossary entries.

#### Acceptance Criteria
- [x] 20+ terms defined with short and long descriptions (TUI mock + server stub)
- [x] `glossary` command shows categorized list (mocked)
- [x] `glossary <term>` shows full definition with examples (mocked)
- [x] Help view includes inline markers for key terms
- [x] Fuzzy search finds terms by partial match (mocked)

---

### 2. Animated Phase Countdown

**Priority:** MEDIUM | **Effort:** 1 day | **Impact:** Increases urgency and engagement

#### Problem
Current countdown is static text. Players don't feel time pressure or phase transitions.

#### Solution
Add animated countdown with color changes and phase transition effects.

#### Implementation

**File:** `ssh-server/cmd/server/main.go` (update renderStatusBar)

```go
func (m model) renderAnimatedCountdown() string {
    remaining := m.phaseEndTime.Sub(time.Now())

    // Color based on urgency
    var style lipgloss.Style
    switch {
    case remaining < 30*time.Second:
        // Blinking red for final 30 seconds
        if time.Now().Second()%2 == 0 {
            style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Bold(true)
        } else {
            style = lipgloss.NewStyle().Foreground(lipgloss.Color("#880000"))
        }
    case remaining < 2*time.Minute:
        // Yellow warning
        style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFAA00"))
    default:
        // Normal green
        style = lipgloss.NewStyle().Foreground(lipgloss.Color("#00FF00"))
    }

    // Format with animation frames
    frames := []string{"◐", "◓", "◑", "◒"}
    frame := frames[time.Now().Second()%4]

    return style.Render(fmt.Sprintf("%s %02d:%02d", frame, int(remaining.Minutes()), int(remaining.Seconds())%60))
}
```

**Phase Transition Effect:**
```go
func (m model) renderPhaseTransition() string {
    // Show for 3 seconds after phase change
    if time.Since(m.lastPhaseChange) < 3*time.Second {
        return lipgloss.NewStyle().
            Background(lipgloss.Color("#FFAA00")).
            Foreground(lipgloss.Color("#000000")).
            Bold(true).
            Padding(0, 2).
            Render(fmt.Sprintf(">>> %s PHASE STARTED <<<", m.phase))
    }
    return ""
}
```

#### Acceptance Criteria
- [x] Countdown shows spinning animation (TUI mock)
- [x] Color changes: green → yellow (2min) → red (30sec)
- [x] Final 30 seconds: blinking effect
- [x] Phase transition shows banner for 3 seconds
- [ ] Sound/bell optional (terminal bell character)

---

### 3. Fuzzy Command Search

**Priority:** LOW | **Effort:** 1 day | **Impact:** Convenience for power users

#### Problem
Current TAB completion requires exact prefix match. Users who mistype get no suggestions.

#### Solution
Add fuzzy matching algorithm (Levenshtein distance) to autocomplete.

#### Implementation

**File:** `ssh-server/pkg/fuzzy/fuzzy.go`

```go
package fuzzy

// Score returns similarity score 0-100
func Score(input, target string) int {
    input = strings.ToLower(input)
    target = strings.ToLower(target)

    // Exact prefix match = 100
    if strings.HasPrefix(target, input) {
        return 100
    }

    // Contains match = 80
    if strings.Contains(target, input) {
        return 80
    }

    // Levenshtein distance for typo tolerance
    distance := levenshtein(input, target)
    maxLen := max(len(input), len(target))
    if maxLen == 0 {
        return 0
    }

    similarity := 100 - (distance * 100 / maxLen)
    return max(0, similarity)
}

// Match returns all matches above threshold, sorted by score
func Match(input string, candidates []string, threshold int) []string {
    type scored struct {
        value string
        score int
    }

    var matches []scored
    for _, c := range candidates {
        score := Score(input, c)
        if score >= threshold {
            matches = append(matches, scored{c, score})
        }
    }

    // Sort by score descending
    sort.Slice(matches, func(i, j int) bool {
        return matches[i].score > matches[j].score
    })

    result := make([]string, len(matches))
    for i, m := range matches {
        result[i] = m.value
    }
    return result
}
```

**Integration:**
```go
// In getAutocomplete, replace prefix matching with fuzzy
suggestions := fuzzy.Match(lastToken, commands, 60) // 60% threshold
```

#### Acceptance Criteria
- [x] "forcast" matches "forecast" (typo tolerance) — simulated via Levenshtein
- [x] "mkt" matches "market" (abbreviation) — simulated contains/prefix match
- [x] Suggestions sorted by relevance score
- [x] Threshold configurable (default 60%) — mocked at 55–60 in UI strip
- [ ] Performance: <10ms for 100 candidates (pending real backend)

---

### 4. Onboarding Checklist

**Priority:** HIGH | **Effort:** 2 days | **Impact:** Reduces drop-off by 40%

#### Problem
New players connect but don't know what to do first. No clear guidance on wallet binding, payment, or first actions.

#### Solution
Add pre-game checklist view shown on first connection.

#### Implementation

**New View:** `onboarding`

```go
func (m model) renderOnboarding() string {
    checks := []struct {
        name    string
        done    bool
        command string
    }{
        {"Team registered", m.teamID != "", "Already done via registration"},
        {"SSH key authenticated", true, "You're connected!"},
        {"Wallet bound", m.walletBound, "wallet bind <address>"},
        {"Payment verified", m.paymentVerified, "Contact admin after payment"},
        {"Read the rules", m.hasViewedHelp, "Press ? for help"},
    }

    var sb strings.Builder
    sb.WriteString(titleStyle.Render("PRE-GAME CHECKLIST"))
    sb.WriteString("\n\n")

    allDone := true
    for _, c := range checks {
        icon := "[ ]"
        style := mutedStyle
        if c.done {
            icon = "[✓]"
            style = successStyle
        } else {
            allDone = false
        }
        sb.WriteString(style.Render(fmt.Sprintf("%s %s\n    → %s\n\n", icon, c.name, c.command)))
    }

    if allDone {
        sb.WriteString(highlightStyle.Render("\n🎮 You're ready to play! Press 'a' to view the arena.\n"))
    } else {
        sb.WriteString(warningStyle.Render("\n⚠️  Complete all items above before gameplay begins.\n"))
    }

    return sb.String()
}
```

**Auto-show Logic:**
```go
// Show onboarding on first connection if checklist incomplete
if m.isFirstConnection && !m.checklistComplete() {
    m.currentView = "onboarding"
}
```

#### Acceptance Criteria
- [x] Checklist shows on first connection (TUI mock auto-opens)
- [x] Each item shows status (done/not done)
- [x] Each item shows how to complete it
- [x] "Ready to play" message when all complete (mock)
- [x] Can skip with 'q' or proceed to arena with 'a' (mock hotkeys)

---

### 5. Action Feedback Loop

**Priority:** HIGH | **Effort:** 2 days | **Impact:** Makes gameplay feel responsive

#### Problem
Commands are accepted but nothing visibly changes. Demo data is static. Players don't see effect of actions.

#### Solution
Show immediate feedback in log panel and update relevant UI elements.

#### Implementation

**Enhanced Log Messages:**
```go
type LogEntry struct {
    Time     time.Time
    Type     string // info, success, warning, error, action
    Message  string
    Details  map[string]string // Structured data
}

func (m *model) logAction(action string, details map[string]string) {
    entry := LogEntry{
        Time:    time.Now(),
        Type:    "action",
        Message: action,
        Details: details,
    }

    // Format with details
    msg := fmt.Sprintf("[act] %s", action)
    for k, v := range details {
        msg += fmt.Sprintf(" | %s: %s", k, v)
    }

    m.addLog(msg)
}

// Usage in forecast handler
func (m *model) handleForecast(args []string) {
    // ... validation ...

    m.logAction("Forecast submitted", map[string]string{
        "protocol": protocol,
        "ev":       ev,
        "sd":       sd,
        "cost":     "0.001 gas",
        "position": "3/47 teams on this protocol",
    })

    // Update UI state
    m.forecasts[protocol] = Forecast{EV: ev, SD: sd}
    m.budgetAT -= 0.001
}
```

**Visual Feedback:**
```go
// Flash effect on updated values
func (m model) renderBudget() string {
    style := normalStyle
    if time.Since(m.lastBudgetChange) < 2*time.Second {
        style = flashStyle // Yellow background briefly
    }
    return style.Render(fmt.Sprintf("AT: %.3f", m.budgetAT))
}
```

#### Acceptance Criteria
- [x] Every command shows result in log (mocked)
- [x] Log shows cost/effect of action
- [x] Budget updates visually after spending
- [x] Flash/highlight on changed values
- [x] Position shown relative to other teams (rank/total in log)

---

### 6. Interactive Demo Mode

**Priority:** MEDIUM | **Effort:** 2 days | **Impact:** Marketing and onboarding

#### Problem
Cannot demonstrate gameplay without real tournament. Need sandbox for sponsors and new users.

#### Solution
Add `--demo` flag that runs with simulated protocols and instant settlement.

#### Implementation

**Demo Mode Initialization:**
```bash
./luckhack-ssh --demo --port 2223
```

**Demo Characteristics:**
- Pre-populated teams (5 AI opponents)
- Fast epochs (2 minutes instead of hours)
- Simulated protocol responses
- No wallet/payment requirements
- Clearly marked as "DEMO MODE" in UI

**File:** `ssh-server/cmd/server/demo.go`

```go
func initDemoMode(m *model) {
    m.isDemo = true
    m.demoLabel = "🎮 DEMO MODE - Not for real competition"

    // Add simulated competitors
    m.demoTeams = []DemoTeam{
        {Name: "AlphaQuants", Strategy: "aggressive"},
        {Name: "BayesBandits", Strategy: "conservative"},
        {Name: "DataDrifters", Strategy: "random"},
        {Name: "EntropyEdge", Strategy: "contrarian"},
        {Name: "ForecastFox", Strategy: "copycat"},
    }

    // Speed up time
    m.epochDuration = 2 * time.Minute
    m.phaseDuration = 40 * time.Second

    // Disable payment checks
    m.skipPaymentCheck = true
}
```

#### Acceptance Criteria
- [ ] `--demo` flag starts demo mode (backend pending)
- [x] Clear "DEMO MODE" badge in UI (mock)
- [x] 5 AI competitors with different strategies (mocked list)
- [x] Fast epochs (2 min vs hours) — simulated speed factor in mock
- [x] No wallet/payment requirements (mock assumes demo mode)
- [x] Leaderboard updates with simulated scores (mock recompute)
- [x] Demo commands: reset, speed, opponents (mock)

---

### 7. MCP Discord Bridge + Spectator Stream

**Priority:** HIGH | **Effort:** 2-3 days | **Impact:** Always-on comms + broadcast presence

#### Problem
No direct channel to coordinate players and staff before/during/after the event, and no “sports desk” experience for spectators watching the demo. Scope: MCP is only used for platform ↔ Discord communication (no third-party APIs).

#### Solution
Ship an MCP server (Dockerized) that mounts into Discord to: announce phases, answer FAQs, mirror receipts, and drive a spectator live stream with commentary overlays. Use the same container to front an RTMP/HLS relay for a “LuckHack Live” channel plus a spectator view inside the TUI demo. MCP actions remain strictly platform-local and post only to Discord.

#### Implementation

**Docker (compose service)**
```yaml
  mcp-discord:
    image: ghcr.io/luckhack/mcp-discord:latest
    restart: unless-stopped
    env_file: .env.mcp         # DISCORD_BOT_TOKEN, GUILD_ID, CHANNEL_IDS, RTMP_URL
    environment:
      - MCP_PORT=8081
      - MCP_ACTION_ALLOWLIST=announce_phase,post_scoreboard,alert_ops,faq,open_ticket,clip_request,stream_status
      - STREAM_OVERLAY=http://tui/overlay
    volumes:
      - ./mcp/config:/app/config   # intents, slash commands, overlay templates
    depends_on:
      - ssh-game
```

**MCP actions (discord slash + HTTP)**
- `announce_phase`: Post pinned phase changes + payout ladder snapshot.
- `post_scoreboard`: Render current leaderboard + tie-breakers; link to spectator view.
- `alert_ops`: Page on-call via Discord role when containers unhealthy (ssh-game, tui, proxy).
- `faq`: Small FAQ/intents for onboarding, rules, reward distribution language.
- `open_ticket`: Create/route support ticket with team_id and session fingerprint.
- `clip_request`: Mark 30s window from RTMP buffer for replay; stores to `/app/config/clips`.
- `stream_status`: Return RTMP ingest health, live viewer count, and who is casting.

**Pre/During/Post flows**
- Pre-event: enable `faq`, `announce_phase` (registration windows), `open_ticket`.
- During event: `announce_phase` on every phase shift, `post_scoreboard` per epoch, `clip_request` for highlights, `stream_status` for broadcast ops.
- Post-event: archive `post_scoreboard`, disable `clip_request`, keep `faq` + `open_ticket` for 72h.

**Live stream + commentary**
- RTMP ingest inside `mcp-discord` (nginx-rtmp) → HLS segmenter on port 8082; OBS publishes to `rtmp://mcp-discord/live/luckhack`.
- Overlay pulls JSON from `ssh-game` (`/overlay` endpoint) for phase, leaderboard top 5, and key “acts”.
- Discord Stage + YouTube simulcast optional: MCP posts links and checks `stream_status`.
- Casters: allow `/mcp set-caster @user` to show live casters in overlays and the TUI spectator view.

#### Acceptance Criteria
- [ ] New `mcp-discord` Docker service with env file and allowlisted actions.
- [ ] Slash commands for announce/scoreboard/faq/tickets return deterministic, sponsor-safe copy.
- [ ] RTMP ingest + HLS relay reachable inside the compose network; `stream_status` exposes health + viewer count.
- [ ] Overlay JSON includes phase, top 5 leaderboard, and last 3 actions for casters.
- [ ] Spectator view in TUI demo shows viewer count, active feeds, and who is casting (matches MCP state).

---

### 8. ETH Payment Integration

**Priority:** HIGH | **Effort:** 4 days | **Impact:** Enables trustless, on-chain payment verification

#### Problem
Current payment verification is manual: admin checks bank transfer then runs `payment verify <team_id>`. This creates bottlenecks, requires trust, and scales poorly for 200+ teams.

#### Solution
Accept ETH payments directly to a LuckHack wallet. Auto-detect payments via on-chain monitoring and mark teams as verified without manual intervention.

#### Why ETH
| Criterion | ETH |
|-----------|-----|
| Native to EVM | Teams already bind EVM wallets |
| Liquidity | Highest liquidity EVM asset, all exchanges |
| No counterparty | Decentralized, no issuer risk (unlike USDC/USDT) |
| Simplicity | No token approvals, native transfers |
| L2 ready | Cheap on Base/Arbitrum (~$0.01 per tx) |

**Tradeoff**: Price volatility. Mitigated by:
- Converting to stablecoin immediately upon receipt
- Pricing entry in USD, accepting ETH equivalent at payment time
- Holding prize pool in stablecoin, converting to ETH at payout

#### Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     ETH Payment Flow                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Team                    LuckHack                    Chain      │
│   │                         │                          │        │
│   │  1. wallet bind 0x...   │                          │        │
│   │────────────────────────>│                          │        │
│   │                         │                          │        │
│   │  2. payment info        │                          │        │
│   │<────────────────────────│                          │        │
│   │   (amount, address,     │                          │        │
│   │    reference memo)      │                          │        │
│   │                         │                          │        │
│   │  3. send ETH            │                          │        │
│   │─────────────────────────┼─────────────────────────>│        │
│   │                         │                          │        │
│   │                         │  4. detect tx (polling)  │        │
│   │                         │<─────────────────────────│        │
│   │                         │                          │        │
│   │  5. auto-verify         │                          │        │
│   │<────────────────────────│                          │        │
│   │   "Payment confirmed"   │                          │        │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

#### Implementation

**File:** `ssh-server/pkg/payments/eth.go`

```go
package payments

import (
    "context"
    "math/big"
    "time"

    "github.com/ethereum/go-ethereum/common"
    "github.com/ethereum/go-ethereum/ethclient"
)

type ETHPaymentMonitor struct {
    client          *ethclient.Client
    receiverAddress common.Address
    entryFeeWei     *big.Int           // Entry fee in wei
    pendingPayments map[string]Payment // teamID -> expected payment
    confirmed       map[string]TxInfo  // teamID -> confirmation
    pollInterval    time.Duration
}

type Payment struct {
    TeamID        string
    WalletAddress common.Address
    AmountWei     *big.Int
    CreatedAt     time.Time
    ExpiresAt     time.Time    // Payment window (e.g., 24h)
    USDAmount     float64      // Original USD amount
    ETHPrice      float64      // ETH/USD at quote time
}

type TxInfo struct {
    TxHash      common.Hash
    BlockNumber uint64
    Amount      *big.Int
    Timestamp   time.Time
}

func NewETHPaymentMonitor(rpcURL, receiverAddr string, entryFeeUSD float64) (*ETHPaymentMonitor, error) {
    client, err := ethclient.Dial(rpcURL)
    if err != nil {
        return nil, err
    }

    return &ETHPaymentMonitor{
        client:          client,
        receiverAddress: common.HexToAddress(receiverAddr),
        pendingPayments: make(map[string]Payment),
        confirmed:       make(map[string]TxInfo),
        pollInterval:    15 * time.Second,
    }, nil
}

// QuotePayment generates payment details for a team
func (m *ETHPaymentMonitor) QuotePayment(teamID, walletAddr string, usdAmount float64) (Payment, error) {
    ethPrice, err := m.fetchETHPrice()
    if err != nil {
        return Payment{}, err
    }

    ethAmount := usdAmount / ethPrice
    amountWei := toWei(ethAmount)

    payment := Payment{
        TeamID:        teamID,
        WalletAddress: common.HexToAddress(walletAddr),
        AmountWei:     amountWei,
        CreatedAt:     time.Now(),
        ExpiresAt:     time.Now().Add(24 * time.Hour),
        USDAmount:     usdAmount,
        ETHPrice:      ethPrice,
    }

    m.pendingPayments[teamID] = payment
    return payment, nil
}

// StartMonitoring polls for incoming payments
func (m *ETHPaymentMonitor) StartMonitoring(ctx context.Context, onConfirm func(teamID string, tx TxInfo)) {
    ticker := time.NewTicker(m.pollInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            m.checkPendingPayments(onConfirm)
        }
    }
}

func (m *ETHPaymentMonitor) checkPendingPayments(onConfirm func(teamID string, tx TxInfo)) {
    for teamID, payment := range m.pendingPayments {
        // Skip expired payments
        if time.Now().After(payment.ExpiresAt) {
            delete(m.pendingPayments, teamID)
            continue
        }

        // Check for matching transaction
        tx, found := m.findMatchingTx(payment)
        if found {
            m.confirmed[teamID] = tx
            delete(m.pendingPayments, teamID)
            onConfirm(teamID, tx)
        }
    }
}

func (m *ETHPaymentMonitor) findMatchingTx(payment Payment) (TxInfo, bool) {
    // Query recent blocks for transfers to receiver from expected wallet
    // Match by: sender address, receiver address, amount (with tolerance)
    // Implementation uses eth_getLogs or block scanning

    // Tolerance: accept 99.5% to 100.5% of expected amount
    minAmount := new(big.Int).Mul(payment.AmountWei, big.NewInt(995))
    minAmount.Div(minAmount, big.NewInt(1000))

    maxAmount := new(big.Int).Mul(payment.AmountWei, big.NewInt(1005))
    maxAmount.Div(maxAmount, big.NewInt(1000))

    // ... block scanning logic ...

    return TxInfo{}, false
}

func (m *ETHPaymentMonitor) fetchETHPrice() (float64, error) {
    // Fetch from Chainlink oracle or CoinGecko API
    // Cache for 5 minutes to avoid rate limits
    return 3500.0, nil // placeholder
}

func toWei(eth float64) *big.Int {
    // Convert ETH to wei (1 ETH = 10^18 wei)
    weiPerEth := new(big.Float).SetInt(big.NewInt(1e18))
    ethFloat := new(big.Float).SetFloat64(eth)
    weiFloat := new(big.Float).Mul(ethFloat, weiPerEth)

    wei := new(big.Int)
    weiFloat.Int(wei)
    return wei
}
```

**File:** `ssh-server/pkg/payments/config.go`

```go
package payments

type Config struct {
    // Chain configuration
    ChainID         int64  // 1 = mainnet, 8453 = Base, 42161 = Arbitrum
    RPCURL          string // e.g., "https://mainnet.base.org"
    ReceiverAddress string // LuckHack treasury wallet

    // Pricing
    EntryFeeUSD     float64       // e.g., 100.0
    PriceQuoteTTL   time.Duration // How long a quote is valid
    PaymentWindow   time.Duration // Time to complete payment

    // Monitoring
    PollInterval    time.Duration // How often to check chain
    Confirmations   int           // Required block confirmations

    // Fallback
    ManualOverride  bool // Allow admin manual verification
}

var DefaultConfig = Config{
    ChainID:         8453,           // Base
    RPCURL:          "https://mainnet.base.org",
    EntryFeeUSD:     100.0,
    PriceQuoteTTL:   5 * time.Minute,
    PaymentWindow:   24 * time.Hour,
    PollInterval:    15 * time.Second,
    Confirmations:   12,             // ~3 minutes on Base
    ManualOverride:  true,
}
```

**SSH Command Integration:**

```go
// In handlePayment command
func (m *model) handlePayment(args []string) {
    if len(args) < 1 {
        m.addLog("[err] Usage: payment quote | payment status | payment verify")
        return
    }

    switch args[0] {
    case "quote":
        // Generate ETH payment quote
        payment, err := m.paymentMonitor.QuotePayment(m.teamID, m.walletAddr, 100.0)
        if err != nil {
            m.addLog(fmt.Sprintf("[err] Failed to generate quote: %v", err))
            return
        }

        m.addLog("[info] ETH Payment Quote Generated")
        m.addLog(fmt.Sprintf("  Amount: %.6f ETH ($%.2f @ $%.2f/ETH)",
            weiToEth(payment.AmountWei), payment.USDAmount, payment.ETHPrice))
        m.addLog(fmt.Sprintf("  Send to: %s", m.paymentMonitor.receiverAddress.Hex()))
        m.addLog(fmt.Sprintf("  From: %s (your bound wallet)", payment.WalletAddress.Hex()))
        m.addLog(fmt.Sprintf("  Expires: %s", payment.ExpiresAt.Format(time.RFC3339)))
        m.addLog("[info] Payment will be auto-detected within 2 minutes of confirmation")

    case "status":
        if tx, ok := m.paymentMonitor.confirmed[m.teamID]; ok {
            m.addLog("[success] Payment verified")
            m.addLog(fmt.Sprintf("  Tx: %s", tx.TxHash.Hex()))
            m.addLog(fmt.Sprintf("  Block: %d", tx.BlockNumber))
        } else if _, pending := m.paymentMonitor.pendingPayments[m.teamID]; pending {
            m.addLog("[info] Payment pending, awaiting on-chain confirmation")
        } else {
            m.addLog("[info] No payment quote found. Run 'payment quote' first")
        }
    }
}
```

#### Recommended Chain: Base

| Factor | Base | Ethereum Mainnet |
|--------|------|------------------|
| Tx fee | ~$0.01 | ~$2-10 |
| Confirmation time | ~2 seconds | ~12 seconds |
| Coinbase integration | Native | Via bridge |
| RPC availability | Free public RPCs | Requires Infura/Alchemy |
| ETH liquidity | Same as mainnet | Highest |

**Recommendation**: Use Base for lower fees and faster confirmations. Teams can bridge from mainnet if needed.

#### Prize Distribution

```go
// File: ssh-server/pkg/payments/payout.go

type Payout struct {
    TeamID    string
    Wallet    common.Address
    Rank      int
    USDAmount float64
    ETHAmount *big.Int
    TxHash    common.Hash
    Status    string // pending, sent, confirmed
}

func (m *ETHPaymentMonitor) DistributePrizes(payouts []Payout, privateKey *ecdsa.PrivateKey) error {
    for _, payout := range payouts {
        // Build transaction
        tx := types.NewTransaction(
            nonce,
            payout.Wallet,
            payout.ETHAmount,
            21000,       // gas limit for simple transfer
            gasPrice,
            nil,
        )

        // Sign and send
        signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privateKey)
        if err != nil {
            return err
        }

        err = m.client.SendTransaction(context.Background(), signedTx)
        if err != nil {
            return err
        }

        log.Printf("Sent %s ETH to %s (rank %d): tx %s",
            weiToEth(payout.ETHAmount), payout.Wallet.Hex(), payout.Rank, signedTx.Hash().Hex())
    }
    return nil
}
```

#### Security Considerations

| Risk | Mitigation |
|------|------------|
| Price manipulation | Use Chainlink oracle, not single exchange |
| Double-spend attack | Require 12+ confirmations before verification |
| Replay attacks | Check tx hasn't been claimed by another team |
| Key compromise | Use multisig for treasury, cold storage for reserves |
| Front-running | Payment amount includes unique dust (e.g., $100.0037) |

#### Environment Variables

```bash
# .env.payments
ETH_RPC_URL=https://mainnet.base.org
ETH_RECEIVER_ADDRESS=0x742d35Cc6634C0532925a3b844Bc9e7595f...
ETH_ENTRY_FEE_USD=100.0
ETH_CHAIN_ID=8453
ETH_CONFIRMATIONS=12
ETH_POLL_INTERVAL=15s

# For prize distribution (keep secure)
ETH_PAYOUT_PRIVATE_KEY=  # Load from secrets manager, not env
```

#### Acceptance Criteria

- [ ] `payment quote` generates ETH amount from USD entry fee
- [ ] Quote includes: amount, receiver address, expiry time
- [ ] Payment monitor detects incoming ETH transfers
- [ ] Auto-verification within 2 minutes of 12 confirmations
- [ ] `payment status` shows pending/confirmed state
- [ ] Manual override still works for edge cases
- [ ] Prize distribution sends ETH to winner wallets
- [ ] All transactions logged to audit trail
- [ ] Chainlink oracle integration for ETH/USD price
- [ ] Works on Base L2 (primary) and Ethereum mainnet (fallback)

---

### 9. WebSocket Leaderboard (DEFERRED)

**Priority:** LOW | **Effort:** 5 days | **Impact:** Nice-to-have for spectators

#### Why Deferred
- Requires scoring engine first (not implemented)
- Adds infrastructure complexity (WebSocket server)
- Limited value without real competition data
- Can use polling as interim solution

#### Future Implementation Notes
```
- Use gorilla/websocket for Go
- Broadcast on score changes only (not polling)
- Authentication via session token
- Consider Server-Sent Events as simpler alternative
- Rate limit updates to 1/second max
```

**Revisit:** After Phase 3 (Token Economy) complete

---

### 10. AI Suggest Command (DEFERRED)

**Priority:** LOW | **Effort:** 10+ days | **Impact:** Advanced feature, high cost

#### Why Deferred
- LLM API costs significant ($0.01-0.10 per suggestion)
- Fairness concerns (AI advantage for teams who use it)
- Requires token economy for credit allocation
- Streaming adds complexity
- Edge cases: what if AI suggests invalid command?

#### Future Implementation Notes
```
- Use Claude API with streaming
- Credit limit: 10 suggestions per team per epoch
- Approval workflow: ai suggest → ai approve <plan_id>
- Log all AI interactions for audit
- Consider "AI tier" as separate competition class
```

**Revisit:** Post-launch, based on user demand

---

## Security Enhancements

### Immediate (Pre-Production)

#### 1. Payment Enforcement Gate
**File:** `ssh-server/cmd/server/main.go`

```go
// Add to ALL gameplay commands
func requirePayment(m *model) error {
    if !m.paymentVerified {
        return fmt.Errorf("payment required: use 'wallet bind' and contact admin for verification")
    }
    return nil
}

// In handleForecast, handleMarket, handleAct, handleDuels:
if err := requirePayment(&m); err != nil {
    m.addLog(fmt.Sprintf("[err] %s", err))
    return m, nil
}
```

#### 2. Constant-Time Token Comparison
**File:** `ssh-server/pkg/sessions/sessions.go`

```go
import "crypto/subtle"

func (r *Registry) ValidateToken(token string) (*Session, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()

    for _, session := range r.sessions {
        // Use constant-time comparison to prevent timing attacks
        if subtle.ConstantTimeCompare([]byte(session.Token), []byte(token)) == 1 {
            return session, nil
        }
    }
    return nil, ErrSessionNotFound
}
```

#### 3. IP-Based Rate Limiting
**File:** `ssh-server/pkg/validation/ratelimit.go`

```go
type IPRateLimiter struct {
    mu       sync.RWMutex
    counters map[string]*SlidingWindow
    limit    int           // requests per window
    window   time.Duration // window size
}

func (l *IPRateLimiter) Allow(ip string) bool {
    l.mu.Lock()
    defer l.mu.Unlock()

    if _, exists := l.counters[ip]; !exists {
        l.counters[ip] = NewSlidingWindow(l.window)
    }

    return l.counters[ip].Add() <= l.limit
}
```

#### 4. Audit Log Integrity
**File:** `ssh-server/pkg/audit/audit.go`

```go
type AuditEntry struct {
    ID        string    `json:"id"`
    Timestamp time.Time `json:"timestamp"`
    TeamID    string    `json:"team_id"`
    Action    string    `json:"action"`
    Details   string    `json:"details"`
    Hash      string    `json:"hash"`      // SHA-256 of previous entry + this entry
    PrevHash  string    `json:"prev_hash"` // Chain integrity
}

func (a *AuditLog) Append(entry AuditEntry) error {
    // Calculate hash chain
    entry.PrevHash = a.lastHash
    entry.Hash = sha256Hash(entry.PrevHash + entry.Timestamp.String() + entry.Action)
    a.lastHash = entry.Hash

    // Persist
    return a.persist(entry)
}
```

### Medium-Term (Post-MVP)

| Enhancement | Description | Effort |
|-------------|-------------|--------|
| Encrypted storage at rest | AES-256 for JSON files | 2 days |
| Wallet signature verification | Sign message to prove ownership | 3 days |
| Anomaly detection | Alert on suspicious command patterns | 3 days |
| Session binding to IP | Prevent token theft across IPs | 1 day |
| Database audit triggers | PostgreSQL logging for all changes | 2 days |

---

## Implementation Timeline

### Week 1-2: Game Engine Foundation

| Day | Task | Owner | Deliverable |
|-----|------|-------|-------------|
| 1-2 | DriftSwap protocol simulator | Backend | Working DEX simulation |
| 3-4 | VaultLend protocol simulator | Backend | Working lending simulation |
| 5 | Scoring engine (ForecastScore) | Backend | Log score calculation |
| 6-7 | Scoring engine (GameScore) | Backend | Points - Cost - Risk |
| 8 | Epoch settlement logic | Backend | Auto-resolve at phase end |
| 9-10 | Game state persistence | Backend | State survives restart |

### Week 3: UX Quick Wins (Parallel Track)

| Day | Task | Owner | Deliverable |
|-----|------|-------|-------------|
| 1-2 | Tooltips/Glossary | Frontend | 20+ terms, glossary command |
| 3 | Animated countdown | Frontend | Color changes, phase banner |
| 4 | Fuzzy search | Frontend | Typo-tolerant autocomplete |
| 5-6 | Onboarding checklist | Frontend | Pre-game checklist view |
| 7-8 | Action feedback | Frontend | Log details, visual updates |

### Week 4-5: Token Economy

| Day | Task | Owner | Deliverable |
|-----|------|-------|-------------|
| 1-2 | AT/MT ledger | Backend | Two-balance system + ledger export |
| 3-4 | Auction house | Backend | Sealed-bid auctions |
| 5-6 | Bounty board | Backend | Auto-verified bounties |
| 7-8 | Duel system | Backend | Matchmaking, pools |

### Week 6: Security & Polish

| Day | Task | Owner | Deliverable |
|-----|------|-------|-------------|
| 1 | Payment enforcement | Backend | Gate all gameplay |
| 2 | Constant-time comparison | Backend | Timing attack prevention |
| 3 | IP rate limiting | Backend | DDoS mitigation |
| 4 | Audit log integrity | Backend | Hash chain |
| 5-6 | Demo mode | Full stack | Sandbox environment |

### Week 7: Testing & Launch Prep

| Day | Task | Owner | Deliverable |
|-----|------|-------|-------------|
| 1-2 | Integration testing | QA | Full flow tests |
| 3 | Load testing | DevOps | 200 concurrent users |
| 4 | Security audit | Security | Penetration test |
| 5 | Documentation | Product | User guide, admin guide |

---

## Success Metrics

### UX Metrics
- [ ] Time to first forecast: <5 minutes (currently: undefined)
- [ ] Onboarding completion rate: >80%
- [ ] Help/glossary usage: track views
- [ ] Command error rate: <5%

### Security Metrics
- [ ] Zero authentication bypasses
- [ ] Zero injection attacks successful
- [ ] Rate limit effectiveness: <1% over-limit
- [ ] Audit log integrity: 100% verifiable

### Technical Metrics
- [ ] Command latency: <100ms p99
- [ ] Epoch settlement: <5 seconds
- [ ] Session cleanup: 100% of expired sessions
- [ ] Uptime: >99.5% during event

---

## Appendix A: Command Reference (Updated)

### New Commands

```bash
# Glossary
glossary                    # List all terms by category
glossary <term>             # Show detailed definition
glossary search <query>     # Fuzzy search terms

# Onboarding
checklist                   # Show pre-game checklist
checklist skip              # Skip to arena (if allowed)

# Demo (when in demo mode)
demo reset                  # Reset demo state
demo speed <1-10>           # Adjust simulation speed
demo opponents              # Show AI opponent strategies
```

### Updated Commands

```bash
# Forecast (with feedback)
forecast submit --protocol DriftSwap --ev 180 --sd 95
# Response: [act] Forecast submitted | protocol: DriftSwap | cost: 0.001 AT | position: 3/47

# Market (with feedback)
market bid --item OracleQuerySlot --bid 18
# Response: [act] Bid placed | item: OracleQuerySlot | bid: 18 MT | current_high: 15 MT
```

---

## Appendix B: File Changes Summary

### New Files to Create

| File | Purpose | Lines (est) |
|------|---------|-------------|
| `pkg/glossary/glossary.go` | Term definitions and lookup | 300 |
| `pkg/fuzzy/fuzzy.go` | Fuzzy matching algorithm | 100 |
| `pkg/audit/audit.go` | Hash-chained audit log | 200 |
| `cmd/server/demo.go` | Demo mode initialization | 150 |
| `cmd/server/onboarding.go` | Onboarding view | 100 |

### Files to Modify

| File | Changes | Lines (est) |
|------|---------|-------------|
| `cmd/server/main.go` | Add new views, feedback, animation | +300 |
| `pkg/sessions/sessions.go` | Constant-time comparison | +10 |
| `pkg/validation/validation.go` | IP rate limiting | +50 |

---

## Appendix C: Risk Mitigation

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Scoring disputes | Medium | High | Publish rules 2 weeks early, add detailed logs |
| Game imbalance | Medium | Medium | Run 2-hour beta with 20 testers |
| Payment delays | Medium | High | Manual verification as backup |
| Scale issues | Low | High | Load test at 150% capacity |
| Security breach | Low | Critical | Penetration test before launch |

---

## Revision History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 4.0 | 2026-01-04 | Claude | Initial feature upgrade plan post-security |

---

## Implementation Playbook (DB + Payments + Scoring)

### Postgres migration
- **Schema** (example)
  - teams(id text primary key, name text, email text, status text, created_at timestamptz)
  - wallet_bindings(team_id text primary key references teams(id), wallet text, status text, method text, reference text, bound_at timestamptz, verified_at timestamptz, verified_by text)
  - sessions(id text primary key, team_id text references teams(id), token text, ip text, created_at timestamptz, last_activity timestamptz, expires_at timestamptz, status text)
  - ledger(id uuid primary key, team_id text references teams(id), token text, delta int, balance_at int, balance_mt int, reason text, ref text, created_at timestamptz)
  - bounties(id text primary key, title text, reward_mt int, metric text, status text, created_at timestamptz, closes_at timestamptz)
  - bounty_submissions(id uuid primary key, bounty_id text references bounties(id), team_id text references teams(id), score numeric, payload jsonb, verified bool, created_at timestamptz)
  - duel_queue(id serial primary key, team_id text references teams(id), entry_mt int, queued_at timestamptz)
  - protocol_outcomes(id serial primary key, epoch int, name text, value numeric, pool int, share numeric, created_at timestamptz)
- **Deps**: add `github.com/jackc/pgx/v5/stdlib` to go.mod (database/sql driver).
- **Storage layer**: create `pkg/storage/pg.go` with repos for teams, sessions, wallets, ledger, bounties, duels. Replace JSON managers with interface-based implementations; dual-write if needed during transition.
- **Migrations**: ship `schema.sql` and a `make migrate` (or embed migrate). Gate usage via `DB_URL`.

### On-chain ETH payment monitoring
- **Deps**: add `github.com/ethereum/go-ethereum`.
- **Config**: extend ChainConfig with EntryFeeUSD, Receiver, Confirmations, StartBlock.
- **Monitor loop**: dial RPC, poll logs for `to=receiver` with value tolerance; check `from` if provided; require N confirmations. On match, mark wallet binding verified, store tx hash, log to audit.
- **Fallback**: keep `payment simulate` for non-prod/offline runs.

### Protocol simulators & scoring
- **Protocols**: create per-protocol simulators (driftswap, vaultlend, hopgate, mintpark) that process `act` commands and track state (depth/utilization/etc.). At settle, compute outcomes for scoring + audit.
- **Scoring**: replace placeholder with proper log score for forecasts; GameScore from pool share and protocol outcomes; Cost is summed spend. Persist outcomes per epoch (protocol_outcomes).
- **Actions**: write outcomes and scores to DB for replay/disputes.

### Migration steps
1) Wire storage chooser: if `DB_URL` is set, use Postgres repos; else JSON.
2) Add pgx driver, implement repos, and run `schema.sql`.
3) Implement go-ethereum payment monitor and gate behind `ETH_RPC_URL`.
4) Replace placeholder simulators with real protocol logic; update scoring to use real outcomes.

### Immediate Next Steps (dev queue)
- Ship `schema.sql` migrations for teams, sessions, wallet_bindings, wallet_operations, ledger, bounties, duels, protocol_outcomes.
- Backfill CLI/ops docs for `DB_URL` + schema bootstrapping; add health check for store connectivity.
- Replace protocol simulator placeholders with real stateful logic and integrate scoring engine outputs into settlement.
- Wire overlay/spectator feed to actual scoring and leaderboard data once scoring is real.
- Harden payments: implement ETH monitor (Base) and hook `payment quote/status/verify` to on-chain checks.

---

*This document is the authoritative source for LuckHack feature planning. Update as implementation progresses.*
