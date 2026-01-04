package epoch

import (
	"context"
	"sync"
	"time"
)

// Phase represents the current stage of the game loop.
type Phase string

const (
	PhaseForecast Phase = "FORECAST"
	PhaseAction   Phase = "ACTION"
	PhaseSettle   Phase = "SETTLE"
)

// Config controls epoch and phase timing.
type Config struct {
	ForecastDuration time.Duration
	ActionDuration   time.Duration
	SettleDuration   time.Duration
}

// Manager drives the epoch/phase state machine.
type Manager struct {
	mu            sync.RWMutex
	currentEpoch  int
	currentPhase  Phase
	phaseEnd      time.Time
	phaseDuration map[Phase]time.Duration
	onPhaseChange func(epoch int, phase Phase)
}

// NewManager creates a manager with default epoch 1 in FORECAST phase.
func NewManager(cfg Config) *Manager {
	if cfg.ForecastDuration == 0 {
		cfg.ForecastDuration = 12 * time.Minute
	}
	if cfg.ActionDuration == 0 {
		cfg.ActionDuration = 6 * time.Minute
	}
	if cfg.SettleDuration == 0 {
		cfg.SettleDuration = 2 * time.Minute
	}

	return &Manager{
		currentEpoch: 1,
		currentPhase: PhaseForecast,
		phaseDuration: map[Phase]time.Duration{
			PhaseForecast: cfg.ForecastDuration,
			PhaseAction:   cfg.ActionDuration,
			PhaseSettle:   cfg.SettleDuration,
		},
		phaseEnd: time.Now().Add(cfg.ForecastDuration),
	}
}

// Start runs the phase ticker until ctx is cancelled.
func (m *Manager) Start(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.tick()
		}
	}
}

// OnPhaseChange registers a callback invoked on every transition.
func (m *Manager) OnPhaseChange(cb func(epoch int, phase Phase)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.onPhaseChange = cb
}

// CurrentState returns the epoch, phase, and time remaining in the phase.
func (m *Manager) CurrentState() (int, Phase, time.Duration) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.currentEpoch, m.currentPhase, time.Until(m.phaseEnd)
}

// PhaseDuration returns the configured duration for a phase.
func (m *Manager) PhaseDuration(p Phase) time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.phaseDuration[p]
}

func (m *Manager) tick() {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := time.Now()
	if now.Before(m.phaseEnd) {
		return
	}

	switch m.currentPhase {
	case PhaseForecast:
		m.currentPhase = PhaseAction
	case PhaseAction:
		m.currentPhase = PhaseSettle
	case PhaseSettle:
		// Advance to next epoch and restart cycle.
		m.currentEpoch++
		m.currentPhase = PhaseForecast
	}

	m.phaseEnd = now.Add(m.phaseDuration[m.currentPhase])

	if m.onPhaseChange != nil {
		// Fire callback asynchronously to avoid blocking the ticker.
		go m.onPhaseChange(m.currentEpoch, m.currentPhase)
	}
}
