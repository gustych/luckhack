package game

import (
	"context"
	"errors"
	"math"
	"sort"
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
	sort.Slice(list, func(i, j int) bool { return list[i].Config.Name < list[j].Config.Name })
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

// HydrateOutcomes applies stored protocol outcomes (pool/share/actions) to state for a specific epoch.
// Best-effort: if repo is nil or errors, it returns quietly.
func (s *GameState) HydrateOutcomes(ctx context.Context, repo storage.ProtocolOutcomeRepository, epoch int) {
	if repo == nil || epoch <= 0 {
		return
	}
	outcomes, err := repo.GetByEpoch(ctx, epoch)
	if err != nil {
		return
	}
	for _, o := range outcomes {
		p := s.protocol(o.Name)
		if p == nil {
			continue
		}
		if o.Pool > 0 {
			p.Config.Pool = o.Pool
		}
		if o.Share > 0 {
			p.Share = o.Share
		}
		if o.Actions > 0 {
			p.Actions = o.Actions
		}
	}
}

// HydrateActions replays protocol actions up to and including uptoEpoch for the team.
// Best-effort: skips on nil repo or errors. Resets protocol state before replay.
func (s *GameState) HydrateActions(ctx context.Context, repo storage.ProtocolActionRepository, teamID string, uptoEpoch int) {
	if repo == nil || teamID == "" || uptoEpoch <= 0 {
		return
	}

	// Reset protocol state and cost before replay
	protos := make(map[string]*ProtocolState)
	for _, p := range s.cfg.Protocols {
		protos[strings.ToLower(p.Name)] = &ProtocolState{Config: p, Share: 0, Actions: 0}
	}
	s.protocols = protos
	s.cost = 0

	// Replay actions epoch by epoch
	for e := 1; e <= uptoEpoch; e++ {
		acts, err := repo.ListByEpoch(ctx, e, 1000)
		if err != nil {
			continue
		}
		for _, act := range acts {
			if act.TeamID != teamID {
				continue
			}
			_, _ = s.ExecuteAction(act.Protocol, act.Kind, act.Amount)
		}
	}
}
