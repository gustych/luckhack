package scoring

import "math"

// Card holds scoring components for a team.
type Card struct {
	ForecastScore int
	GameScore     int
	Cost          float64
	MT            int
	RiskPenalty   float64
}

// Result captures scoring output with ranking metadata.
type Result struct {
	TeamID   string
	TeamName string
	Card     Card
	Combined int
	Rank     int
}

// ProtocolState represents the scoring state of a protocol for a team.
type ProtocolState struct {
	Pool        int     // total points available
	Share       float64 // percent share of pool (0-100)
	ForecastEV  int
	ForecastSD  int
	Actions     int // number of acts placed (for risk)
	HasForecast bool
	Name        string
}

// Calculate computes forecast/game scores from protocol state and spend cost.
// - Forecast: log-likelihood of a normal forecast, scaled to points.
// - GameScore: share of pool.
// - RiskPenalty: exposure vs. forecast uncertainty.
func Calculate(protos []ProtocolState, outcomes map[string]float64, cost float64, mt int) Card {
	card := Card{Cost: cost, MT: mt}

	for _, p := range protos {
		if p.HasForecast {
			outcome := outcomes[p.Name]
			if p.ForecastSD > 0 {
				diff := (outcome - float64(p.ForecastEV)) / float64(p.ForecastSD)
				// Log likelihood of normal dist (up to constant), scaled to 0..200.
				logLik := -0.5 * diff * diff
				score := int(math.Round(100 + logLik*50))
				if score < 0 {
					score = 0
				}
				card.ForecastScore += score
				// Risk penalty: more aggressive when acts are high and uncertainty low.
				card.RiskPenalty += float64(p.Actions) * (1.0 / float64(p.ForecastSD)) * 0.25
			}
		}

		if p.Pool > 0 && p.Share > 0 {
			card.GameScore += int(float64(p.Pool) * (p.Share / 100.0))
		}
	}

	return card
}

// Combined returns the combined score used for leaderboard ordering.
// CombinedScore = GameScore + ForecastScore - cost_penalty - risk_penalty
// cost_penalty scales cost to an int to keep deterministic ordering.
func Combined(c Card) int {
	costPenalty := int(math.Round(c.Cost * 1000)) // 0.001 cost = 1 penalty point
	riskPenalty := int(math.Round(c.RiskPenalty))
	return c.GameScore + c.ForecastScore - costPenalty - riskPenalty
}

// Engine bundles scoring helpers.
type Engine struct{}

// Score computes the result for a team given input state.
type Input struct {
	TeamID    string
	TeamName  string
	Protocols []ProtocolState
	Outcomes  map[string]float64
	Cost      float64
	MT        int
}

func (e *Engine) Score(in Input) Result {
	card := Calculate(in.Protocols, in.Outcomes, in.Cost, in.MT)
	return Result{
		TeamID:   in.TeamID,
		TeamName: in.TeamName,
		Card:     card,
		Combined: Combined(card),
	}
}

// TieBreakers returns the ordered tie-break values.
// Spec: ForecastScore → Cost (lower better) → MT remaining (higher better).
func TieBreakers(c Card) (forecast int, cost float64, mt int) {
	return c.ForecastScore, c.Cost, c.MT
}
