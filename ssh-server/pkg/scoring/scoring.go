package scoring

import "math"

// Card holds scoring components for a team.
type Card struct {
	ForecastScore int
	GameScore     int
	Cost          float64
	MT            int
}

// ProtocolState represents the scoring state of a protocol for a team.
type ProtocolState struct {
	Pool       int     // total points available
	Share      float64 // percent share of pool (0-100)
	ForecastEV int
	ForecastSD int
	HasForecast bool
}

// Calculate computes forecast/game scores from protocol state and spend cost.
// This is a deterministic placeholder to unblock integration: forecast score
// rewards submitted forecasts with tighter (lower) SD; game score rewards share of pool.
func Calculate(protos []ProtocolState, cost float64, mt int) Card {
	card := Card{Cost: cost, MT: mt}

	for _, p := range protos {
		if p.HasForecast {
			// Reward calibrated submissions: tighter SD yields more points, capped.
			score := 40 + int(math.Max(0, 100-float64(p.ForecastSD))) // 0-160
			card.ForecastScore += score
		}

		if p.Pool > 0 && p.Share > 0 {
			card.GameScore += int(float64(p.Pool) * (p.Share / 100.0))
		}
	}

	return card
}

// Combined returns the combined score used for leaderboard ordering.
// CombinedScore = GameScore + ForecastScore - cost_penalty
// cost_penalty scales cost to an int to keep deterministic ordering.
func Combined(c Card) int {
	penalty := int(math.Round(c.Cost * 1000)) // 0.001 cost = 1 penalty point
	return c.GameScore + c.ForecastScore - penalty
}

// TieBreakers returns the ordered tie-break values.
// Spec: ForecastScore → Cost (lower better) → MT remaining (higher better).
func TieBreakers(c Card) (forecast int, cost float64, mt int) {
	return c.ForecastScore, c.Cost, c.MT
}
