package commands

import (
	"testing"

	"luckhack-ssh/pkg/game"
)

func TestActionHandlerHappyPath(t *testing.T) {
	cfg := game.Config{
		Protocols: []game.ProtocolConfig{{Name: "DriftSwap", Cat: "DEX", Pool: 10000, BaseEV: 180, BaseSD: 90, Cost: 0.002}},
		Economics: game.EconomicsConfig{StartAT: 75, StartMT: 120, GasBase: 0.001},
	}
	state := game.NewState(cfg)
	h := ActionHandler{}

	res, err := h.Execute(Context{GameState: state}, map[string]string{
		"--protocol": "DriftSwap",
		"--action":   "swap",
		"--amount":   "50",
	})
	if err != nil {
		t.Fatalf("execute returned error: %v", err)
	}
	if res.Level != "ok" {
		t.Fatalf("expected level ok, got %s", res.Level)
	}
}

func TestActionHandlerValidatesArgs(t *testing.T) {
	state := game.NewState(game.Config{})
	h := ActionHandler{}
	_, err := h.Execute(Context{GameState: state}, map[string]string{
		"--protocol": "Unknown",
		"--action":   "",
		"--amount":   "abc",
	})
	if err == nil {
		t.Fatalf("expected error for invalid args")
	}
}
