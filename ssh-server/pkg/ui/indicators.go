package ui

import (
	"fmt"
	"strings"
)

// ConfidenceLevel represents how bold or cautious a prediction is.
type ConfidenceLevel int

const (
	ConfidenceHedged ConfidenceLevel = iota
	ConfidenceCautious
	ConfidenceBalanced
	ConfidenceConfident
	ConfidenceBold
)

// RiskLevel represents overall strategy risk.
type RiskLevel int

const (
	RiskLow RiskLevel = iota
	RiskMedium
	RiskHigh
	RiskExtreme
)

// ConfidenceFromSD calculates confidence level from standard deviation.
// Lower SD = higher confidence. MaxSD is the reference maximum.
func ConfidenceFromSD(sd, maxSD float64) ConfidenceLevel {
	if maxSD <= 0 {
		return ConfidenceBalanced
	}

	// Confidence is inverse of SD
	ratio := sd / maxSD

	switch {
	case ratio < 0.2:
		return ConfidenceBold
	case ratio < 0.4:
		return ConfidenceConfident
	case ratio < 0.6:
		return ConfidenceBalanced
	case ratio < 0.8:
		return ConfidenceCautious
	default:
		return ConfidenceHedged
	}
}

// ConfidenceLabel returns the plain-English label for a confidence level.
func ConfidenceLabel(level ConfidenceLevel) string {
	switch level {
	case ConfidenceBold:
		return "BOLD"
	case ConfidenceConfident:
		return "CONFIDENT"
	case ConfidenceBalanced:
		return "BALANCED"
	case ConfidenceCautious:
		return "CAUTIOUS"
	case ConfidenceHedged:
		return "HEDGED"
	default:
		return "UNKNOWN"
	}
}

// ConfidenceDescription returns a brief explanation of the confidence level.
func ConfidenceDescription(level ConfidenceLevel) string {
	switch level {
	case ConfidenceBold:
		return "Very confident, high risk if wrong"
	case ConfidenceConfident:
		return "More confident than average"
	case ConfidenceBalanced:
		return "Moderate confidence, reasonable risk"
	case ConfidenceCautious:
		return "Playing it safe, hedging bets"
	case ConfidenceHedged:
		return "Very uncertain, low upside but safe"
	default:
		return ""
	}
}

// ConfidenceBar renders a visual confidence bar.
// Returns something like "[████████░░] CONFIDENT"
func ConfidenceBar(sd, maxSD float64, barWidth int) string {
	if barWidth <= 0 {
		barWidth = 10
	}

	level := ConfidenceFromSD(sd, maxSD)

	// Calculate fill (lower SD = more filled)
	var fillRatio float64
	if maxSD > 0 {
		fillRatio = 1.0 - (sd / maxSD)
		if fillRatio < 0 {
			fillRatio = 0
		}
		if fillRatio > 1 {
			fillRatio = 1
		}
	} else {
		fillRatio = 0.5
	}

	filled := int(fillRatio * float64(barWidth))
	empty := barWidth - filled

	bar := strings.Repeat("█", filled) + strings.Repeat("░", empty)
	label := ConfidenceLabel(level)

	return fmt.Sprintf("[%s] %s", bar, label)
}

// RiskAssessment evaluates overall strategy risk based on multiple factors.
type RiskAssessment struct {
	ForecastCount      int
	TotalProtocols     int
	AverageConfidence  float64 // 0-1, higher = more confident
	ATBalance          int
	MTBalance          int
	ConcentrationRisk  bool // All eggs in one basket
	OverconfidenceRisk bool // Very bold predictions
	ResourceRisk       bool // Low on action tokens
}

// AssessRisk calculates the overall risk level.
func AssessRisk(assessment RiskAssessment) RiskLevel {
	var riskFactors int

	// Check concentration risk
	if assessment.TotalProtocols > 1 && assessment.ForecastCount < 2 {
		riskFactors++
		assessment.ConcentrationRisk = true
	}

	// Check overconfidence risk
	if assessment.AverageConfidence > 0.8 {
		riskFactors++
		assessment.OverconfidenceRisk = true
	}

	// Check resource risk
	if assessment.ATBalance < 10 {
		riskFactors++
		assessment.ResourceRisk = true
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

// RiskLabel returns the plain-English label for a risk level.
func RiskLabel(level RiskLevel) string {
	switch level {
	case RiskLow:
		return "LOW RISK"
	case RiskMedium:
		return "MEDIUM RISK"
	case RiskHigh:
		return "HIGH RISK"
	case RiskExtreme:
		return "EXTREME RISK"
	default:
		return "UNKNOWN"
	}
}

// RiskDescription returns a brief explanation of the risk level.
func RiskDescription(level RiskLevel) string {
	switch level {
	case RiskLow:
		return "Diversified, balanced confidence"
	case RiskMedium:
		return "Some concentration or bold bets"
	case RiskHigh:
		return "Bold strategy, high potential but volatile"
	case RiskExtreme:
		return "All-in strategy, proceed with caution"
	default:
		return ""
	}
}

// RiskIndicator renders the risk level as a status line.
// Returns something like "● LOW RISK - Diversified, balanced confidence"
func RiskIndicator(level RiskLevel) string {
	return fmt.Sprintf("● %s - %s", RiskLabel(level), RiskDescription(level))
}

// Forecast represents a team's forecast for rendering.
type Forecast struct {
	Protocol string
	EV       float64
	SD       float64
	Rank     int
}

// ForecastRow renders a forecast as a table row for Simple or Expert mode.
func ForecastRow(f Forecast, maxSD float64, mode DisplayMode) string {
	if f.EV == 0 && f.SD == 0 {
		return fmt.Sprintf("%-12s │ %-10s │ [not yet submitted]", f.Protocol, "-- ± --")
	}

	prediction := fmt.Sprintf("%.0f ± %.0f", f.EV, f.SD)
	confidence := ConfidenceBar(f.SD, maxSD, 10)

	if mode == ModeExpert {
		return fmt.Sprintf("%-12s │ %-10s │ %s │ #%d", f.Protocol, prediction, confidence, f.Rank)
	}
	return fmt.Sprintf("%-12s │ %-10s │ %s", f.Protocol, prediction, confidence)
}

// LeaderboardEntry represents a team on the leaderboard.
type LeaderboardEntry struct {
	Rank     int
	TeamName string
	Score    float64
	IsYou    bool
}

// LeaderboardRow renders a leaderboard entry.
func LeaderboardRow(entry LeaderboardEntry, allScores []float64, mode DisplayMode) string {
	var sb strings.Builder

	sb.WriteString(fmt.Sprintf("#%-3d %s", entry.Rank, entry.TeamName))

	if mode == ModeExpert {
		sb.WriteString(fmt.Sprintf("  (%.1f pts)", entry.Score))
	}

	if entry.IsYou {
		sb.WriteString(" (YOU)")
		if len(allScores) > 1 {
			sb.WriteString("\n     ")
			sb.WriteString(ContextualizeScore(entry.Score, allScores))
		}
	}

	return sb.String()
}

// PhaseHelp returns contextual help based on the current phase.
func PhaseHelp(phase string, remaining int) string {
	var sb strings.Builder

	remainingStr := formatDuration(remaining)

	switch phase {
	case "FORECAST":
		sb.WriteString("📊 FORECAST PHASE\n\n")
		sb.WriteString("This is prediction time. Look at each protocol and make your best guess.\n\n")
		sb.WriteString("Key commands:\n")
		sb.WriteString("  forecast submit --protocol <name> --ev <value> --sd <uncertainty>\n")
		sb.WriteString("  protocols         (see current protocol states)\n")
		sb.WriteString("  glossary ev       (what's EV mean?)\n\n")
		sb.WriteString(fmt.Sprintf("⏱ You have %s left to submit forecasts.\n", remainingStr))

	case "ACTION":
		sb.WriteString("⚡ ACTION PHASE\n\n")
		sb.WriteString("Time to act! Your actions affect the protocols and your costs.\n\n")
		sb.WriteString("Key commands:\n")
		sb.WriteString("  act --protocol <name> --size <amount>\n")
		sb.WriteString("  protocols         (see how state is changing)\n\n")
		sb.WriteString(fmt.Sprintf("⏱ You have %s left to take actions.\n", remainingStr))

	case "SETTLE":
		sb.WriteString("🏁 SETTLEMENT PHASE\n\n")
		sb.WriteString("Results are being calculated. Watch the leaderboard!\n\n")
		sb.WriteString("Key commands:\n")
		sb.WriteString("  leaderboard       (see rankings update)\n")
		sb.WriteString("  history           (review your actions)\n\n")

	default:
		sb.WriteString("GAME IN PROGRESS\n\n")
		sb.WriteString("Use 'status' to see current phase.\n")
	}

	sb.WriteString("\nPress ? for full help, 'g' for glossary, 'mode expert' for stats view.")

	return sb.String()
}

func formatDuration(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%d seconds", seconds)
	}
	mins := seconds / 60
	secs := seconds % 60
	if secs == 0 {
		return fmt.Sprintf("%d minutes", mins)
	}
	return fmt.Sprintf("%d min %d sec", mins, secs)
}

// ProtocolState represents a protocol's current state for display.
type ProtocolState struct {
	Name       string
	Value      float64
	Change24h  float64 // Percentage
	Depth      float64
	Spread     float64
	Activity   string // "High", "Medium", "Low"
}

// ProtocolStateRow renders a protocol state based on display mode.
func ProtocolStateRow(p ProtocolState, mode DisplayMode) string {
	if mode == ModeExpert {
		changeDir := "↑"
		if p.Change24h < 0 {
			changeDir = "↓"
		}
		return fmt.Sprintf("%-12s │ %.1f %s%.1f%% │ Depth: %.0f │ Spread: %.2f%%",
			p.Name, p.Value, changeDir, absFloat(p.Change24h), p.Depth, p.Spread*100)
	}

	// Simple mode: use plain language
	var trend string
	switch {
	case p.Change24h > 5:
		trend = "rising fast"
	case p.Change24h > 0:
		trend = "trending up"
	case p.Change24h > -5:
		trend = "stable"
	default:
		trend = "trending down"
	}

	return fmt.Sprintf("%-12s │ %.1f (%s) │ %s activity", p.Name, p.Value, trend, p.Activity)
}

func absFloat(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
