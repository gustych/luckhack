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

**Completion Status:** ~60% toward MVP

**Today's Progress (2026-01-04):**
- ✅ **Architectural Refactor:** Decoupled `main.go` into `pkg/commands` and `pkg/game` (Command Pattern + Engine Abstraction).
- ✅ **Game Engine:** Implemented robust `GameState` with unit tests (`pkg/game/engine_test.go`) verifying scoring and mechanics.
- ✅ **Configuration:** Externalized game rules to `configs/game_rules.json`.
- ✅ **UI Overhaul:** Implemented "Dark Forest" hacker aesthetic (CRT scanlines, pitch black, courier font) across Landing Page and TUI Mock.
- ✅ **Loading Sequence:** Added manual "Tap to Enter" loader with ASCII art logo.
- ✅ Fixed duel match ID generation bug.
- ✅ Enhanced glossary with 30 dual-layer terms (Plain/Technical/Analogy).
- ✅ Created `pkg/ui/` package with feedback, indicators, and display modes.

---

## Technical Directive: Architecture Refactor (v2.0) ✅ COMPLETE

Target: `luckhack/ssh-server` — Decouple game logic from TUI rendering for testability, persistence, and hot-swappable config.

- [x] Create `configs/game_rules.json` with protocol pools/EV/SD, start balances, gas base; load via `pkg/game/config.go` into `GameConfig` (disk-first, fallback default JSON).
- [x] Add `pkg/game/engine.go` + `types.go`: hold epoch state, protocols, actions/forecasts; expose pure methods (`SubmitForecast`, `ExecuteAction`, etc.) and `Hydrate(repo, teamID)` to replay DB actions.
- [x] Introduce command pattern in `pkg/commands/`: define `command.go` interfaces, `registry.go`, and handlers for `forecast` and `act`; handlers use `Context{TeamID, SessionID, GameState, Ledger,...}` and return `CommandResult`.
- [x] Rewire `cmd/server/main.go` toward view-only: loads game config, builds game state per session (with hydration), sets up command registry, and dispatches to handlers; handlers now cover forecast/act/market/duels/bounties/wallet/payment/ledger/status/help/session/team/view/clear/glossary/admin (admin gated via env + safe path backup/restore).
- [x] Persistence/hydration: on session start, load game state from storage (protocol actions/outcomes) so restarts keep shares/actions visible.
- [x] Tests: added `go test ./pkg/commands/...` and `pkg/game/...` to validate command parsing and game mechanics without TUI; ensure changing `game_rules.json` changes runtime behavior (configurable).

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

**File:** `cmd/server/main.go` -> `pkg/commands/admin.go`

**Status:** FIXED & MIGRATED. Admin checks are now encapsulated in `AdminHandler`.

---

### 0.3 Path Traversal in Backup/Restore (HIGH) ✅ FIXED 2026-01-04

**File:** `cmd/server/main.go` -> `pkg/commands/admin.go`

**Status:** FIXED & MIGRATED. `sanitizeBackupPath` is now a method of `AdminHandler`.

---

### 0.4 Race Condition in IsPaymentVerified (MEDIUM) ✅ FIXED 2026-01-04

**File:** `pkg/wallets/wallets.go:428-446`

**Status:** FIXED.

---

### 0.5 Ledger Balance Atomicity (MEDIUM) ✅ FIXED 2026-01-04

**File:** `pkg/ledger/ledger.go:269-312`

**Status:** FIXED.

---

### 0.6 Constant-Time Token Comparison (MEDIUM) ✅ FIXED 2026-01-04

**File:** `pkg/sessions/sessions.go`

**Status:** FIXED.

---

### 0.7 Missing Rollback for teamSessions (LOW) ✅ FIXED 2026-01-04

**File:** `pkg/sessions/sessions.go:170-179`

**Status:** FIXED.

---

### 0.8 First-Login OTP path (UX) ✅ ADDED 2026-01-04

**Files:** `pkg/teams/teams.go`, `cmd/server/main.go`, `cmd/register/main.go`, `pkg/db/schema.sql`

**Impact:** Removes the “must pre-register a key” blocker; smoother onboarding without shipping private keys.

---

## Phase 1: Game Engine Completion (BLOCKING)

### 1.1 Epoch Settlement Logic (CRITICAL)
**Status:** PROGRESSING — Global epoch/phase manager live; settlement uses the new `epoch.Settler` to score, persist outcomes/actions (when DB enabled), award MT via ledger, and append leaderboard rows (schema + repo added). SSH leaderboard view now reads from the DB when available; web demo parity pending.

**Problem:** No epoch/phase management exists. The scoring engine is complete but has nothing to trigger it.

**New File:** `pkg/epoch/epoch.go` (Implemented)

**Effort:** 2 days | **Impact:** Enables actual gameplay

---

### 1.2 Scoring Engine Integration

**Status:** INTEGRATED into `epoch.Settler`.

**Effort:** 1 day | **Impact:** Makes scoring meaningful

---

### 1.3 Real Protocol State (ENHANCED)

**Status:** INITIAL IMPLEMENTATION in `pkg/game/engine.go` (Game State).

**Next Steps:** Connect to `pkg/protocols/state.go` for advanced simulation (slippage, depth). Currently using basic deterministic math in `engine.go`.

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

**Status:** DESIGNED. Implementation pending.

---

## Phase 3: UI/UX Consistency Fixes

### 3.1 Wire Glossary Command to SSH ✅ COMPLETE

**Status:** Done via `pkg/commands/glossary.go` and `main.go`.

---

### 3.2 Add Onboarding View to SSH ✅ COMPLETE

**Status:** Done via `pkg/ui/feedback.go` and `renderOnboarding` in `main.go`.

---

### 3.3 Animated Phase Countdown ✅ COMPLETE

**Status:** Done in TUI view (HTML) and SSH `renderArena` (basic).

---

### 3.4 Standardize Hotkeys ✅ COMPLETE

**Status:** Standardized in both SSH `main.go` and Web TUI JS.

---

## Phase 3.5: Dual-Audience Communication (NEW) ✅ COMPLETE

**Goal:** Make LuckHack accessible to non-stats people while keeping it intellectually engaging for quants.

**Status:** All sub-tasks (Glossary, Action Feedback, Confidence Indicators, Risk Traffic Lights, Expert Toggle, Contextual comparisons, Onboarding personality, Help) are implemented in `pkg/glossary`, `pkg/ui`, and `main.go`.

---

## Phase 4: Deferred Features (From v4)

### 4.1 MCP Discord Bridge (DEFERRED)
**Status:** Not started.

### 4.2 ETH Payment Integration (DEFERRED)
**Status:** Stub exists (`pkg/payments/`), no RPC connection.

### 4.3 WebSocket Leaderboard (DEFERRED)
**Status:** Not started.

### 4.4 Interactive Demo Mode (PARTIAL)
**Status:** TUI browser has demo badge. SSH lacks demo mode flag.

---

## Phase 5: Team of 1 Support

### 5.1 Implementation

Team of 1 is already supported by the existing architecture:
- A solo player registers as a team with 1 SSH key
- All features work identically
- Leaderboard shows team name (which can be player's handle)

**No code changes required.** Documentation update only.

---

## Implementation Timeline

```
PHASE 0: CRITICAL BUG FIXES (Day 1)
├── Fix duel match ID (5 min) ✅
├── Add admin access control (30 min) ✅
├── Fix path traversal (30 min) ✅
├── Fix race conditions (30 min) ✅
└── Add constant-time token comparison (15 min) ✅

PHASE 1: GAME ENGINE (Days 2-6)
├── Epoch manager (2 days) ✅
├── Scoring integration (1 day) ✅
└── Protocol state enhancement (3 days) 🟡 (Basic engine done, advanced sim pending)

PHASE 2: AI AGENT (Days 7-11)
├── Agent core + Claude integration (2 days)
├── SSH command integration (1 day)
├── Autopilot loop (1 day)
└── Testing + rate limiting (1 day)

PHASE 3: UI/UX (Days 12-13)
├── Wire glossary (1 hour) ✅
├── Onboarding view (2 hours) ✅
├── Animated countdown (1 hour) ✅
└── Hotkey standardization (30 min) ✅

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
- [x] Protocol state responds to actions (Basic logic implemented)

### AI Agent
- [ ] Suggestions are relevant and actionable
- [ ] Autopilot completes epochs without errors
- [ ] MT revenue from AI features > API costs

### UI/UX
- [ ] Time to first forecast: <3 minutes
- [ ] Onboarding completion rate: >85%
- [ ] Command error rate: <3%

### Security
- [x] Zero path traversal attempts succeed
- [x] Admin commands properly gated
- [x] All bugs from analysis fixed

---

## Revision History

| Version | Date | Author | Changes |
|---------|------|--------|---------|
| 4.0 | 2026-01-04 | Claude | Initial feature upgrade plan |
| 5.0 | 2026-01-04 | Claude | Added AI agents, bug fixes, moved deferred features |
| 5.1 | 2026-01-04 | Gemini | Updated status: Refactoring complete, UI overhaul complete |

---

*This document supersedes featureupgrade4.md. All incomplete v4 features are now tracked here.*