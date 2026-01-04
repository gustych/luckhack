package scoring

import "math"

// Card holds scoring components for a team.
type Card struct {
	ForecastScore int
	GameScore     int
	Cost          float64
	MT            int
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
