package game_test

import (
	"testing"

	"luckhack-ssh/pkg/game"
)

func defaultTestConfig() game.Config {
	return game.Config{
		Protocols: []game.ProtocolConfig{
			{Name: "Alpha", Pool: 1000, BaseEV: 100, BaseSD: 10, Cost: 0.01},
			{Name: "Beta", Pool: 2000, BaseEV: 200, BaseSD: 20, Cost: 0.02},
		},
		Economics: game.EconomicsConfig{
			StartAT: 100,
			StartMT: 100,
			GasBase: 1.0,
		},
	}
}

func TestInitialization(t *testing.T) {
	cfg := defaultTestConfig()
	gs := game.NewState(cfg)
	snap := gs.Snapshot()

	if snap.AT != 100 {
		t.Errorf("expected AT 100, got %d", snap.AT)
	}
	if len(snap.Protocols) != 2 {
		t.Errorf("expected 2 protocols, got %d", len(snap.Protocols))
	}
	if snap.Gas != 1.0 {
		t.Errorf("expected Gas 1.0, got %f", snap.Gas)
	}
}

func TestActionMechanics(t *testing.T) {
	cfg := defaultTestConfig()
	gs := game.NewState(cfg)

	// Action on Alpha
	// Pool=1000. Amount=100.
	// Share increment should be: min(25, 100/1000 * 100) = min(25, 10) = 10%
	// Points should be: 1000 * (10/100) = 100
	points, err := gs.ExecuteAction("Alpha", "test", 100)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if points != 100 {
		t.Errorf("expected 100 points, got %d", points)
	}

	snap := gs.Snapshot()
	// Find Alpha
	var alpha game.ProtocolState
	for _, p := range snap.Protocols {
		if p.Config.Name == "Alpha" {
			alpha = p
			break
		}
	}

	if alpha.Share != 10.0 {
		t.Errorf("expected 10%% share, got %f", alpha.Share)
	}
	if alpha.Actions != 1 {
		t.Errorf("expected 1 action, got %d", alpha.Actions)
	}

	// Verify Cost increase: 0.01 * 100 = 1.0
	if snap.Cost != 1.0 {
		t.Errorf("expected Cost 1.0, got %f", snap.Cost)
	}

	// Verify Gas decrease: 1.0 - (0.01 * 0.1) = 0.999
	expectedGas := 1.0 - (0.01 * 0.1)
	if snap.Gas != expectedGas {
		t.Errorf("expected Gas %f, got %f", expectedGas, snap.Gas)
	}
}

func TestShareClamping(t *testing.T) {
	cfg := defaultTestConfig()
	gs := game.NewState(cfg)

	// Pump Alpha to > 100%
	// Pool 1000. Action 500 = 50% share (capped at 25% per action though)
	// We need multiple actions.

	// Action 1: 250 amount -> 25% share
	gs.ExecuteAction("Alpha", "pump", 250)
	// Action 2: 250 amount -> +25% = 50%
	gs.ExecuteAction("Alpha", "pump", 250)
	// Action 3: 250 amount -> +25% = 75%
	gs.ExecuteAction("Alpha", "pump", 250)
	// Action 4: 250 amount -> +25% = 100%
	gs.ExecuteAction("Alpha", "pump", 250)
	// Action 5: 250 amount -> should stay 100%
	gs.ExecuteAction("Alpha", "pump", 250)

	snap := gs.Snapshot()
	var alpha game.ProtocolState
	for _, p := range snap.Protocols {
		if p.Config.Name == "Alpha" {
			alpha = p
			break
		}
	}

	if alpha.Share > 100.0 {
		t.Errorf("share exceeded 100%%: %f", alpha.Share)
	}
	if alpha.Share != 100.0 {
		t.Errorf("expected 100%% share, got %f", alpha.Share)
	}
}

func TestForecast(t *testing.T) {
	cfg := defaultTestConfig()
	gs := game.NewState(cfg)

	err := gs.SubmitForecast("Beta", 205, 15)
	if err != nil {
		t.Fatalf("forecast failed: %v", err)
	}

	snap := gs.Snapshot()
	var beta game.ProtocolState
	for _, p := range snap.Protocols {
		if p.Config.Name == "Beta" {
			beta = p
			break
		}
	}

	if beta.Forecast == nil {
		t.Fatal("forecast missing from snapshot")
	}
	if beta.Forecast.EV != 205 || beta.Forecast.SD != 15 {
		t.Errorf("forecast mismatch: %v", beta.Forecast)
	}
}
