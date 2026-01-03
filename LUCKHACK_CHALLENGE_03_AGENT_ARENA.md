# LuckHack Challenge 03 — Agent Arena (Multi‑Episode Tournament)

**Theme:** robustness + generalization (agents that win across unseen rules)  
**Auto-scored:** yes (runner executes agents on sealed episodes)  
**Player identity:** one team wallet address (for registration + attribution)

## Summary
Instead of playing one shared world, teams build an **agent** that plays many sealed “reward-distribution episodes.” Each episode has different hidden reward rules. The winner is the agent with the best average performance and robustness across episodes.

This is the most “serious stats” option for measuring generalization and avoiding rule-recovery overfitting.

## Where it fits in the event
- **Qualifier (Phase A):** run as an async tournament during the week(s) before; mint MT by rank.
- **Side quest:** keep open throughout the event for teams that prefer “offline agent” building.

## What teams build
An agent that, given:
- a stream of events (your actions + public protocol events),
- your current budgets,
- past rewards,
decides what to do next.

Organizers provide an SDK and a baseline agent.

## What counts as a submission
- A container or package that implements the agent interface.
- No slide deck judging: agents are executed automatically by the tournament runner.

## Scoring (auto)
For each team, run N sealed episodes:
- **EpisodeScore:** `Points − λ*Cost`
- **FinalScore:** average EpisodeScore across episodes

Optional robustness add-ons:
- add a “worst‑quartile” bonus (or CVaR) so brittle agents don’t win on luck.
- include surprise twists in some episodes.

## Guardrails
- Episodes are sealed; network access disabled in the runner.
- Strict time/memory limits.
- Deterministic evaluation seeds.

## Organizer checklist (v1)
- A stable agent API + baseline.
- A bank of episodes with varied rule templates.
- A reproducible runner and public scoreboard.
