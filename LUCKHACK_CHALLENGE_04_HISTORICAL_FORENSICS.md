# LuckHack Challenge 04 — Historical Reward Distribution Forensics

**Theme:** real on-chain data + honest uncertainty (Kaggle-style)  
**Auto-scored:** yes (upload predictions; leaderboard updates)  
**Player identity:** team account (wallet optional for sign-in)

## Summary
Teams compete on **past reward distributions** (token airdrops are one example): organizers publish features derived from real on-chain snapshots, but withhold the ground truth labels (eligibility / tier / amount). Participants must predict outcomes with calibrated uncertainty.

This keeps the “real-world reward distribution” flavor without waiting months for future programs.

## Where it fits in the event
- **Qualifier (Phase A):** ideal lead-up challenge to mint MT while teaching calibration and leakage discipline.
- **Side quest:** can remain open during the main event as an always-on leaderboard.

## Tasks (pick 1–2 for v1)
- **Eligibility:** predict `P(eligible)` (binary).
- **Tiering:** predict tier/class (multiclass).
- **Amount:** predict distribution of amounts (regression with uncertainty).

## What counts as a submission
- A prediction file (or API submission) with probabilities and/or quantiles.
- No write-up required; everything is auto-scored.

## Scoring (auto)
- Eligibility/Tiering: Brier or log loss (calibration matters).
- Amounts: pinball loss for quantiles (or log score for a chosen distribution family).
- Optional calibration bonus: expected calibration error (ECE) / reliability curve penalty.

## Guardrails
- Data is preprocessed and rate-limited; no need to scrape live infra during the event.
- Clear rules about leakage (e.g., banned use of withheld labels).

## Organizer checklist (v1)
- 2–5 past reward distributions with reproducible feature generation.
- Train/validation/test splits with time-based separation.
- A simple baseline notebook for newcomers.
