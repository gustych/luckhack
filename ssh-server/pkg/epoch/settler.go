package epoch

import (
	"context"
	"fmt"
	"sort"
	"time"

	"luckhack-ssh/pkg/ledger"
	"luckhack-ssh/pkg/scoring"
	"luckhack-ssh/pkg/storage"
)

// Settler coordinates scoring and persistence at phase end.
// It remains deterministic and side-effect free except for the injected repos.
type Settler struct {
	outcomes storage.ProtocolOutcomeRepository
	actions  storage.ProtocolActionRepository
	ledger   *ledger.Registry
	board    storage.LeaderboardRepository
	scorer   *scoring.Engine
}

// TeamState represents the minimal inputs required to score a team.
type TeamState struct {
	TeamID    string
	TeamName  string
	Protocols []scoring.ProtocolState
	Cost      float64
	MT        int
}

// ActionAudit are the acts placed during the epoch.
type ActionAudit struct {
	Epoch int
	Team  string
	Acts  []storage.ProtocolAction
}

// NewSettler creates a Settler.
func NewSettler(outcomes storage.ProtocolOutcomeRepository, actions storage.ProtocolActionRepository, board storage.LeaderboardRepository, led *ledger.Registry, scorer *scoring.Engine) *Settler {
	return &Settler{outcomes: outcomes, actions: actions, board: board, ledger: led, scorer: scorer}
}

// Settle scores all teams, records protocol outcomes, and credits ledger.
func (s *Settler) Settle(ctx context.Context, epoch int, protocolOutcomes map[string]float64, teams []TeamState, actionAudits []ActionAudit) error {
	// 1) Score each team
	var results []scoring.Result
	for _, t := range teams {
		res := s.scorer.Score(scoring.Input{
			TeamID:    t.TeamID,
			TeamName:  t.TeamName,
			Protocols: t.Protocols,
			Outcomes:  protocolOutcomes,
			Cost:      t.Cost,
			MT:        t.MT,
		})
		results = append(results, res)
	}

	// 2) Rank results
	sort.Slice(results, func(i, j int) bool {
		return results[i].Combined > results[j].Combined
	})
	for i := range results {
		results[i].Rank = i + 1
	}

	// 3) Persist outcomes
	if s.outcomes != nil {
		for name, val := range protocolOutcomes {
			_ = s.outcomes.Record(ctx, &storage.ProtocolOutcome{
				Epoch:     epoch,
				Name:      name,
				Value:     val,
				Pool:      0,
				Share:     0,
				Actions:   0,
				CreatedAt: time.Now(),
			})
		}
	}

	// 4) Persist actions (if provided)
	if s.actions != nil {
		for _, audit := range actionAudits {
			for _, act := range audit.Acts {
				act.Epoch = epoch
				_ = s.actions.Append(ctx, &act)
			}
		}
	}

	// 5) Credit ledger rewards (simple descending prize ladder)
	if s.ledger != nil {
		ladder := []int{500, 300, 200, 100, 50}
		for i, res := range results {
			prize := 0
			if i < len(ladder) {
				prize = ladder[i]
			}
			if prize > 0 {
				_, _ = s.ledger.Credit(res.TeamID, ledger.TokenMT, prize, fmt.Sprintf("epoch_%d_prize", epoch), "settle")
			}
		}
	}

	// 6) Record leaderboard entries if repository is available.
	if s.board != nil {
		for _, res := range results {
			_ = s.board.Append(ctx, &storage.LeaderboardRow{
				TeamID:        res.TeamID,
				TeamName:      res.TeamName,
				CombinedScore: res.Combined,
				ForecastScore: res.Card.ForecastScore,
				GameScore:     res.Card.GameScore,
				Cost:          res.Card.Cost,
				Risk:          res.Card.RiskPenalty,
				Rank:          res.Rank,
				Epoch:         epoch,
				CreatedAt:     time.Now(),
			})
		}
	}

	return nil
}
