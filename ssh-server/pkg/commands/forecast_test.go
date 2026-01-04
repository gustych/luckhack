package commands

import (
	"testing"

	"luckhack-ssh/pkg/game"
)

func TestForecastHandlerHappyPath(t *testing.T) {
	cfg := game.Config{
		Protocols: []game.ProtocolConfig{{Name: "DriftSwap", Cat: "DEX", Pool: 10000, BaseEV: 180, BaseSD: 90, Cost: 0.002}},
		Economics: game.EconomicsConfig{StartAT: 75, StartMT: 120, GasBase: 0.001},
	}
	state := game.NewState(cfg)
	h := ForecastHandler{}

	res, err := h.Execute(Context{GameState: state}, map[string]string{
		"--protocol": "DriftSwap",
		"--ev":       "200",
		"--sd":       "30",
	})
	if err != nil {
		t.Fatalf("execute returned error: %v", err)
	}
	if res.Level != "ok" {
		t.Fatalf("expected level ok, got %s", res.Level)
	}
}

func TestForecastHandlerValidatesArgs(t *testing.T) {
	state := game.NewState(game.Config{})
	h := ForecastHandler{}
	_, err := h.Execute(Context{GameState: state}, map[string]string{
		"--protocol": "",
		"--ev":       "notint",
		"--sd":       "30",
	})
	if err == nil {
		t.Fatalf("expected error for invalid args")
	}
}
