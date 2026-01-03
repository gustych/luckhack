# LuckHack Challenge 05 — Mechanism Foundry (Design Under Attack)

**Theme:** incentive design + robustness (build reward distributions that resist gaming)  
**Auto-scored:** yes (mechanisms tested against bots + baseline users)  
**Player identity:** one team wallet address (for submission + attribution)

## Summary
Instead of optimizing *within* a reward distribution, teams design the reward distribution itself. You propose a reward mechanism, and the system tests it against:
- a population of “normal users” with realistic behavior, and
- adversarial optimizers (“attack bots”) that try to game incentives within constraints.

The best mechanisms achieve growth/retention goals **without** rewarding spam or Sybil-like behavior.

## Where it fits in the event
- **Side quest / sponsor track:** great if you want a parallel “mechanism design” lane alongside the main Black‑Box League.
- **Post-event:** can also be a follow-up tournament using the best main-event strategies as part of the bot suite.

## What teams build
A mechanism that maps observable behavior to rewards, implemented as:
- a contract in the sandbox, or
- a function/module conforming to a provided interface.

Mechanisms must only use allowed signals (published in the spec).

## What counts as a submission
- Deploy/register your mechanism with your team wallet.
- The evaluation harness runs it automatically against standardized bot suites.

## Scoring (auto)
Define a single objective so it can be fully automatic, e.g.:
- **Quality:** retention lift, long-term engagement, diversity of usage
- **Fairness:** lower concentration (Gini/HHI), broad participation
- **Resistance:** low “bot capture” rate, low reward to spam patterns

Example: `Score = Quality − α*Concentration − β*BotCapture − γ*Cost`

## Guardrails
- No identity games: bots and users are simulated within fixed constraints.
- Mechanisms can’t call external data sources at evaluation time.

## Organizer checklist (v1)
- A mechanism API + baseline mechanism.
- A bot suite representing common gaming strategies.
- Clear allowed-signal policy (what the mechanism can “see”).
