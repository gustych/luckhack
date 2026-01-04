# LuckHack Feature Upgrade Plan v5

> **Last Updated:** 2026-01-04
> **Focus:** AI Agent Integration, Critical Bug Fixes, Game Engine Completion
> **Status:** Active Development

---

## Executive Summary

LuckHack v4 completed its security foundation but analysis reveals critical gaps blocking MVP. This v5 plan addresses:

1. **Critical Bug Fixes** (blocking for production) - 1/7 done
2. **Game Engine Completion** (blocking for gameplay)
3. **AI Agent Integration** (new paid feature for teams/solos)
4. **UI/UX Consistency** (cross-interface improvements)
5. **Dual-Audience Communication** (NEW) - ✅ COMPLETE
6. **Deferred Features** (moved from v4)

**Completion Status:** ~40% toward MVP

**Today's Progress (2026-01-04):**
- ✅ Fixed duel match ID generation bug
- ✅ Enhanced glossary with 30 dual-layer terms (Plain/Technical/Analogy)
- ✅ Created `pkg/ui/` package with feedback, indicators, and display modes
- ✅ Added Phase 3.5: Dual-Audience Communication (complete)
- ✅ Web TUI demo now mirrors SSH TUI: onboarding view + hotkey (`o`), glossary command stub, and LuckHack Live broadcast/casters card above output (no spectator count in demo)
  - Added opening ASCII loader/progress overlay to TUI demo (tap-to-enter). Remaining: ensure deploy to demo.luckhack.ch mirrors SSH experience.

---

## Technical Directive: Architecture Refactor (v2.0)

Target: `luckhack/ssh-server` — Decouple game logic from TUI rendering for testability, persistence, and hot-swappable config.

- [x] Create `configs/game_rules.json` with protocol pools/EV/SD, start balances, gas base; load via `pkg/game/config.go` into `GameConfig` (disk-first, fallback default JSON).
- [x] Add `pkg/game/engine.go` + `types.go`: hold epoch state, protocols, actions/forecasts; expose pure methods (`SubmitForecast`, `ExecuteAction`, etc.) and `Hydrate(repo, teamID)` to replay DB actions.
- [x] Introduce command pattern in `pkg/commands/`: define `command.go` interfaces, `registry.go`, and handlers for `forecast` and `act`; handlers use `Context{TeamID, SessionID, GameState, Ledger,...}` and return `CommandResult`.
- [x] Rewire `cmd/server/main.go` toward view-only: loads game config, builds game state per session (with hydration), sets up command registry, and dispatches to handlers; handlers now cover forecast/act/market/duels/bounties/wallet/payment/ledger/status/help/session/team/view/clear/glossary/admin (admin gated via env + safe path backup/restore).
- [~] Persistence/hydration: on session start, load game state from storage (protocol actions/outcomes) so restarts keep shares/actions visible. **Status:** improved — `GameState.HydrateActions` replays actions up to current epoch; `HydrateOutcomes` applies stored pool/share/actions for prior epoch when available. Still best-effort (depends on stored outcomes quality).
- [x] Tests: add `go test ./pkg/commands/...` to validate command parsing/validation without TUI; ensure changing `game_rules.json` changes runtime behavior (configurable).

---

## What Was Completed in v4

| Feature | Status | Location |
|---------|--------|----------|
| Team Registration | Complete | `pkg/teams/teams.go` (374 lines) |
| Session Management | Complete | `pkg/sessions/sessions.go` (618 lines) |
| Wallet Binding | Complete | `pkg/wallets/wallets.go` (701 lines) |
| Input Validation | Complete | `pkg/validation/validation.go` (546 lines) |
| Postgres Storage | Complete | `pkg/storage/pg.go` (768 lines) |
| Schema + Migrations | Complete | `pkg/db/schema.sql` (141 lines) |
| AT/MT Ledger | Complete | `pkg/ledger/ledger.go` (457 lines) |
| Glossary System | Complete | `pkg/glossary/glossary.go` (235 lines) |
| Fuzzy Matching | Complete | `pkg/fuzzy/fuzzy.go` (129 lines) |
| Protocol Sims | Stub | `pkg/protocols/sim.go` (placeholders only) |
| Scoring Engine | Complete | `pkg/scoring/scoring.go` (not integrated) |

---

## Phase 0: Critical Bug Fixes (IMMEDIATE)

### 0.1 Invalid Duel Match ID Generation (HIGH) ✅ FIXED

**File:** `pkg/duel/duel.go:75-76`

**Was (Broken):**
```go
ID: "duel_" + time.Now().Format("150405") + "_" + string(rune(q.nextMatchID)),
```

**Problem:** `string(rune(1))` produces unprintable `\x01`, not `"1"`.

**Fixed To:**
```go
ID: fmt.Sprintf("duel_%s_%d", time.Now().Format("150405"), q.nextMatchID),
```

**Status:** FIXED (2026-01-04) | Tests pass

---

### 0.2 Admin Commands Access Control (HIGH) ✅ FIXED 2026-01-04

**File:** `cmd/server/main.go:1418-1484`

**Problem:** Any authenticated user can run `admin backup` and `admin restore`.

**Fix:**
```go
// Add admin check at start of handleAdmin
func (m *model) handleAdmin(parts []string) {
    // Check if user is admin (by team ID or SSH key fingerprint)
    if !m.isAdmin() {
        m.addLog("err", "Admin access denied", "bad")
        return
    }
    // ... existing code
}

func (m *model) isAdmin() bool {
    // Option 1: Check against admin team IDs from env
    adminTeams := strings.Split(os.Getenv("ADMIN_TEAM_IDS"), ",")
    for _, id := range adminTeams {
        if m.teamID == strings.TrimSpace(id) {
            return true
        }
    }
    return false
}
```

**Effort:** 30 minutes | **Impact:** Prevents unauthorized state manipulation

---

### 0.3 Path Traversal in Backup/Restore (HIGH) ✅ FIXED 2026-01-04

**File:** `cmd/server/main.go:1431-1462`

**Problem:** `--file` flag allows arbitrary file read/write.

**Fix:**
```go
func sanitizeBackupPath(file string) (string, error) {
    // Only allow files in designated backup directory
    backupDir := os.Getenv("BACKUP_DIR")
    if backupDir == "" {
        backupDir = "./backups"
    }

    // Clean the path and ensure it's within backup directory
    clean := filepath.Clean(file)
    if filepath.IsAbs(clean) || strings.Contains(clean, "..") {
        return "", fmt.Errorf("invalid backup path: must be relative filename")
    }

    return filepath.Join(backupDir, clean), nil
}
```

**Effort:** 30 minutes | **Impact:** Prevents arbitrary file access

---

### 0.4 Race Condition in IsPaymentVerified (MEDIUM) ✅ FIXED 2026-01-04

**File:** `pkg/wallets/wallets.go:428-446`

**Problem:** Lock acquired after store nil check.

**Fix:**
```go
func (r *Registry) IsPaymentVerified(teamID string) bool {
    r.mu.RLock()
    defer r.mu.RUnlock()

    if r.store != nil {
        binding, err := r.store.GetByTeamID(context.Background(), teamID)
        if err == nil {
            return binding.Status == "verified"
        }
    }
    // ... fallback to in-memory
}
```

**Effort:** 15 minutes | **Impact:** Prevents race conditions during store switch

---

### 0.5 Ledger Balance Atomicity (MEDIUM) ✅ FIXED 2026-01-04

**File:** `pkg/ledger/ledger.go:269-312`

**Problem:** Balance check and append are not atomic in Postgres.

**Fix:** Use database transaction with row locking:
```go
func (r *Registry) applyDelta(teamID string, token Token, delta int, reason, ref string) (Entry, error) {
    if r.store != nil {
        r.mu.Lock()
        defer r.mu.Unlock()

        ctx := context.Background()
        // Use transaction with FOR UPDATE lock
        return r.store.AppendWithLock(ctx, teamID, string(token), delta, reason, ref)
    }
    // ... existing in-memory logic
}
```

**Effort:** 2 hours | **Impact:** Prevents overdraft race conditions

---

### 0.6 Constant-Time Token Comparison (MEDIUM) ✅ FIXED 2026-01-04

**File:** `pkg/sessions/sessions.go`

**Problem:** Token comparison vulnerable to timing attacks.

**Fix:**
```go
import "crypto/subtle"

func (m *Manager) GetByToken(token string) (*Session, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()

    for _, session := range m.sessions {
        if subtle.ConstantTimeCompare([]byte(session.Token), []byte(token)) == 1 {
            return session, nil
        }
    }
    return nil, ErrSessionNotFound
}
```

**Effort:** 15 minutes | **Impact:** Security hardening

---

### 0.7 Missing Rollback for teamSessions (LOW) ✅ FIXED 2026-01-04

**File:** `pkg/sessions/sessions.go:170-179`

**Fix:**
```go
if err := m.saveUnlocked(); err != nil {
    // Rollback all changes
    delete(m.sessions, sessionID)
    delete(m.tokenIndex, token)
    // Add missing rollback:
    sessions := m.teamSessions[teamID]
    m.teamSessions[teamID] = sessions[:len(sessions)-1]
    return nil, err
}
```

**Effort:** 10 minutes | **Impact:** Data consistency

---

### 0.8 First-Login OTP path (UX) ✅ ADDED 2026-01-04

**Files:** `pkg/teams/teams.go`, `cmd/server/main.go`, `cmd/register/main.go`, `pkg/db/schema.sql`

**What changed:**
- Teams now have a one-time `login_token`.
- SSH server allows password/keyboard-interactive auth with `<team_id> + login_token` for the first login; key auth remains unchanged.
- Registration CLI prints the OTP so users can enter immediately, then add their SSH key in-session (`team add-key`) and rotate/clear the token.
- Postgres schema updated to persist `login_token`.

**Impact:** Removes the “must pre-register a key” blocker; smoother onboarding without shipping private keys.

---

## Phase 1: Game Engine Completion (BLOCKING)

### 1.1 Epoch Settlement Logic (CRITICAL)
**Status:** PROGRESSING — Global epoch/phase manager live; settlement uses the new `epoch.Settler` to score, persist outcomes/actions (when DB enabled), award MT via ledger, and append leaderboard rows (schema + repo added). SSH leaderboard view now reads from the DB when available; web demo parity pending.

**Problem:** No epoch/phase management exists. The scoring engine is complete but has nothing to trigger it.

**New File:** `pkg/epoch/epoch.go`

```go
package epoch

import (
    "context"
    "sync"
    "time"
)

type Phase string

const (
    PhaseForecast Phase = "FORECAST"
    PhaseAction   Phase = "ACTION"
    PhaseSettle   Phase = "SETTLE"
)

type Manager struct {
    mu            sync.RWMutex
    currentEpoch  int
    currentPhase  Phase
    phaseEnd      time.Time
    phaseDuration map[Phase]time.Duration

    onPhaseChange func(epoch int, phase Phase)
    onEpochEnd    func(epoch int)

    store         storage.ProtocolOutcomeRepository
}

type Config struct {
    ForecastDuration time.Duration // e.g., 10 minutes
    ActionDuration   time.Duration // e.g., 5 minutes
    SettleDuration   time.Duration // e.g., 2 minutes
}

func NewManager(cfg Config, store storage.ProtocolOutcomeRepository) *Manager {
    return &Manager{
        currentEpoch: 1,
        currentPhase: PhaseForecast,
        phaseDuration: map[Phase]time.Duration{
            PhaseForecast: cfg.ForecastDuration,
            PhaseAction:   cfg.ActionDuration,
            PhaseSettle:   cfg.SettleDuration,
        },
        store: store,
    }
}

func (m *Manager) Start(ctx context.Context) {
    m.phaseEnd = time.Now().Add(m.phaseDuration[m.currentPhase])

    ticker := time.NewTicker(1 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            m.tick()
        }
    }
}

func (m *Manager) tick() {
    m.mu.Lock()
    defer m.mu.Unlock()

    if time.Now().Before(m.phaseEnd) {
        return
    }

    // Phase transition
    switch m.currentPhase {
    case PhaseForecast:
        m.currentPhase = PhaseAction
    case PhaseAction:
        m.currentPhase = PhaseSettle
    case PhaseSettle:
        // Epoch complete, trigger settlement
        if m.onEpochEnd != nil {
            go m.onEpochEnd(m.currentEpoch)
        }
        m.currentEpoch++
        m.currentPhase = PhaseForecast
    }

    m.phaseEnd = time.Now().Add(m.phaseDuration[m.currentPhase])

    if m.onPhaseChange != nil {
        go m.onPhaseChange(m.currentEpoch, m.currentPhase)
    }
}

func (m *Manager) CurrentState() (epoch int, phase Phase, remaining time.Duration) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    return m.currentEpoch, m.currentPhase, time.Until(m.phaseEnd)
}
```

**Effort:** 2 days | **Impact:** Enables actual gameplay

---

### 1.2 Scoring Engine Integration

**Problem:** `pkg/scoring/scoring.go` exists but is not called during settlement.

**Integration Point:** `pkg/epoch/settle.go`

```go
package epoch

import (
    "context"
    "luckhack-ssh/pkg/scoring"
    "luckhack-ssh/pkg/storage"
)

type Settler struct {
    teams     storage.TeamRepository
    ledger    storage.LedgerRepository
    outcomes  storage.ProtocolOutcomeRepository
    scorer    *scoring.Engine
}

func (s *Settler) SettleEpoch(ctx context.Context, epoch int, protocolOutcomes map[string]float64) error {
    // 1. Get all teams with forecasts this epoch
    teams, err := s.teams.List(ctx)
    if err != nil {
        return err
    }

    // 2. Score each team
    var results []scoring.Result
    for _, team := range teams {
        forecast := s.getForecast(ctx, team.ID, epoch)
        if forecast == nil {
            continue
        }

        result := s.scorer.Score(scoring.Input{
            Forecast: *forecast,
            Actual:   protocolOutcomes,
        })
        results = append(results, result)
    }

    // 3. Rank and distribute prizes
    ranked := s.scorer.Rank(results)

    // 4. Credit winnings to ledger
    for _, r := range ranked {
        if r.Prize > 0 {
            s.ledger.Append(ctx, &storage.LedgerEntry{
                TeamID: r.TeamID,
                Token:  "MT",
                Delta:  r.Prize,
                Reason: fmt.Sprintf("epoch_%d_prize_rank_%d", epoch, r.Rank),
            })
        }
    }

    // 5. Record outcomes for audit
    for name, value := range protocolOutcomes {
        s.outcomes.Record(ctx, &storage.ProtocolOutcome{
            Epoch: epoch,
            Name:  name,
            Value: value,
        })
    }

    return nil
}
```

**Effort:** 1 day | **Impact:** Makes scoring meaningful

---

### 1.3 Real Protocol State (ENHANCED)

**Problem:** Current simulators are deterministic placeholders.

**Enhancement:** `pkg/protocols/state.go`

```go
package protocols

import (
    "sync"
    "time"
)

type ProtocolState struct {
    mu sync.RWMutex

    // DriftSwap state
    DriftSwapDepth     float64 // Current liquidity depth
    DriftSwapSpread    float64 // Current bid-ask spread
    DriftSwapVolume24h float64 // 24h volume

    // VaultLend state
    VaultLendUtil      float64 // Utilization rate 0-1
    VaultLendAPY       float64 // Current APY
    VaultLendTVL       float64 // Total value locked

    // HopGate state
    HopGateBridgeQueue int     // Pending bridge transactions
    HopGateLatency     time.Duration

    // MintPark state
    MintParkFloorPrice float64
    MintParkListings   int

    lastUpdate time.Time
}

// ApplyAction modifies protocol state based on team action
func (s *ProtocolState) ApplyAction(protocol string, action Action) Effect {
    s.mu.Lock()
    defer s.mu.Unlock()

    switch protocol {
    case "DriftSwap":
        // Large trades impact spread
        if action.Size > s.DriftSwapDepth*0.1 {
            s.DriftSwapSpread *= 1.05 // 5% spread increase
        }
        s.DriftSwapVolume24h += action.Size
        return Effect{
            Cost:     action.Size * s.DriftSwapSpread,
            Slippage: s.DriftSwapSpread,
        }
    // ... other protocols
    }
    return Effect{}
}

// Tick advances protocol state (called every second)
func (s *ProtocolState) Tick() {
    s.mu.Lock()
    defer s.mu.Unlock()

    // Mean reversion on spread
    s.DriftSwapSpread = s.DriftSwapSpread*0.99 + 0.001*0.01

    // Utilization affects APY
    s.VaultLendAPY = 0.02 + s.VaultLendUtil*0.15

    s.lastUpdate = time.Now()
}
```

**Effort:** 3 days | **Impact:** Makes gameplay strategic

---

## Phase 2: AI Agent Integration (NEW FEATURE)

### 2.1 Overview

Add AI agent capabilities as a **paid feature** for teams and solo players. AI agents can:
- Analyze protocol state and suggest optimal forecasts
- Auto-execute strategies during ACTION phase
- Provide real-time market commentary

**Pricing Model:**
| Tier | MT Cost/Epoch | Capabilities |
|------|---------------|--------------|
| Suggest | 5 MT | Get AI forecast suggestions (no auto-execute) |
| Assist | 15 MT | Suggestions + auto-execute up to 3 actions |
| Autopilot | 50 MT | Full autonomous play for the epoch |

### 2.2 Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     AI Agent Architecture                        │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  Team SSH Session          AI Agent Service         Claude API  │
│       │                          │                      │       │
│       │  1. ai suggest           │                      │       │
│       │─────────────────────────>│                      │       │
│       │                          │  2. Build context    │       │
│       │                          │  (protocol state,    │       │
│       │                          │   team history,      │       │
│       │                          │   leaderboard)       │       │
│       │                          │                      │       │
│       │                          │  3. Stream request   │       │
│       │                          │─────────────────────>│       │
│       │                          │                      │       │
│       │                          │  4. Stream response  │       │
│       │  5. Stream to terminal   │<─────────────────────│       │
│       │<─────────────────────────│                      │       │
│       │                          │                      │       │
│       │  6. ai approve <id>      │                      │       │
│       │─────────────────────────>│                      │       │
│       │                          │  7. Execute action   │       │
│       │  8. Action result        │                      │       │
│       │<─────────────────────────│                      │       │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 2.3 Implementation

**New File:** `pkg/ai/agent.go`

```go
package ai

import (
    "context"
    "fmt"
    "io"

    "github.com/anthropics/anthropic-sdk-go"
    "github.com/anthropics/anthropic-sdk-go/option"
)

type Agent struct {
    client   *anthropic.Client
    model    string
    maxTokens int
}

type SuggestRequest struct {
    TeamID        string
    CurrentEpoch  int
    CurrentPhase  string
    TimeRemaining int // seconds
    ProtocolState map[string]ProtocolSnapshot
    TeamForecasts map[string]Forecast
    Leaderboard   []LeaderboardEntry
    ATBalance     int
    MTBalance     int
}

type Suggestion struct {
    ID          string
    Type        string // "forecast", "action", "hold"
    Protocol    string
    Command     string // Full command to execute
    Reasoning   string
    Confidence  float64
    EstimatedEV float64
}

func NewAgent(apiKey string) *Agent {
    return &Agent{
        client:    anthropic.NewClient(option.WithAPIKey(apiKey)),
        model:     "claude-sonnet-4-20250514",
        maxTokens: 1024,
    }
}

func (a *Agent) Suggest(ctx context.Context, req SuggestRequest, stream io.Writer) ([]Suggestion, error) {
    prompt := a.buildPrompt(req)

    // Stream response to terminal
    resp, err := a.client.Messages.New(ctx, anthropic.MessageNewParams{
        Model:     anthropic.F(a.model),
        MaxTokens: anthropic.Int(a.maxTokens),
        System: anthropic.F([]anthropic.TextBlockParam{{
            Type: anthropic.F(anthropic.TextBlockParamTypeText),
            Text: anthropic.String(systemPrompt),
        }}),
        Messages: anthropic.F([]anthropic.MessageParam{{
            Role: anthropic.F(anthropic.MessageParamRoleUser),
            Content: anthropic.F([]anthropic.ContentBlockParamUnion{
                anthropic.TextBlockParam{
                    Type: anthropic.F(anthropic.TextBlockParamTypeText),
                    Text: anthropic.String(prompt),
                },
            }),
        }}),
        Stream: anthropic.Bool(true),
    })
    if err != nil {
        return nil, err
    }

    // Parse suggestions from response
    return a.parseSuggestions(resp)
}

var systemPrompt = `You are a LuckHack tournament AI assistant. Your role is to analyze protocol state and suggest optimal forecasts and actions.

GAME RULES:
- Forecasts predict protocol outcome values (EV) with uncertainty (SD)
- Scoring uses log-likelihood: accurate narrow predictions score highest
- GameScore = ForecastScore - Cost - Risk penalty
- Cost comes from gas fees and slippage on actions
- Actions affect protocol state (e.g., large trades increase spread)

OUTPUT FORMAT:
Return suggestions as JSON array:
[
  {
    "type": "forecast",
    "protocol": "DriftSwap",
    "command": "forecast submit --protocol DriftSwap --ev 185 --sd 12",
    "reasoning": "Current depth suggests low volatility, narrow SD justified",
    "confidence": 0.75,
    "estimated_ev": 45
  }
]

Be concise. Prioritize high-confidence, low-cost suggestions.`

func (a *Agent) buildPrompt(req SuggestRequest) string {
    return fmt.Sprintf(`
CURRENT STATE:
- Epoch: %d, Phase: %s, Time remaining: %ds
- Your AT balance: %d, MT balance: %d

PROTOCOL STATE:
%s

YOUR CURRENT FORECASTS:
%s

LEADERBOARD (top 5):
%s

What actions do you recommend?`,
        req.CurrentEpoch, req.CurrentPhase, req.TimeRemaining,
        req.ATBalance, req.MTBalance,
        formatProtocolState(req.ProtocolState),
        formatForecasts(req.TeamForecasts),
        formatLeaderboard(req.Leaderboard),
    )
}
```

### 2.4 SSH Command Integration

**Add to:** `cmd/server/main.go`

```go
case "ai":
    m.handleAI(parts)

func (m *model) handleAI(parts []string) {
    if len(parts) < 2 {
        m.addLog("err", "Usage: ai suggest | ai approve <id> | ai status | ai autopilot", "bad")
        return
    }

    // Check MT balance for AI tier
    tier := m.getAITier(parts)
    cost := m.getAICost(tier)

    if m.mtBalance < cost {
        m.addLog("err", fmt.Sprintf("Insufficient MT. %s tier costs %d MT, you have %d", tier, cost, m.mtBalance), "bad")
        return
    }

    switch parts[1] {
    case "suggest":
        // Deduct MT
        m.deductMT(cost, "ai_suggest")

        // Build request from current state
        req := ai.SuggestRequest{
            TeamID:        m.teamID,
            CurrentEpoch:  m.epochManager.CurrentEpoch(),
            CurrentPhase:  string(m.epochManager.CurrentPhase()),
            TimeRemaining: int(m.epochManager.TimeRemaining().Seconds()),
            ProtocolState: m.protocolState.Snapshot(),
            TeamForecasts: m.getTeamForecasts(),
            Leaderboard:   m.getLeaderboard(),
            ATBalance:     m.atBalance,
            MTBalance:     m.mtBalance,
        }

        m.addLog("info", "AI analyzing... (streaming)", "ok")

        // Stream to output panel
        suggestions, err := m.aiAgent.Suggest(context.Background(), req, m.outputWriter)
        if err != nil {
            m.addLog("err", fmt.Sprintf("AI error: %v", err), "bad")
            return
        }

        // Store suggestions for approval
        m.pendingSuggestions = suggestions
        for i, s := range suggestions {
            m.addLog("ai", fmt.Sprintf("[%d] %s: %s (conf: %.0f%%)", i+1, s.Type, s.Command, s.Confidence*100), "ok")
        }
        m.addLog("info", "Use 'ai approve <number>' to execute a suggestion", "ok")

    case "approve":
        if len(parts) < 3 {
            m.addLog("err", "Usage: ai approve <suggestion_number>", "bad")
            return
        }
        idx, _ := strconv.Atoi(parts[2])
        if idx < 1 || idx > len(m.pendingSuggestions) {
            m.addLog("err", "Invalid suggestion number", "bad")
            return
        }

        suggestion := m.pendingSuggestions[idx-1]
        m.addLog("info", fmt.Sprintf("Executing: %s", suggestion.Command), "ok")

        // Execute the suggested command
        m.executeCommand(suggestion.Command)

    case "autopilot":
        if tier != "autopilot" {
            m.addLog("err", "Autopilot requires 50 MT per epoch", "bad")
            return
        }
        m.autopilotEnabled = true
        m.addLog("ok", "Autopilot enabled for this epoch. AI will act automatically.", "ok")

    case "status":
        m.addLog("info", fmt.Sprintf("AI tier: %s, Autopilot: %v, Pending suggestions: %d",
            tier, m.autopilotEnabled, len(m.pendingSuggestions)), "ok")
    }
}
```

### 2.5 Autopilot Loop

```go
// Add to epoch phase change handler
func (m *model) onPhaseChange(epoch int, phase Phase) {
    if !m.autopilotEnabled {
        return
    }

    if phase == PhaseAction {
        // AI automatically executes during action phase
        go m.runAutopilot(epoch)
    }
}

func (m *model) runAutopilot(epoch int) {
    m.addLog("ai", "Autopilot: Analyzing optimal actions...", "ok")

    req := m.buildAIRequest()
    suggestions, err := m.aiAgent.Suggest(context.Background(), req, m.outputWriter)
    if err != nil {
        m.addLog("err", fmt.Sprintf("Autopilot error: %v", err), "bad")
        return
    }

    // Execute top 3 highest confidence suggestions
    sort.Slice(suggestions, func(i, j int) bool {
        return suggestions[i].Confidence > suggestions[j].Confidence
    })

    for i, s := range suggestions[:min(3, len(suggestions))] {
        if s.Confidence < 0.6 {
            m.addLog("ai", fmt.Sprintf("Skipping low-confidence suggestion: %s", s.Command), "warn")
            continue
        }
        m.addLog("ai", fmt.Sprintf("Autopilot [%d/3]: %s", i+1, s.Command), "ok")
        m.executeCommand(s.Command)
        time.Sleep(500 * time.Millisecond) // Rate limit
    }

    m.addLog("ai", "Autopilot: Action phase complete", "ok")
}
```

### 2.6 Configuration

**Environment Variables:**
```bash
# .env.ai
ANTHROPIC_API_KEY=sk-ant-...
AI_MODEL=claude-sonnet-4-20250514
AI_MAX_TOKENS=1024
AI_SUGGEST_COST_MT=5
AI_ASSIST_COST_MT=15
AI_AUTOPILOT_COST_MT=50
AI_RATE_LIMIT_PER_EPOCH=10  # Max AI calls per team per epoch
```

### 2.7 Acceptance Criteria

- [ ] `ai suggest` streams AI analysis to terminal
- [ ] `ai approve <n>` executes suggested command
- [ ] `ai autopilot` enables autonomous play for epoch
- [ ] MT deducted before AI call
- [ ] Rate limiting prevents abuse (max 10 calls/epoch)
- [ ] AI suggestions logged for audit
- [ ] Autopilot respects phase boundaries
- [ ] Solo players (team of 1) can use all AI features

**Effort:** 5 days | **Impact:** Major differentiator, revenue stream

---

## Phase 3: UI/UX Consistency Fixes

### 3.1 Wire Glossary Command to SSH

**Problem:** `pkg/glossary/glossary.go` exists but not integrated.

**Add to:** `cmd/server/main.go`

```go
case "glossary":
    m.handleGlossary(parts)

func (m *model) handleGlossary(parts []string) {
    if len(parts) == 1 {
        // List all terms by category
        categories := glossary.ListCategories()
        for _, cat := range categories {
            m.addLog("info", fmt.Sprintf("=== %s ===", cat), "ok")
            for _, term := range glossary.ListByCategory(cat) {
                m.addLog("info", fmt.Sprintf("  %s: %s", term.Name, term.Short), "ok")
            }
        }
        return
    }

    if parts[1] == "search" && len(parts) > 2 {
        query := strings.Join(parts[2:], " ")
        matches := glossary.Search(query)
        for _, term := range matches {
            m.addLog("info", fmt.Sprintf("%s: %s", term.Name, term.Short), "ok")
        }
        return
    }

    // Show specific term
    term, ok := glossary.Get(parts[1])
    if !ok {
        m.addLog("err", fmt.Sprintf("Term not found: %s", parts[1]), "bad")
        return
    }

    m.addLog("info", fmt.Sprintf("=== %s ===", term.Name), "ok")
    m.addLog("info", term.Long, "ok")
    if len(term.Examples) > 0 {
        m.addLog("info", "Examples:", "ok")
        for _, ex := range term.Examples {
            m.addLog("info", fmt.Sprintf("  - %s", ex), "ok")
        }
    }
    if len(term.RelatedTo) > 0 {
        m.addLog("info", fmt.Sprintf("Related: %s", strings.Join(term.RelatedTo, ", ")), "ok")
    }
}
```

**Effort:** 1 hour | **Impact:** Better onboarding

---

### 3.2 Add Onboarding View to SSH

**Problem:** TUI browser has onboarding checklist, SSH does not.

**Add to:** `cmd/server/main.go`

```go
func (m *model) renderOnboarding() string {
    var sb strings.Builder

    title := lipgloss.NewStyle().
        Bold(true).
        Foreground(colorAccent).
        Render("PRE-GAME CHECKLIST")

    sb.WriteString(title + "\n\n")

    checks := []struct {
        name    string
        done    bool
        command string
    }{
        {"Team registered", m.teamID != "", "Already done via SSH key"},
        {"Session active", m.sessionActive, "You're connected!"},
        {"Wallet bound", m.walletBound, "wallet bind <address>"},
        {"Payment verified", m.paymentVerified, "payment quote → send ETH"},
        {"Read the rules", m.hasViewedHelp, "Press ? or type 'help'"},
    }

    allDone := true
    for _, c := range checks {
        icon := "[ ]"
        style := lipgloss.NewStyle().Foreground(colorMuted)
        if c.done {
            icon = "[✓]"
            style = lipgloss.NewStyle().Foreground(colorSuccess)
        } else {
            allDone = false
        }
        sb.WriteString(style.Render(fmt.Sprintf("%s %s\n", icon, c.name)))
        sb.WriteString(lipgloss.NewStyle().Foreground(colorMuted).Render(
            fmt.Sprintf("    → %s\n\n", c.command)))
    }

    if allDone {
        sb.WriteString(lipgloss.NewStyle().Foreground(colorAccent).Bold(true).Render(
            "\n🎮 You're ready to play! Press 'a' to view the arena.\n"))
    } else {
        sb.WriteString(lipgloss.NewStyle().Foreground(colorWarning).Render(
            "\n⚠️  Complete all items above before gameplay begins.\n"))
    }

    return sb.String()
}
```

**Effort:** 2 hours | **Impact:** Consistent onboarding experience

---

### 3.3 Animated Phase Countdown

**Problem:** SSH shows text-only countdown, TUI has animated spinner.

**Add to:** `cmd/server/main.go` View() method:

```go
func (m *model) renderAnimatedCountdown() string {
    epoch, phase, remaining := m.epochManager.CurrentState()

    mins := int(remaining.Minutes())
    secs := int(remaining.Seconds()) % 60

    // Spinner frames
    frames := []string{"◐", "◓", "◑", "◒"}
    frame := frames[time.Now().Second()%4]

    // Color based on urgency
    var style lipgloss.Style
    switch {
    case remaining < 30*time.Second:
        // Blinking red
        if time.Now().Second()%2 == 0 {
            style = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF0000")).Bold(true)
        } else {
            style = lipgloss.NewStyle().Foreground(lipgloss.Color("#880000"))
        }
    case remaining < 2*time.Minute:
        style = lipgloss.NewStyle().Foreground(colorWarning)
    default:
        style = lipgloss.NewStyle().Foreground(colorSuccess)
    }

    // Progress bar
    progressWidth := 20
    totalPhaseSeconds := m.epochManager.PhaseDuration(phase).Seconds()
    remainingSeconds := remaining.Seconds()
    filled := int(float64(progressWidth) * (1 - remainingSeconds/totalPhaseSeconds))

    progressBar := lipgloss.NewStyle().Foreground(colorAccent).Render(strings.Repeat("█", filled)) +
        lipgloss.NewStyle().Foreground(colorMuted).Render(strings.Repeat("░", progressWidth-filled))

    return fmt.Sprintf("%s %s %02d:%02d [%s]",
        style.Render(frame),
        style.Render(string(phase)),
        mins, secs,
        progressBar,
    )
}
```

**Effort:** 1 hour | **Impact:** Visual consistency, urgency feedback

---

### 3.4 Standardize Hotkeys

**Problem:** `o` means "overview" on web but "onboarding" in TUI.

**Standard Mapping:**
| Key | Function | All Interfaces |
|-----|----------|----------------|
| a | Arena/Main view | ✓ |
| f | Forecasts | ✓ |
| m | Market | ✓ |
| b | Bounties | ✓ |
| d | Duels | ✓ |
| l | Leaderboard | ✓ |
| g | Glossary | ✓ |
| o | Onboarding | ✓ (change web) |
| ? | Help | ✓ |
| : | Command bar | ✓ |

**Effort:** 30 minutes | **Impact:** Muscle memory consistency

---

## Phase 3.5: Dual-Audience Communication (NEW)

**Goal:** Make LuckHack accessible to non-stats people while keeping it intellectually engaging for quants.

**Design Principle:** Progressive disclosure with personality. Simple first, depth on demand.

---

### 3.5.1 Dual-Layer Glossary Enhancement

**Problem:** Current glossary is technical-first. Terms like "log-likelihood scoring" alienate newcomers.

**Solution:** Every term gets two explanations: Plain and Technical.

**File:** `pkg/glossary/glossary.go`

```go
type Term struct {
    Name        string
    Plain       string   // "What it means" - no jargon
    Technical   string   // "How it works" - full stats
    Analogy     string   // Real-world comparison
    Examples    []string
    RelatedTo   []string
    Category    string
}

var Glossary = map[string]Term{
    "ForecastScore": {
        Name:      "ForecastScore",
        Plain:     "How good your prediction was. Higher = you nailed it.",
        Technical: "Log-likelihood score: ln(φ((actual-EV)/SD)) where φ is the normal PDF. Rewards calibrated uncertainty.",
        Analogy:   "Like darts: hitting bullseye with confidence scores more than hitting it by luck.",
        Examples:  []string{
            "You predicted 180 ± 10, actual was 182 → Great score!",
            "You predicted 180 ± 5, actual was 190 → Overconfident, penalty.",
        },
        RelatedTo: []string{"EV", "SD", "GameScore"},
        Category:  "scoring",
    },
    "SD": {
        Name:      "SD (Standard Deviation)",
        Plain:     "How sure you are. Low SD = very confident. High SD = hedging your bets.",
        Technical: "Standard deviation of your predictive distribution. Determines score sensitivity to error.",
        Analogy:   "Weather forecast: 'Rain tomorrow' (low SD) vs 'Maybe rain this week' (high SD).",
        Examples:  []string{
            "SD of 5: You're saying 'I'm 95% sure the value will be within ±10'",
            "SD of 50: You're saying 'Could be anywhere in a wide range'",
        },
        RelatedTo: []string{"EV", "ForecastScore", "Confidence"},
        Category:  "forecasting",
    },
    "EV": {
        Name:      "EV (Expected Value)",
        Plain:     "Your best guess for what the number will be.",
        Technical: "Point estimate of the predicted distribution mean.",
        Analogy:   "If someone asks 'How many jellybeans in the jar?', your EV is your answer.",
        Examples:  []string{
            "Protocol shows 175. You think it'll go up slightly. EV = 180.",
        },
        RelatedTo: []string{"SD", "ForecastScore"},
        Category:  "forecasting",
    },
    "GameScore": {
        Name:      "GameScore",
        Plain:     "Your total performance: prediction skill minus costs minus risks taken.",
        Technical: "GameScore = ForecastScore - λ×Cost - ρ×Risk, where λ and ρ are penalty coefficients.",
        Analogy:   "Like poker: winning hands minus rake minus bad beats from overplaying.",
        Examples:  []string{
            "Great prediction (+50) but expensive trades (-20) = GameScore 30",
        },
        RelatedTo: []string{"ForecastScore", "Cost", "Risk"},
        Category:  "scoring",
    },
    "AT": {
        Name:      "AT (Action Tokens)",
        Plain:     "Your action budget. Spend these to do things in the game.",
        Technical: "Consumable resource for executing protocol actions. Replenishes each epoch.",
        Analogy:   "Like action points in a board game. Each move costs some.",
        Examples:  []string{
            "Submitting a forecast costs 0.1 AT",
            "Large trades cost more AT due to gas simulation",
        },
        RelatedTo: []string{"MT", "Cost"},
        Category:  "economy",
    },
    "MT": {
        Name:      "MT (Merit Tokens)",
        Plain:     "Your winnings and reputation. Earn these by doing well.",
        Technical: "Non-transferable score tokens. Accumulated from epoch prizes, bounties, and duel wins.",
        Analogy:   "Like frequent flyer miles. You earn them, spend them on perks, but can't sell them.",
        Examples:  []string{
            "Win an epoch → Earn MT based on rank",
            "Spend MT on AI agent features or duel entries",
        },
        RelatedTo: []string{"AT", "Prizes"},
        Category:  "economy",
    },
    "Epoch": {
        Name:      "Epoch",
        Plain:     "One round of the game. Make predictions, take actions, see results.",
        Technical: "Complete game cycle: FORECAST → ACTION → SETTLE phases with deterministic settlement.",
        Analogy:   "Like an inning in baseball. Everyone gets their turn, then we score.",
        Examples:  []string{
            "Epoch 5 just started. You have 10 minutes to forecast.",
        },
        RelatedTo: []string{"Phase", "Settlement"},
        Category:  "gameplay",
    },
    "Slippage": {
        Name:      "Slippage",
        Plain:     "The extra cost when your trade moves the market against you.",
        Technical: "Price impact from order size relative to available liquidity depth.",
        Analogy:   "Like buying concert tickets: first ones are cheap, last ones cost more.",
        Examples:  []string{
            "Small trade: 0.1% slippage. Whale trade: 2% slippage.",
        },
        RelatedTo: []string{"Cost", "Liquidity"},
        Category:  "trading",
    },
}
```

**Display Logic:**
```go
func (m *model) renderGlossaryTerm(term Term) string {
    var sb strings.Builder

    // Title
    sb.WriteString(titleStyle.Render(term.Name) + "\n\n")

    // Plain explanation (always shown first)
    sb.WriteString(labelStyle.Render("What it means: "))
    sb.WriteString(term.Plain + "\n\n")

    // Analogy (relatable hook)
    if term.Analogy != "" {
        sb.WriteString(labelStyle.Render("Think of it like: "))
        sb.WriteString(accentStyle.Render(term.Analogy) + "\n\n")
    }

    // Examples
    if len(term.Examples) > 0 {
        sb.WriteString(labelStyle.Render("Examples:\n"))
        for _, ex := range term.Examples {
            sb.WriteString("  • " + ex + "\n")
        }
        sb.WriteString("\n")
    }

    // Technical (for stats people, clearly marked)
    if m.expertMode {
        sb.WriteString(mutedStyle.Render("Technical: "))
        sb.WriteString(mutedStyle.Render(term.Technical) + "\n")
    } else {
        sb.WriteString(mutedStyle.Render("(Press 't' for technical details)") + "\n")
    }

    return sb.String()
}
```

**Effort:** 2 hours | **Impact:** Accessible onboarding

---

### 3.5.2 Plain-English Action Feedback

**Problem:** Current feedback is terse: `[ok] Forecast submitted`. Doesn't explain impact.

**Solution:** Every action gets a "What This Means" follow-up.

**Implementation:**

```go
type ActionFeedback struct {
    Status      string // ok, warn, bad
    Summary     string // Short result
    WhatItMeans string // Plain English explanation
    NextStep    string // What to do next
    Stats       string // For expert mode
}

func (m *model) forecastFeedback(protocol string, ev, sd float64) ActionFeedback {
    // Calculate context
    teamsOnProtocol := m.countTeamsForecasting(protocol)
    avgSD := m.averageSDForProtocol(protocol)
    yourRank := m.forecastRankForProtocol(protocol)

    var confidence string
    switch {
    case sd < avgSD*0.5:
        confidence = "very confident (risky if wrong)"
    case sd < avgSD:
        confidence = "more confident than average"
    case sd < avgSD*1.5:
        confidence = "playing it safe"
    default:
        confidence = "very uncertain (safe but lower upside)"
    }

    return ActionFeedback{
        Status:  "ok",
        Summary: fmt.Sprintf("Forecast locked in for %s", protocol),
        WhatItMeans: fmt.Sprintf(
            "You're predicting %s will settle around %.0f. "+
            "Your confidence level is %s. "+
            "%d other teams are also forecasting this protocol.",
            protocol, ev, confidence, teamsOnProtocol,
        ),
        NextStep: fmt.Sprintf(
            "You're currently ranked #%d on this protocol. "+
            "Consider your confidence level, or move on to other protocols.",
            yourRank,
        ),
        Stats: fmt.Sprintf(
            "EV=%.1f SD=%.1f | Avg SD=%.1f | Log-score sensitivity: %.2f",
            ev, sd, avgSD, 1.0/sd,
        ),
    }
}

// Render with progressive disclosure
func (m *model) renderFeedback(fb ActionFeedback) {
    // Always show
    m.addLog(fb.Status, fb.Summary, fb.Status)
    m.addLog("info", fb.WhatItMeans, "ok")

    // Show next step hint
    m.addLog("hint", "→ "+fb.NextStep, "ok")

    // Expert mode only
    if m.expertMode {
        m.addLog("stats", fb.Stats, "muted")
    }
}
```

**Example Output (Simple Mode):**
```
[ok] Forecast locked in for DriftSwap
     You're predicting DriftSwap will settle around 185. Your confidence
     level is more confident than average. 12 other teams are also
     forecasting this protocol.
  →  You're currently ranked #3 on this protocol. Consider your
     confidence level, or move on to other protocols.
```

**Example Output (Expert Mode):**
```
[ok] Forecast locked in for DriftSwap
     You're predicting DriftSwap will settle around 185. Your confidence
     level is more confident than average. 12 other teams are also
     forecasting this protocol.
  →  You're currently ranked #3 on this protocol.
     EV=185.0 SD=12.0 | Avg SD=18.4 | Log-score sensitivity: 0.08
```

**Effort:** 3 hours | **Impact:** Users understand what happened

---

### 3.5.3 Visual Confidence Indicators

**Problem:** "SD = 12" means nothing to most people.

**Solution:** Visual confidence bars with plain labels.

**Implementation:**

```go
func renderConfidenceBar(sd float64, maxSD float64) string {
    // Confidence is inverse of SD (lower SD = higher confidence)
    confidence := 1.0 - (sd / maxSD)
    if confidence < 0 {
        confidence = 0
    }
    if confidence > 1 {
        confidence = 1
    }

    barWidth := 10
    filled := int(confidence * float64(barWidth))

    // Color based on confidence level
    var barColor, label string
    switch {
    case confidence > 0.8:
        barColor = "#FF4D6D" // Red - high risk
        label = "BOLD"
    case confidence > 0.6:
        barColor = "#FFAA00" // Amber - moderate
        label = "CONFIDENT"
    case confidence > 0.4:
        barColor = "#48FFA1" // Green - balanced
        label = "BALANCED"
    case confidence > 0.2:
        barColor = "#46D4FF" // Cyan - cautious
        label = "CAUTIOUS"
    default:
        barColor = "#888888" // Gray - very safe
        label = "HEDGED"
    }

    bar := lipgloss.NewStyle().Foreground(lipgloss.Color(barColor)).
        Render(strings.Repeat("█", filled)) +
        lipgloss.NewStyle().Foreground(lipgloss.Color("#333")).
        Render(strings.Repeat("░", barWidth-filled))

    return fmt.Sprintf("[%s] %s", bar, label)
}
```

**Display in Forecast View:**
```
┌─ YOUR FORECASTS ──────────────────────────────────┐
│ Protocol    │ Prediction │ Confidence             │
├─────────────┼────────────┼────────────────────────┤
│ DriftSwap   │ 185 ± 12   │ [████████░░] CONFIDENT │
│ VaultLend   │ 0.73 ± 0.1 │ [██████░░░░] BALANCED  │
│ HopGate     │ 45 ± 25    │ [███░░░░░░░] CAUTIOUS  │
│ MintPark    │ -- ± --    │ [not yet submitted]    │
└─────────────┴────────────┴────────────────────────┘
```

**Effort:** 1 hour | **Impact:** Instant understanding of risk posture

---

### 3.5.4 Risk/Reward Traffic Lights

**Problem:** Users don't know if their strategy is risky or safe.

**Solution:** Traffic light indicators throughout the UI.

**Implementation:**

```go
type RiskLevel int

const (
    RiskLow RiskLevel = iota
    RiskMedium
    RiskHigh
    RiskExtreme
)

func assessRisk(forecasts map[string]Forecast, atBalance, mtBalance int) RiskLevel {
    var riskFactors int

    // Check concentration risk
    if countForecasts(forecasts) < 2 {
        riskFactors++ // All eggs in one basket
    }

    // Check confidence risk
    avgConfidence := averageConfidence(forecasts)
    if avgConfidence > 0.8 {
        riskFactors++ // Very bold predictions
    }

    // Check resource risk
    if atBalance < 10 {
        riskFactors++ // Low action budget
    }

    switch {
    case riskFactors >= 3:
        return RiskExtreme
    case riskFactors >= 2:
        return RiskHigh
    case riskFactors >= 1:
        return RiskMedium
    default:
        return RiskLow
    }
}

func renderRiskIndicator(level RiskLevel) string {
    switch level {
    case RiskLow:
        return lipgloss.NewStyle().Foreground(lipgloss.Color("#48FFA1")).
            Render("● LOW RISK - Diversified, balanced confidence")
    case RiskMedium:
        return lipgloss.NewStyle().Foreground(lipgloss.Color("#46D4FF")).
            Render("● MEDIUM RISK - Some concentration or bold bets")
    case RiskHigh:
        return lipgloss.NewStyle().Foreground(lipgloss.Color("#FFAA00")).
            Render("● HIGH RISK - Bold strategy, high potential but volatile")
    case RiskExtreme:
        return lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4D6D")).
            Render("● EXTREME RISK - All-in strategy, proceed with caution")
    }
    return ""
}
```

**Display in Status Bar:**
```
┌─ STATUS ───────────────────────────────────────────────────┐
│ Epoch 5 │ FORECAST │ ◐ 08:42 │ AT: 847 │ MT: 1,230        │
│ ● MEDIUM RISK - Some concentration or bold bets           │
└────────────────────────────────────────────────────────────┘
```

**Effort:** 1 hour | **Impact:** Strategic awareness at a glance

---

### 3.5.5 Jargon Toggle (Simple/Expert Mode)

**Problem:** Stats people want numbers; others want meaning.

**Solution:** Global toggle between Simple and Expert modes.

**Implementation:**

```go
// Add to model
type DisplayMode int

const (
    ModeSimple DisplayMode = iota
    ModeExpert
)

// Toggle command
case "mode":
    if len(parts) > 1 {
        switch parts[1] {
        case "simple":
            m.displayMode = ModeSimple
            m.addLog("ok", "Switched to Simple mode. Less jargon, more clarity.", "ok")
        case "expert":
            m.displayMode = ModeExpert
            m.addLog("ok", "Switched to Expert mode. Full stats and technical details.", "ok")
        }
    } else {
        current := "Simple"
        if m.displayMode == ModeExpert {
            current = "Expert"
        }
        m.addLog("info", fmt.Sprintf("Current mode: %s. Use 'mode simple' or 'mode expert' to switch.", current), "ok")
    }

// Keyboard shortcut
case "E":
    // Toggle expert mode
    if m.displayMode == ModeSimple {
        m.displayMode = ModeExpert
    } else {
        m.displayMode = ModeSimple
    }
```

**What Changes Between Modes:**

| Element | Simple Mode | Expert Mode |
|---------|-------------|-------------|
| Glossary | Plain + Analogy | Plain + Technical + Formulas |
| Feedback | "You're ranked #3" | "Rank #3, log-score: 45.2, p-value: 0.03" |
| Leaderboard | Name, Rank, Trend | Name, Rank, Score, Breakdown |
| Forecasts | "Confident" label | SD value, sensitivity |
| Protocol state | "High activity" | "Vol: 1.2M, Depth: 500k, Spread: 0.12%" |

**Effort:** 2 hours | **Impact:** Serves both audiences

---

### 3.5.6 Contextual Comparisons

**Problem:** Raw scores are meaningless without context.

**Solution:** Always show relative performance.

**Implementation:**

```go
func contextualizeScore(yourScore float64, allScores []float64) string {
    // Calculate percentile
    better := 0
    for _, s := range allScores {
        if yourScore > s {
            better++
        }
    }
    percentile := float64(better) / float64(len(allScores)) * 100

    // Plain English context
    switch {
    case percentile >= 90:
        return fmt.Sprintf("Top 10%% (better than %d of %d teams)", better, len(allScores))
    case percentile >= 75:
        return fmt.Sprintf("Top quarter (better than %d of %d teams)", better, len(allScores))
    case percentile >= 50:
        return fmt.Sprintf("Above average (better than %d of %d teams)", better, len(allScores))
    case percentile >= 25:
        return fmt.Sprintf("Below average (better than %d of %d teams)", better, len(allScores))
    default:
        return fmt.Sprintf("Bottom quarter (better than %d of %d teams)", better, len(allScores))
    }
}

func renderLeaderboardEntry(entry LeaderboardEntry, yourTeamID string, allScores []float64) string {
    isYou := entry.TeamID == yourTeamID

    line := fmt.Sprintf("#%d  %s", entry.Rank, entry.TeamName)

    if isYou {
        line += " (YOU)"
        context := contextualizeScore(entry.Score, allScores)
        line += "\n     " + context
    }

    return line
}
```

**Display:**
```
┌─ LEADERBOARD ─────────────────────────────────────┐
│ #1  AlphaQuants                         +52 MT    │
│ #2  BayesBandits                        +48 MT    │
│ #3  YourTeamName (YOU)                  +45 MT    │
│     Top quarter (better than 34 of 47 teams)      │
│ #4  DataDrifters                        +44 MT    │
│ #5  EntropyEdge                         +41 MT    │
└───────────────────────────────────────────────────┘
```

**Effort:** 1 hour | **Impact:** Scores become meaningful

---

### 3.5.7 Onboarding Personality

**Problem:** Onboarding is a dry checklist.

**Solution:** Add personality and encouragement.

**Implementation:**

```go
var onboardingMessages = map[string]struct {
    incomplete string
    complete   string
}{
    "wallet": {
        incomplete: "Bind your wallet so we know where to send your winnings 💰",
        complete:   "Wallet ready! Your prizes have a home.",
    },
    "payment": {
        incomplete: "Entry fee unlocks the arena. Think of it as your tournament buy-in.",
        complete:   "You're in! Entry fee confirmed.",
    },
    "rules": {
        incomplete: "Quick read through the rules. Know the game before you play.",
        complete:   "Rules reviewed. You know what you're getting into.",
    },
}

func (m *model) renderOnboardingStep(step string, done bool) string {
    msg := onboardingMessages[step]

    if done {
        return successStyle.Render("✓ " + msg.complete)
    }
    return pendingStyle.Render("○ " + msg.incomplete)
}

// Progress encouragement
func (m *model) onboardingProgress() string {
    done := m.countCompletedSteps()
    total := m.totalSteps()

    switch {
    case done == 0:
        return "Let's get you set up! First things first..."
    case done < total/2:
        return fmt.Sprintf("Good progress! %d of %d steps done.", done, total)
    case done < total:
        return fmt.Sprintf("Almost there! Just %d more to go.", total-done)
    default:
        return "🎮 You're ready to compete!"
    }
}
```

**Effort:** 30 minutes | **Impact:** Friendlier onboarding

---

### 3.5.8 Help That Helps

**Problem:** Current help is a wall of text.

**Solution:** Contextual help based on current view/phase.

**Implementation:**

```go
func (m *model) contextualHelp() string {
    var sb strings.Builder

    // What phase are we in?
    _, phase, remaining := m.epochManager.CurrentState()

    sb.WriteString(titleStyle.Render("WHAT TO DO NOW") + "\n\n")

    switch phase {
    case PhaseForecast:
        sb.WriteString("📊 FORECAST PHASE\n\n")
        sb.WriteString("This is prediction time. Look at each protocol and make your best guess.\n\n")
        sb.WriteString("Key commands:\n")
        sb.WriteString("  forecast submit --protocol <name> --ev <value> --sd <uncertainty>\n")
        sb.WriteString("  protocols         (see current protocol states)\n")
        sb.WriteString("  glossary ev       (what's EV mean?)\n\n")
        sb.WriteString(fmt.Sprintf("⏱ You have %s left to submit forecasts.\n", formatDuration(remaining)))

    case PhaseAction:
        sb.WriteString("⚡ ACTION PHASE\n\n")
        sb.WriteString("Time to act! Your actions affect the protocols and your costs.\n\n")
        sb.WriteString("Key commands:\n")
        sb.WriteString("  act --protocol <name> --size <amount>\n")
        sb.WriteString("  protocols         (see how state is changing)\n\n")
        sb.WriteString(fmt.Sprintf("⏱ You have %s left to take actions.\n", formatDuration(remaining)))

    case PhaseSettle:
        sb.WriteString("🏁 SETTLEMENT PHASE\n\n")
        sb.WriteString("Results are being calculated. Watch the leaderboard!\n\n")
        sb.WriteString("Key commands:\n")
        sb.WriteString("  leaderboard       (see rankings update)\n")
        sb.WriteString("  history           (review your actions)\n\n")
    }

    // Add common commands
    sb.WriteString("\n" + mutedStyle.Render("Press ? for full help, 'g' for glossary, 'mode expert' for stats view."))

    return sb.String()
}
```

**Effort:** 1 hour | **Impact:** Users always know what to do

---

### 3.5.9 Acceptance Criteria

- [x] Glossary has Plain + Technical + Analogy for all 20+ terms ✅ `pkg/glossary/glossary.go`
- [x] Action feedback includes "What This Means" explanation ✅ `pkg/ui/feedback.go`
- [x] Visual confidence bars replace raw SD numbers in Simple mode ✅ `pkg/ui/indicators.go`
- [x] Risk traffic light shown in status bar ✅ `pkg/ui/indicators.go`
- [x] `mode simple` / `mode expert` toggle works globally ✅ `pkg/ui/feedback.go`
- [x] Leaderboard shows contextual comparison for your position ✅ `pkg/ui/indicators.go`
- [x] Onboarding has personality and progress encouragement ✅ `pkg/ui/feedback.go`
- [x] Contextual help adapts to current phase ✅ `pkg/ui/indicators.go`
- [x] All UI elements degrade gracefully between modes ✅ Design pattern established

**Status:** IMPLEMENTED (2026-01-04)
**Files Created:**
- `pkg/glossary/glossary.go` - 30 terms with Plain/Technical/Analogy
- `pkg/ui/feedback.go` - ActionFeedback, onboarding helpers
- `pkg/ui/indicators.go` - ConfidenceBar, RiskIndicator, display mode

**Total Effort:** 1.5 days | **Impact:** Accessible to newcomers, engaging for experts

---

## Phase 4: Deferred Features (From v4)

### 4.1 MCP Discord Bridge (DEFERRED)

**Original spec:** Announce phases, post scoreboard, FAQ bot, spectator stream.

**Status:** Not started. Requires game engine completion first.

**Revisit:** After Phase 1 (Epoch Settlement) complete.

---

### 4.2 ETH Payment Integration (DEFERRED)

**Original spec:** On-chain payment detection, auto-verification.

**Status:** Stub exists (`pkg/payments/`), no RPC connection.

**Dependencies:**
- Chain RPC access (Infura/Alchemy or public Base RPC)
- Chainlink oracle for ETH/USD price
- Treasury wallet setup

**Revisit:** After Phase 1. Manual verification works for MVP.

---

### 4.3 WebSocket Leaderboard (DEFERRED)

**Original spec:** Real-time leaderboard updates via WebSocket.

**Status:** Not started. Requires scoring integration first.

**Alternative:** Polling every 5 seconds (simpler, works for 200 teams).

**Revisit:** Post-MVP based on demand.

---

### 4.4 Interactive Demo Mode (PARTIAL)

**Original spec:** `--demo` flag with AI opponents, fast epochs.

**Status:** TUI browser has demo badge. SSH lacks demo mode.

**Implementation:** Add `--demo` flag to SSH server:
```go
if *demoMode {
    m.isDemo = true
    m.epochManager.SetDurations(2*time.Minute, 1*time.Minute, 30*time.Second)
    m.skipPaymentCheck = true
    m.addDemoOpponents()
}
```

**Effort:** 1 day | **Impact:** Marketing, testing

---

## Phase 5: Team of 1 Support

### 5.1 Implementation

Team of 1 is already supported by the existing architecture:
- A solo player registers as a team with 1 SSH key
- All features work identically
- Leaderboard shows team name (which can be player's handle)

**No code changes required.** Documentation update only.

### 5.2 Recommended UI Changes

1. **Registration prompt:** "Team name (or your handle for solo play):"
2. **Leaderboard label:** Show "Solo" badge for teams with 1 member
3. **AI pricing:** Same for solo and team (MT is per-team, not per-seat)

---

## Implementation Timeline

```
PHASE 0: CRITICAL BUG FIXES (Day 1)
├── Fix duel match ID (5 min)
├── Add admin access control (30 min)
├── Fix path traversal (30 min)
├── Fix race conditions (30 min)
└── Add constant-time token comparison (15 min)

PHASE 1: GAME ENGINE (Days 2-6)
├── Epoch manager (2 days)
├── Scoring integration (1 day)
└── Protocol state enhancement (3 days)

PHASE 2: AI AGENT (Days 7-11)
├── Agent core + Claude integration (2 days)
├── SSH command integration (1 day)
├── Autopilot loop (1 day)
└── Testing + rate limiting (1 day)

PHASE 3: UI/UX (Days 12-13)
├── Wire glossary (1 hour)
├── Onboarding view (2 hours)
├── Animated countdown (1 hour)
└── Hotkey standardization (30 min)

PHASE 4: DEFERRED
├── MCP Discord (post-MVP)
├── ETH payments (post-MVP)
└── WebSocket leaderboard (post-MVP)
```

---

## Success Metrics

### Game Engine
- [x] Epoch transitions work correctly
- [x] Scoring produces meaningful rankings
- [x] Protocol state responds to actions

### AI Agent
- [ ] Suggestions are relevant and actionable
- [ ] Autopilot completes epochs without errors
- [ ] MT revenue from AI features > API costs

### UI/UX
- [ ] Time to first forecast: <3 minutes
- [ ] Onboarding completion rate: >85%
- [ ] Command error rate: <3%

### Security
- [ ] Zero path traversal attempts succeed
- [ ] Admin commands properly gated
- [ ] All bugs from analysis fixed

---

## Revision History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 4.0 | 2026-01-04 | Claude | Initial feature upgrade plan |
| 5.0 | 2026-01-04 | Claude | Added AI agents, bug fixes, moved deferred features |

---

*This document supersedes featureupgrade4.md. All incomplete v4 features are now tracked here.*
