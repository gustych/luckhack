package epoch

import (
	"context"
	"testing"

	"luckhack-ssh/pkg/ledger"
	"luckhack-ssh/pkg/scoring"
	"luckhack-ssh/pkg/storage"
)

type mockOutcomeRepo struct {
	recorded []*storage.ProtocolOutcome
}

func (m *mockOutcomeRepo) Record(_ context.Context, o *storage.ProtocolOutcome) error {
	m.recorded = append(m.recorded, o)
	return nil
}

func (m *mockOutcomeRepo) GetByEpoch(_ context.Context, _ int) ([]*storage.ProtocolOutcome, error) {
	return m.recorded, nil
}

func (m *mockOutcomeRepo) GetLatestEpoch(_ context.Context) (int, error) {
	return len(m.recorded), nil
}

type mockActionRepo struct {
	recorded []*storage.ProtocolAction
}

func (m *mockActionRepo) Append(_ context.Context, a *storage.ProtocolAction) error {
	m.recorded = append(m.recorded, a)
	return nil
}

func (m *mockActionRepo) ListByEpoch(_ context.Context, _ int, _ int) ([]*storage.ProtocolAction, error) {
	return m.recorded, nil
}

type mockLeaderboardRepo struct {
	rows []*storage.LeaderboardRow
}

func (m *mockLeaderboardRepo) Append(_ context.Context, row *storage.LeaderboardRow) error {
	m.rows = append(m.rows, row)
	return nil
}

func (m *mockLeaderboardRepo) Top(_ context.Context, limit int) ([]*storage.LeaderboardRow, error) {
	if limit > len(m.rows) {
		limit = len(m.rows)
	}
	return m.rows[:limit], nil
}

func (m *mockLeaderboardRepo) LatestByTeam(_ context.Context, teamID string, limit int) ([]*storage.LeaderboardRow, error) {
	var out []*storage.LeaderboardRow
	for _, row := range m.rows {
		if row.TeamID == teamID {
			out = append(out, row)
		}
	}
	if limit > 0 && len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func TestSettlerAwardsAndPersists(t *testing.T) {
	outRepo := &mockOutcomeRepo{}
	actRepo := &mockActionRepo{}
	boardRepo := &mockLeaderboardRepo{}

	led, err := ledger.NewRegistry("") // in-memory
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}
	scorer := &scoring.Engine{}
	settler := NewSettler(outRepo, actRepo, boardRepo, led, scorer)

	outcomes := map[string]float64{
		"DriftSwap": 190,
		"VaultLend": 210,
	}

	teams := []TeamState{
		{
			TeamID:   "team_a",
			TeamName: "Alpha",
			Protocols: []scoring.ProtocolState{
				{Name: "DriftSwap", Pool: 12000, Share: 5.0, ForecastEV: 185, ForecastSD: 12, HasForecast: true},
			},
			Cost: 0.01,
			MT:   50,
		},
		{
			TeamID:   "team_b",
			TeamName: "Beta",
			Protocols: []scoring.ProtocolState{
				{Name: "DriftSwap", Pool: 12000, Share: 2.0, ForecastEV: 150, ForecastSD: 40, HasForecast: true},
			},
			Cost: 0.02,
			MT:   40,
		},
	}

	audits := []ActionAudit{
		{Epoch: 1, Team: "team_a", Acts: []storage.ProtocolAction{{TeamID: "team_a", Protocol: "DriftSwap", Kind: "buy", Amount: 10}}},
	}

	if err := settler.Settle(context.Background(), 1, outcomes, teams, audits); err != nil {
		t.Fatalf("settle: %v", err)
	}

	// Outcomes recorded
	if len(outRepo.recorded) != len(outcomes) {
		t.Fatalf("expected %d outcomes recorded, got %d", len(outcomes), len(outRepo.recorded))
	}

	// Actions recorded with epoch set
	if len(actRepo.recorded) != 1 || actRepo.recorded[0].Epoch != 1 {
		t.Fatalf("expected 1 action with epoch=1 recorded, got %+v", actRepo.recorded)
	}

	// Leaderboard rows appended and ranked
	if len(boardRepo.rows) != 2 {
		t.Fatalf("expected 2 leaderboard rows, got %d", len(boardRepo.rows))
	}
	if boardRepo.rows[0].Rank != 1 || boardRepo.rows[0].TeamID != "team_a" {
		t.Fatalf("expected team_a to rank #1, got rank=%d team=%s", boardRepo.rows[0].Rank, boardRepo.rows[0].TeamID)
	}

	// Ledger prize awarded to winner (500 MT for rank 1 ladder)
	bal := led.GetBalance("team_a")
	if bal.MT < 500 {
		t.Fatalf("expected team_a MT balance >= 500, got %d", bal.MT)
	}
}
