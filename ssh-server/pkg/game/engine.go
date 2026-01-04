package game

import (
	"context"
	"errors"
	"math"
	"strings"

	"luckhack-ssh/pkg/storage"
)

// GameState manages per-session game state independent of the UI.
type GameState struct {
	cfg       Config
	epoch     int
	at        int
	mt        int
	gas       float64
	cost      float64
	protocols map[string]*ProtocolState
}

// NewState creates a game state from config with epoch=1.
func NewState(cfg Config) *GameState {
	protos := make(map[string]*ProtocolState)
	for _, p := range cfg.Protocols {
		protos[strings.ToLower(p.Name)] = &ProtocolState{Config: p, Share: 0, Actions: 0}
	}
	return &GameState{
		cfg:       cfg,
		epoch:     1,
		at:        cfg.Economics.StartAT,
		mt:        cfg.Economics.StartMT,
		gas:       cfg.Economics.GasBase,
		protocols: protos,
	}
}

// Snapshot returns a copy for rendering.
func (s *GameState) Snapshot() Snapshot {
	var list []ProtocolState
	for _, p := range s.protocols {
		list = append(list, *p)
	}
	return Snapshot{
		Epoch:     s.epoch,
		Protocols: list,
		AT:        s.at,
		MT:        s.mt,
		Gas:       s.gas,
		Cost:      s.cost,
	}
}

// SubmitForecast records a forecast for a protocol.
func (s *GameState) SubmitForecast(protocol string, ev, sd int) error {
	p := s.protocol(protocol)
	if p == nil {
		return errors.New("unknown protocol")
	}
	if ev <= 0 || sd <= 0 {
		return errors.New("ev and sd must be positive")
	}
	p.Forecast = &Forecast{EV: ev, SD: sd}
	return nil
}

// ExecuteAction applies an action and returns point delta.
func (s *GameState) ExecuteAction(protocol, action string, amount int) (int, error) {
	p := s.protocol(protocol)
	if p == nil {
		return 0, errors.New("unknown protocol")
	}
	if amount <= 0 {
		return 0, errors.New("amount must be positive")
	}

	p.Actions += 1
	// Simple deterministic share increase based on contribution size.
	increment := math.Min(25, float64(amount)/float64(p.Config.Pool)*100.0)
	p.Share = clampPercent(p.Share + increment)

	// Cost scales with configured cost and amount.
	s.cost += p.Config.Cost * float64(amount)
	s.gas = math.Max(0, s.gas-p.Config.Cost*0.1)
	return int(float64(p.Config.Pool) * (increment / 100.0)), nil
}

// Hydrate replays past protocol actions for a team to rebuild state.
// It is best-effort: if repo is nil or returns an error, hydration is skipped.
func (s *GameState) Hydrate(ctx context.Context, repo storage.ProtocolActionRepository, epoch int, teamID string) {
	if repo == nil || teamID == "" {
		return
	}
	acts, err := repo.ListByEpoch(ctx, epoch, 500)
	if err != nil {
		return
	}
	for _, act := range acts {
		if act.TeamID != teamID {
			continue
		}
		_, _ = s.ExecuteAction(act.Protocol, act.Kind, act.Amount)
	}
}

func (s *GameState) protocol(name string) *ProtocolState {
	return s.protocols[strings.ToLower(name)]
}

func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
