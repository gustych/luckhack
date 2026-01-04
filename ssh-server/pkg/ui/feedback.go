// Package ui provides UI helpers for dual-audience display.
package ui

import (
	"fmt"
	"strings"
)

// DisplayMode controls the verbosity of UI elements.
type DisplayMode int

const (
	ModeSimple DisplayMode = iota
	ModeExpert
)

// ActionFeedback provides structured feedback for user actions.
type ActionFeedback struct {
	Status      string // ok, warn, bad
	Summary     string // Short result
	WhatItMeans string // Plain English explanation
	NextStep    string // What to do next
	Stats       string // For expert mode
}

// ForecastContext provides context for forecast feedback.
type ForecastContext struct {
	Protocol        string
	EV              float64
	SD              float64
	TeamsOnProtocol int
	AvgSD           float64
	YourRank        int
	TotalTeams      int
}

// BuildForecastFeedback creates feedback for a forecast submission.
func BuildForecastFeedback(ctx ForecastContext) ActionFeedback {
	// Determine confidence description
	var confidence string
	switch {
	case ctx.SD < ctx.AvgSD*0.5:
		confidence = "very confident (risky if wrong)"
	case ctx.SD < ctx.AvgSD:
		confidence = "more confident than average"
	case ctx.SD < ctx.AvgSD*1.5:
		confidence = "playing it safe"
	default:
		confidence = "very uncertain (safe but lower upside)"
	}

	// Build rank context
	var rankContext string
	if ctx.TotalTeams > 0 {
		percentile := float64(ctx.TotalTeams-ctx.YourRank) / float64(ctx.TotalTeams) * 100
		switch {
		case percentile >= 90:
			rankContext = "top 10%"
		case percentile >= 75:
			rankContext = "top quarter"
		case percentile >= 50:
			rankContext = "above average"
		default:
			rankContext = "needs improvement"
		}
	}

	return ActionFeedback{
		Status:  "ok",
		Summary: fmt.Sprintf("Forecast locked in for %s", ctx.Protocol),
		WhatItMeans: fmt.Sprintf(
			"You're predicting %s will settle around %.0f. "+
				"Your confidence level is %s. "+
				"%d other teams are also forecasting this protocol.",
			ctx.Protocol, ctx.EV, confidence, ctx.TeamsOnProtocol,
		),
		NextStep: fmt.Sprintf(
			"You're ranked #%d on this protocol (%s). "+
				"Consider your confidence level, or move on to other protocols.",
			ctx.YourRank, rankContext,
		),
		Stats: fmt.Sprintf(
			"EV=%.1f SD=%.1f | Avg SD=%.1f | Log-score sensitivity: %.3f",
			ctx.EV, ctx.SD, ctx.AvgSD, 1.0/ctx.SD,
		),
	}
}

// ActionContext provides context for action feedback.
type ActionContext struct {
	Protocol   string
	ActionType string
	Size       float64
	Cost       float64
	Slippage   float64
	NewShare   float64
	OldShare   float64
}

// BuildActionFeedback creates feedback for a protocol action.
func BuildActionFeedback(ctx ActionContext) ActionFeedback {
	// Describe the impact
	var impact string
	shareDelta := ctx.NewShare - ctx.OldShare
	switch {
	case shareDelta > 0.5:
		impact = "significantly increased"
	case shareDelta > 0.1:
		impact = "increased"
	case shareDelta > 0:
		impact = "slightly increased"
	case shareDelta > -0.1:
		impact = "slightly decreased"
	default:
		impact = "decreased"
	}

	// Describe the cost
	var costDesc string
	switch {
	case ctx.Cost < 1:
		costDesc = "minimal cost"
	case ctx.Cost < 5:
		costDesc = "moderate cost"
	case ctx.Cost < 20:
		costDesc = "significant cost"
	default:
		costDesc = "expensive"
	}

	return ActionFeedback{
		Status:  "ok",
		Summary: fmt.Sprintf("Action executed on %s", ctx.Protocol),
		WhatItMeans: fmt.Sprintf(
			"You %s with size %.1f on %s. "+
				"Your share has %s (now %.1f%%). "+
				"This was a %s action.",
			ctx.ActionType, ctx.Size, ctx.Protocol,
			impact, ctx.NewShare*100, costDesc,
		),
		NextStep: "Check protocol state to see how others are responding.",
		Stats: fmt.Sprintf(
			"Size=%.1f Cost=%.2f Slippage=%.2f%% | Share: %.2f%% → %.2f%% (Δ%.2f%%)",
			ctx.Size, ctx.Cost, ctx.Slippage*100,
			ctx.OldShare*100, ctx.NewShare*100, shareDelta*100,
		),
	}
}

// WalletFeedback creates feedback for wallet operations.
func WalletFeedback(operation string, success bool, address string) ActionFeedback {
	if success {
		switch operation {
		case "bind":
			return ActionFeedback{
				Status:      "ok",
				Summary:     "Wallet bound successfully",
				WhatItMeans: "Your wallet is now linked to your team. This is where prizes will be sent.",
				NextStep:    "Next, complete payment verification to unlock gameplay.",
				Stats:       fmt.Sprintf("Address: %s...%s", address[:6], address[len(address)-4:]),
			}
		case "verify":
			return ActionFeedback{
				Status:      "ok",
				Summary:     "Payment verified",
				WhatItMeans: "You're all set! Your entry fee is confirmed.",
				NextStep:    "You can now participate in the tournament. Check 'onboarding' for any remaining steps.",
				Stats:       "Payment status: verified",
			}
		}
	}

	return ActionFeedback{
		Status:      "bad",
		Summary:     fmt.Sprintf("Wallet %s failed", operation),
		WhatItMeans: "Something went wrong. Please check the address and try again.",
		NextStep:    "Use 'wallet status' to check current state, or contact support.",
		Stats:       "",
	}
}

// ContextualizeScore provides plain English context for a score.
func ContextualizeScore(yourScore float64, allScores []float64) string {
	if len(allScores) == 0 {
		return "No comparison data available"
	}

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

// FormatFeedback renders feedback based on display mode.
func FormatFeedback(fb ActionFeedback, mode DisplayMode) []string {
	var lines []string

	// Always show summary
	lines = append(lines, fmt.Sprintf("[%s] %s", fb.Status, fb.Summary))
	lines = append(lines, "     "+fb.WhatItMeans)

	// Show next step hint
	if fb.NextStep != "" {
		lines = append(lines, "  →  "+fb.NextStep)
	}

	// Expert mode only
	if mode == ModeExpert && fb.Stats != "" {
		lines = append(lines, "     "+fb.Stats)
	}

	return lines
}

// OnboardingStep represents a step in the onboarding checklist.
type OnboardingStep struct {
	ID          string
	Name        string
	Done        bool
	Incomplete  string // Message when not done
	Complete    string // Message when done
	Command     string // How to complete it
}

// DefaultOnboardingSteps returns the standard onboarding steps.
func DefaultOnboardingSteps(teamID string, walletBound, paymentVerified, helpViewed bool) []OnboardingStep {
	return []OnboardingStep{
		{
			ID:         "team",
			Name:       "Team registered",
			Done:       teamID != "",
			Incomplete: "Register your team to get started",
			Complete:   "Team registered and ready",
			Command:    "Already done via SSH key",
		},
		{
			ID:         "session",
			Name:       "Session active",
			Done:       true, // Always true if they're seeing this
			Incomplete: "Connect to the server",
			Complete:   "You're connected!",
			Command:    "ssh luckhack.ch",
		},
		{
			ID:         "wallet",
			Name:       "Wallet bound",
			Done:       walletBound,
			Incomplete: "Bind your wallet so we know where to send your winnings",
			Complete:   "Wallet ready! Your prizes have a home.",
			Command:    "wallet bind <address>",
		},
		{
			ID:         "payment",
			Name:       "Payment verified",
			Done:       paymentVerified,
			Incomplete: "Entry fee unlocks the arena. Think of it as your tournament buy-in.",
			Complete:   "You're in! Entry fee confirmed.",
			Command:    "payment quote → send ETH",
		},
		{
			ID:         "rules",
			Name:       "Read the rules",
			Done:       helpViewed,
			Incomplete: "Quick read through the rules. Know the game before you play.",
			Complete:   "Rules reviewed. You know what you're getting into.",
			Command:    "help or press ?",
		},
	}
}

// OnboardingProgress returns encouraging progress text.
func OnboardingProgress(completed, total int) string {
	switch {
	case completed == 0:
		return "Let's get you set up! First things first..."
	case completed < total/2:
		return fmt.Sprintf("Good progress! %d of %d steps done.", completed, total)
	case completed < total:
		return fmt.Sprintf("Almost there! Just %d more to go.", total-completed)
	default:
		return "You're ready to compete!"
	}
}

// FormatOnboardingStep renders an onboarding step.
func FormatOnboardingStep(step OnboardingStep) string {
	var sb strings.Builder

	if step.Done {
		sb.WriteString("✓ ")
		sb.WriteString(step.Complete)
	} else {
		sb.WriteString("○ ")
		sb.WriteString(step.Incomplete)
		sb.WriteString("\n    → ")
		sb.WriteString(step.Command)
	}

	return sb.String()
}
