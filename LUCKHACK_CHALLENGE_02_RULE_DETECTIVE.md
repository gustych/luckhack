# LuckHack Challenge 02 — Rule Detective CTF

**Theme:** experimental design + inference (identify hidden reward rules)  
**Auto-scored:** yes (score from parameter/hypothesis accuracy)  
**Player identity:** one team wallet address

## Summary
Each sandbox protocol is a black box: it transforms observable behavior into points via a hidden rule (weights, thresholds, time windows, nonlinearities). Your goal is to **reverse-infer the rule** with minimal budget and maximal statistical rigor.

Compared to the league, this emphasizes “puzzle hacking” and **identifiability** over raw point farming.

## Where it fits in the event
- **Qualifier (Phase A):** great lead-up challenge to mint Merit Tokens (MT) before the main league.
- **Side quest:** can also run during the main event as a parallel track for extra MT/bounties.

## Core mechanics
Teams can generate data in two ways:
- **Experiments (actions):** interact with protocols to create labeled observations (your actions → your points).
- **Oracle queries (limited):** spend a scarce query budget to ask standardized questions, e.g.:
  - “Evaluate this candidate parameter set on a hidden validation trace” (returns a score, not the rule)
  - “Was a snapshot taken in this block/time range?” (yes/no)
  - “Which of these features has nonzero weight?” (multiple choice)

Oracle queries create a clean “cost of information” tradeoff.

## What teams submit (in-system)
At fixed times (each epoch), teams submit:
- A probabilistic distribution over a small parameter set (or multiple-choice hypotheses).
- Optional: confidence intervals / quantiles if the interface supports it.

Commit–reveal can be used to prevent copycats: commit a hash before settlement, reveal after.

## Scoring (auto)
**InferenceScore:** proper scoring rule on submitted distributions (clipped log score recommended).
- Rewards calibration and sharpness.

**EfficiencyPenalty:** subtract costs for experiments + oracle queries.

**Total:** `InferenceScore − κ*(ExperimentCost + OracleCost)`

## Why this is “serious stats”
- Active learning: which experiment reduces uncertainty the most?
- Bayesian updates / likelihood-free inference for black-box rules.
- Identifiability: knowing when the data can’t distinguish hypotheses.

## Organizer checklist (v1)
- A small, well-defined parameterization per protocol (so inference is meaningful).
- A query API with strict limits and auditable logs.
- A holdout validation trace per protocol (prevents overfitting to your own actions).
