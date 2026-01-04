package payments

import (
	"fmt"
	"sync"
	"time"
)

// Quote represents a one-time payment instruction.
type Quote struct {
	TeamID       string
	FromWallet   string
	Receiver     string
	AmountETH    float64
	USDRequested float64
	ETHPriceUSD  float64
	ExpiresAt    time.Time
	Reference    string
}

// Monitor holds payment quotes in-memory (polling integration can wrap this later).
type Monitor struct {
	mu           sync.Mutex
	receiver     string
	entryFeeUSD  float64
	fx           float64
	ttl          time.Duration
	quotes       map[string]Quote
	confirmedIDs map[string]bool
}

// NewMonitor builds a stub monitor with fixed USD price.
func NewMonitor(receiver string, entryFeeUSD float64) *Monitor {
	if receiver == "" {
		receiver = "0xLuckHackTreasury"
	}
	return &Monitor{
		receiver:     receiver,
		entryFeeUSD:  entryFeeUSD,
		fx:           3500.0,           // placeholder ETH/USD
		ttl:          30 * time.Minute, // quote validity
		quotes:       make(map[string]Quote),
		confirmedIDs: make(map[string]bool),
	}
}

// QuotePayment returns a deterministic quote and records it.
func (m *Monitor) QuotePayment(teamID, fromWallet string) Quote {
	m.mu.Lock()
	defer m.mu.Unlock()

	amountETH := m.entryFeeUSD / m.fx
	ref := fmt.Sprintf("team_%s_entry", teamID)

	q := Quote{
		TeamID:       teamID,
		FromWallet:   fromWallet,
		Receiver:     m.receiver,
		AmountETH:    amountETH,
		USDRequested: m.entryFeeUSD,
		ETHPriceUSD:  m.fx,
		ExpiresAt:    time.Now().Add(m.ttl),
		Reference:    ref,
	}

	m.quotes[teamID] = q
	return q
}

// QuoteFor returns a prior quote if it exists and is still valid.
func (m *Monitor) QuoteFor(teamID string) (Quote, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	q, ok := m.quotes[teamID]
	if !ok {
		return Quote{}, false
	}
	if time.Now().After(q.ExpiresAt) {
		delete(m.quotes, teamID)
		return Quote{}, false
	}
	return q, true
}

// Confirm marks a team as paid (stub for on-chain detection).
func (m *Monitor) Confirm(teamID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.confirmedIDs[teamID] = true
}

// IsConfirmed reports whether a team has been confirmed.
func (m *Monitor) IsConfirmed(teamID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.confirmedIDs[teamID]
}
