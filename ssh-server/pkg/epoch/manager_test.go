package epoch

import (
	"context"
	"testing"
	"time"
)

// ensure the phase state machine advances in order and increments epochs.
func TestManagerTransitions(t *testing.T) {
	cfg := Config{
		ForecastDuration: time.Millisecond,
		ActionDuration:   time.Millisecond,
		SettleDuration:   time.Millisecond,
	}
	m := NewManager(cfg)

	step := func() {
		m.mu.Lock()
		m.phaseEnd = time.Now().Add(-time.Second) // force expiry
		m.mu.Unlock()
		m.tick()
	}

	epoch, phase, _ := m.CurrentState()
	if epoch != 1 || phase != PhaseForecast {
		t.Fatalf("expected start epoch=1 phase=FORECAST got epoch=%d phase=%s", epoch, phase)
	}

	step() // -> ACTION
	epoch, phase, _ = m.CurrentState()
	if epoch != 1 || phase != PhaseAction {
		t.Fatalf("expected epoch=1 phase=ACTION got epoch=%d phase=%s", epoch, phase)
	}

	step() // -> SETTLE
	epoch, phase, _ = m.CurrentState()
	if epoch != 1 || phase != PhaseSettle {
		t.Fatalf("expected epoch=1 phase=SETTLE got epoch=%d phase=%s", epoch, phase)
	}

	step() // -> FORECAST next epoch
	epoch, phase, _ = m.CurrentState()
	if epoch != 2 || phase != PhaseForecast {
		t.Fatalf("expected epoch=2 phase=FORECAST got epoch=%d phase=%s", epoch, phase)
	}
}

// sanity check Start loop respects context cancellation.
func TestManagerStartStopsWithContext(t *testing.T) {
	cfg := Config{ForecastDuration: time.Millisecond}
	m := NewManager(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		m.Start(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("manager Start did not stop after context cancel")
	}
}
